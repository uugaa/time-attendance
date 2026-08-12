package service

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// actor — хүсэлт гүйцэтгэж буй хэрэглэгч ба түүний хамрах хүрээ (§5).
//
// ⚠ Роль шалгах нь ЭХНИЙ шат (middleware). Хоёрдугаар шат нь өгөгдлийн
// хамрах хүрээ — DB query түвшинд (`WHERE site_id IN (...)`).
// UI дээр нуух нь хамгаалалт БИШ.
type actor struct {
	UserID     uuid.UUID
	EmployeeID *uuid.UUID
	Username   string
	Role       model.Role
	SiteIDs    []uuid.UUID // харьяалагдах объектууд
	BrigadeIDs []uuid.UUID
}

// currentActor — Locals дахь claims-аас actor угсарна.
func currentActor(c fiber.Ctx) (*actor, *util.ResponseWrapper) {
	var r *util.ResponseWrapper

	claims, err := api.GetProfile(c)
	if err != nil {
		return nil, r.ErrorWithUnauthorized()
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, r.ErrorWithCode(util.ErrTokenInvalid)
	}

	a := &actor{
		UserID:     userID,
		Username:   claims.Username,
		Role:       model.Role(claims.Role),
		SiteIDs:    parseUUIDs(claims.SiteIDs),
		BrigadeIDs: parseUUIDs(claims.BrigadeIDs),
	}
	if claims.EmployeeID != "" {
		if empID, err := uuid.Parse(claims.EmployeeID); err == nil {
			a.EmployeeID = &empID
		}
	}
	if !a.Role.Valid() {
		return nil, r.ErrorWithForbidden()
	}
	return a, nil
}

func (a *actor) isSuper() bool { return a.Role.IsSuper() }

// canAccessSite — тухайн объектын өгөгдөлд хандах эрхтэй эсэх.
func (a *actor) canAccessSite(siteID uuid.UUID) bool {
	if a.Role.SeesAllSites() {
		return true
	}
	if siteID == uuid.Nil {
		return false
	}
	for _, id := range a.SiteIDs {
		if id == siteID {
			return true
		}
	}
	return false
}

// canAccessBrigade — тухайн бригадын өгөгдөлд хандах эрхтэй эсэх.
func (a *actor) canAccessBrigade(brigadeID uuid.UUID) bool {
	if a.Role.SeesAllSites() {
		return true
	}
	if brigadeID == uuid.Nil {
		return false
	}
	for _, id := range a.BrigadeIDs {
		if id == brigadeID {
			return true
		}
	}
	// Объектын дарга нь бригадаараа биш объектоороо хандана
	if a.Role == model.RoleSiteManager {
		if brigade, err := model.FindByID[model.Brigade](brigadeID); err == nil {
			return a.canAccessSite(brigade.SiteID)
		}
	}
	return false
}

// canAccessEmployee — тухайн ажилтны өгөгдөлд хандах эрхтэй эсэх.
//
//	employee                  → ЗӨВХӨН өөрийн өгөгдөл
//	site_manager / foreman    → өөрийн объект/бригадын ажилтан
//	super / hr / accountant   → бүгд
//
// Харьяаллыг тухайн өдөрт ХҮЧИНТЭЙ гэрээ эсвэл түр томилолтоор тодорхойлно.
func (a *actor) canAccessEmployee(employeeID uuid.UUID) bool {
	if a.Role.SeesAllSites() {
		return true
	}
	if a.EmployeeID != nil && *a.EmployeeID == employeeID {
		return true // өөрийн өгөгдөл — үргэлж зөвшөөрөгдөнө
	}
	if a.Role.SeesOnlySelf() {
		return false
	}

	scope := a.siteScope()
	if len(scope) == 0 {
		return false
	}
	today := model.LocalDate()

	var count int64
	err := model.DB().Table(model.Pg().Table("employment")).
		Where("employee_id = ? AND deleted_at IS NULL", employeeID).
		Where("start_date <= ? AND (end_date IS NULL OR end_date >= ?)", today, today).
		Where("site_id IN (?)", scope).
		Limit(1).Count(&count).Error
	if err != nil {
		zap.L().Error("canAccessEmployee (employment)", zap.Error(err))
		return false
	}
	if count > 0 {
		return true
	}

	err = model.DB().Table(model.Pg().Table("employee_assignment")).
		Where("employee_id = ? AND deleted_at IS NULL", employeeID).
		Where("from_date <= ? AND (to_date IS NULL OR to_date >= ?)", today, today).
		Where("site_id IN (?)", scope).
		Limit(1).Count(&count).Error
	if err != nil {
		zap.L().Error("canAccessEmployee (assignment)", zap.Error(err))
		return false
	}
	return count > 0
}

// siteScope — query-д хэрэглэх объектын жагсаалт.
// nil = "бүх объект" (`SeesAllSites` ролиуд).
func (a *actor) siteScope() []uuid.UUID {
	if a.Role.SeesAllSites() {
		return nil
	}
	return a.SiteIDs
}

// applySiteScope — жагсаалтын query-д объектын хязгаарлалт тавина (§5).
//
//	b := filter.New()
//	act.applySiteScope(b, "site_id")
//
// ⚠ `InStrict` ашиглана: хамрах хүрээ хоосон бол ЮУ Ч харагдахгүй.
// Энгийн `In` бол хоосон үед нөхцөл нэмэхгүй → БҮГД харагдана → эрхийн цоорхой.
func (a *actor) applySiteScope(b *filter.Builder, column string) {
	if a.Role.SeesAllSites() {
		return
	}
	b.InStrict(column, a.SiteIDs)
}

// requireSite — объектын эрхийг шалгаад алдааны хариу буцаана.
func (a *actor) requireSite(siteID uuid.UUID) *util.ResponseWrapper {
	if !a.canAccessSite(siteID) {
		return new(util.ResponseWrapper).ErrorWithCode(util.ErrSiteScope)
	}
	return nil
}

// requireEmployee — ажилтны эрхийг шалгаад алдааны хариу буцаана.
func (a *actor) requireEmployee(employeeID uuid.UUID) *util.ResponseWrapper {
	if !a.canAccessEmployee(employeeID) {
		return new(util.ResponseWrapper).ErrorWithCode(util.ErrEmployeeScope)
	}
	return nil
}

func parseUUIDs(in []string) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(in))
	for _, s := range in {
		if id, err := uuid.Parse(s); err == nil {
			out = append(out, id)
		}
	}
	return out
}

func uuidStrings(in []uuid.UUID) []string {
	out := make([]string, len(in))
	for i, id := range in {
		out[i] = id.String()
	}
	return out
}
