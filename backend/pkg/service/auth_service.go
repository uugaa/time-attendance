package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/core/redism"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// AuthService — /auth/* (§38).
type AuthService struct{}

// Login — нэвтрэлт. Амжилтгүй оролдлогыг Redis-д тоолж хязгаарлана (§42).
func (s *AuthService) Login(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.LoginReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}

		ctx := c.Context()
		attemptKey := redism.KeyLoginAttempt + req.Username

		if s.tooManyAttempts(ctx, attemptKey) {
			return result.ErrorWithCode(util.ErrTooManyAttempts)
		}

		user, err := model.FindBy[model.User]("username", req.Username)
		if err != nil {
			if !model.IsNotFound(err) {
				return dbError(err, "хэрэглэгч хайх")
			}
			s.recordFailure(c, attemptKey, req.Username)
			// Хэрэглэгч байхгүй ба нууц үг буруу хоёрыг ЯЛГАХГҮЙ —
			// эс тэгвээс нэвтрэх нэр таах боломж нээгдэнэ.
			return result.ErrorWithCode(util.ErrInvalidLogin)
		}
		if !auth.VerifyPassword(user.PasswordHash, req.Password) {
			s.recordFailure(c, attemptKey, req.Username)
			return result.ErrorWithCode(util.ErrInvalidLogin)
		}
		if !user.IsActive {
			return result.ErrorWithCode(util.ErrAccountDisabled)
		}

		_ = core.redisCli.DelKey(ctx, attemptKey)

		tokens, profile, resp := s.issueFor(ctx, user)
		if resp != nil {
			return resp
		}

		if err := model.UpdateFields[model.User](user.ID, map[string]any{
			"last_login_at": util.NowUTC(),
		}); err != nil {
			zap.L().Warn("сүүлийн нэвтрэлт бичигдсэнгүй", zap.Error(err))
		}

		act := &actor{UserID: user.ID, Role: user.Role, Username: user.Username}
		audit(c, act, model.AuditLoginSuccess, "user", &user.ID, nil)

		tokens.MustChangePassword = user.MustChangePassword
		tokens.Profile = profile
		return result.SuccessWithParams(tokens)
	})
}

// Refresh — токен сэргээнэ. Хуучин refresh НЭГ УДАА л ажиллана (rotation, §42).
//
// ⚠ Claims-ийг хуучин токеноос хуулахгүй — хэрэглэгчийг DB-ээс дахин уншина.
// Роль эсвэл объектын харьяалал өөрчлөгдсөн бол шинэ токенд тусна.
func (s *AuthService) Refresh(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.RefreshReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}

		ctx := c.Context()
		userIDStr, err := core.gjwt.LookupRefresh(ctx, req.RefreshToken)
		if err != nil {
			return result.ErrorWithCode(util.ErrTokenExpired)
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			return result.ErrorWithCode(util.ErrTokenInvalid)
		}

		user, err := model.FindByID[model.User](userID)
		if err != nil || !user.IsActive {
			_ = core.gjwt.Rotate(ctx, req.RefreshToken)
			return result.ErrorWithCode(util.ErrAccountDisabled)
		}

		// Шинэ токен өгөхөөс ӨМНӨ хуучныг устгана
		if err := core.gjwt.Rotate(ctx, req.RefreshToken); err != nil {
			zap.L().Warn("refresh rotation амжилтгүй", zap.Error(err))
		}

		tokens, profile, resp := s.issueFor(ctx, user)
		if resp != nil {
			return resp
		}
		tokens.MustChangePassword = user.MustChangePassword
		tokens.Profile = profile
		return result.SuccessWithParams(tokens)
	})
}

// Logout — access ба refresh токеныг устгана.
func (s *AuthService) Logout(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.LogoutReq
			result *util.ResponseWrapper
		)
		_ = api.Scan(c, &req) // body заавал биш

		if err := core.gjwt.Logout(c.Context(), auth.TokenFrom(c), req.RefreshToken); err != nil {
			zap.L().Warn("токен устгахад алдаа", zap.Error(err))
		}
		return result.SuccessWithMessage("Системээс гарлаа", nil)
	})
}

// Me — профайл + эрх + харьяалагдах объект.
func (s *AuthService) Me(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var result *util.ResponseWrapper

		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		user, err := model.FindByID[model.User](act.UserID)
		if err != nil {
			return dbError(err, "хэрэглэгч")
		}
		profile, resp := s.buildProfile(user)
		if resp != nil {
			return resp
		}
		return result.SuccessWithParams(profile)
	})
}

// ChangePassword — өөрийн нууц үгээ солино.
// Солиход одоогийн сесс хүчингүй болно — шинээр нэвтэрнэ.
func (s *AuthService) ChangePassword(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.ChangePasswordReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		user, err := model.FindByID[model.User](act.UserID)
		if err != nil {
			return dbError(err, "хэрэглэгч")
		}
		if !auth.VerifyPassword(user.PasswordHash, req.OldPassword) {
			return result.ErrorWithCode(util.ErrWrongPassword)
		}
		if req.OldPassword == req.NewPassword {
			return result.ErrorWithCode(util.ErrSamePassword)
		}

		hash, err := auth.HashPassword(req.NewPassword, core.config.Auth.BcryptCost)
		if err != nil {
			return result.ErrorWithCode(util.ErrWeakPassword)
		}
		if err := model.UpdateFields[model.User](user.ID, map[string]any{
			"password_hash":        hash,
			"must_change_password": false,
		}); err != nil {
			return dbError(err, "нууц үг хадгалах")
		}

		audit(c, act, model.AuditPasswordChanged, "user", &user.ID, nil)
		_ = core.gjwt.Logout(c.Context(), auth.TokenFrom(c), "")

		return result.SuccessWithMessage("Нууц үг солигдлоо. Дахин нэвтэрнэ үү", nil)
	})
}

// ── Дотоод туслахууд ─────────────────────────────────────────────────────

// issueFor — хэрэглэгчийн хамрах хүрээг тодорхойлж токен үүсгэнэ.
func (s *AuthService) issueFor(ctx context.Context, user *model.User) (*model.LoginResp, *model.MeResp, *util.ResponseWrapper) {
	var result *util.ResponseWrapper

	profile, resp := s.buildProfile(user)
	if resp != nil {
		return nil, nil, resp
	}

	claim := &auth.Claims{
		UserID:     user.ID.String(),
		Username:   user.Username,
		Role:       string(user.Role),
		SiteIDs:    uuidStrings(profile.SiteIDs),
		BrigadeIDs: uuidStrings(profile.BrigadeIDs),
	}
	if user.EmployeeID != nil {
		claim.EmployeeID = user.EmployeeID.String()
	}

	access, refresh, expiresAt, err := core.gjwt.GeneratePair(ctx, claim)
	if err != nil {
		zap.L().Error("токен үүсгэхэд алдаа", zap.Error(err))
		return nil, nil, result.Error()
	}

	return &model.LoginResp{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresAt:    expiresAt,
	}, profile, nil
}

// buildProfile — хэрэглэгчийн профайл ба хамрах хүрээг угсарна (§5).
func (s *AuthService) buildProfile(user *model.User) (*model.MeResp, *util.ResponseWrapper) {
	profile := &model.MeResp{
		UserID:     user.ID,
		Username:   user.Username,
		Role:       user.Role,
		RoleName:   user.Role.Name(),
		EmployeeID: user.EmployeeID,
		SiteIDs:    []uuid.UUID{},
		BrigadeIDs: []uuid.UUID{},
		Sites:      []model.SiteBrief{},
		Timezone:   core.config.Core.DefaultTimezone,
		ServerTime: util.NowUTC(),
	}

	if user.EmployeeID != nil {
		if emp, err := model.FindByID[model.Employee](*user.EmployeeID); err == nil {
			profile.FullName = emp.FullName()
		}
		if empl, err := employmentOn(*user.EmployeeID, util.LocalNow()); err == nil {
			switch {
			case empl.Position != nil:
				profile.Position = empl.Position.Name
			default:
				profile.Position = empl.PositionCode
			}
		}
	}
	if profile.FullName == "" {
		profile.FullName = user.Username
	}

	siteIDs, brigadeIDs, err := resolveScope(user)
	if err != nil {
		return nil, dbError(err, "хамрах хүрээ")
	}
	profile.SiteIDs = siteIDs
	profile.BrigadeIDs = brigadeIDs

	sites, err := visibleSites(user.Role, siteIDs)
	if err != nil {
		return nil, dbError(err, "объектын жагсаалт")
	}
	profile.Sites = sites
	return profile, nil
}

// resolveScope — ролийн дагуу объект ба бригадын хамрах хүрээг тодорхойлно (§5).
//
//	super / hr / accountant → бүх объект (жагсаалт хоосон, SeesAllSites=true)
//	site_manager            → хариуцсан объектууд + гэрээний объект
//	foreman                 → удирдаж буй бригадууд + тэдгээрийн объект
//	mechanic / supply       → гэрээний объект
//	employee                → гэрээний объект (зөвхөн өөрийн өгөгдөл харна)
func resolveScope(user *model.User) (siteIDs, brigadeIDs []uuid.UUID, err error) {
	siteIDs, brigadeIDs = []uuid.UUID{}, []uuid.UUID{}

	if user.Role.SeesAllSites() || user.EmployeeID == nil {
		return siteIDs, brigadeIDs, nil
	}

	empID := *user.EmployeeID
	today := model.LocalDate()
	siteSet := map[uuid.UUID]struct{}{}
	brigadeSet := map[uuid.UUID]struct{}{}

	// 1. Хүчинтэй хөдөлмөрийн гэрээний объект/бригад
	empl, err := employmentOn(empID, util.LocalNow())
	if err != nil && !model.IsNotFound(err) {
		return nil, nil, err
	}
	if empl != nil {
		if empl.SiteID != nil {
			siteSet[*empl.SiteID] = struct{}{}
		}
		if empl.BrigadeID != nil {
			brigadeSet[*empl.BrigadeID] = struct{}{}
		}
	}

	// 2. Түр томилолтууд
	var assignments []*model.EmployeeAssignment
	if err := model.DB().
		Where("employee_id = ?", empID).
		Where("from_date <= ? AND (to_date IS NULL OR to_date >= ?)", today, today).
		Find(&assignments).Error; err != nil {
		return nil, nil, err
	}
	for _, a := range assignments {
		siteSet[a.SiteID] = struct{}{}
		if a.BrigadeID != nil {
			brigadeSet[*a.BrigadeID] = struct{}{}
		}
	}

	// 3. Объектын дарга — хариуцсан объектууд
	if user.Role == model.RoleSiteManager {
		var sites []*model.Site
		if err := model.DB().Where("manager_employee_id = ?", empID).Find(&sites).Error; err != nil {
			return nil, nil, err
		}
		for _, st := range sites {
			siteSet[st.ID] = struct{}{}
		}
	}

	// 4. Бригадир — удирдаж буй бригадууд ба тэдгээрийн объект
	if user.Role == model.RoleForeman {
		var brigades []*model.Brigade
		if err := model.DB().Where("foreman_employee_id = ?", empID).Find(&brigades).Error; err != nil {
			return nil, nil, err
		}
		for _, b := range brigades {
			brigadeSet[b.ID] = struct{}{}
			siteSet[b.SiteID] = struct{}{}
		}
	}

	for id := range siteSet {
		siteIDs = append(siteIDs, id)
	}
	for id := range brigadeSet {
		brigadeIDs = append(brigadeIDs, id)
	}
	return siteIDs, brigadeIDs, nil
}

// visibleSites — хэрэглэгчид харагдах объектын товч жагсаалт.
func visibleSites(role model.Role, siteIDs []uuid.UUID) ([]model.SiteBrief, error) {
	q := model.DB().Model(&model.Site{}).Order("code asc")
	if !role.SeesAllSites() {
		if len(siteIDs) == 0 {
			return []model.SiteBrief{}, nil
		}
		q = q.Where("id IN (?)", siteIDs)
	}

	var sites []*model.Site
	if err := q.Find(&sites).Error; err != nil {
		return nil, err
	}
	out := make([]model.SiteBrief, 0, len(sites))
	for _, st := range sites {
		out = append(out, model.SiteBrief{
			ID: st.ID, Code: st.Code, Name: st.Name, Type: st.SiteType, Stat: st.Status,
		})
	}
	return out, nil
}

// employmentOn — тухайн ОГНООНД хүчинтэй байсан гэрээг олно.
//
// ⚠ Одоогийн мөрийг сохроор авахгүй. Өнгөрсөн сарын тооцоо нь тухайн үед
// хүчинтэй байсан гэрээгээр бодогдоно — эс тэгвээс албан тушаал өөрчлөгдөхөд
// өнгөрсөн табель гуйвна (§7, §52).
func employmentOn(employeeID uuid.UUID, at time.Time) (*model.Employment, error) {
	date := at.In(util.Location()).Format(util.DateLayout)
	var empl model.Employment
	err := model.DB().
		Preload("Position").
		Where("employee_id = ?", employeeID).
		Where("start_date <= ? AND (end_date IS NULL OR end_date >= ?)", date, date).
		Order("start_date desc").
		First(&empl).Error
	if err != nil {
		return nil, err
	}
	return &empl, nil
}

// tooManyAttempts — нэвтрэх оролдлогын хязгаар.
// Redis унасан бол нэвтрэлтийг ХААХГҮЙ (Redis нь эх сурвалж биш, §40).
func (s *AuthService) tooManyAttempts(ctx context.Context, key string) bool {
	val, err := core.redisCli.GetKey(ctx, key)
	if err != nil {
		if !errors.Is(err, redism.ErrNotFound) {
			zap.L().Warn("нэвтрэх оролдлого шалгахад алдаа", zap.Error(err))
		}
		return false
	}
	count, _ := strconv.Atoi(val)
	return count >= core.config.Auth.MaxLoginAttempt
}

// recordFailure — амжилтгүй оролдлогыг тоолж, аудитад бичнэ (§43).
func (s *AuthService) recordFailure(c fiber.Ctx, key, username string) {
	ttl := time.Duration(core.config.Auth.LoginBlockMinute) * time.Minute
	if _, err := core.redisCli.IncrKey(c.Context(), key, ttl); err != nil {
		zap.L().Warn("оролдлого тоолоход алдаа", zap.Error(err))
	}
	zap.L().Warn("нэвтрэлт амжилтгүй",
		zap.String("username", username),
		zap.String("ip", c.IP()),
		zap.String("request_id", api.RequestID(c)),
	)
	// §43 — нэвтрэх амжилтгүй оролдлогыг ЗААВАЛ бүртгэнэ
	auditFailure(c, nil, model.AuditLoginFailed, "user", "нэвтрэх нэр эсвэл нууц үг буруу: "+username)
}
