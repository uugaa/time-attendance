package service

import (
	"github.com/gofiber/fiber/v3"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// AdminService — /admin/* : хэрэглэгч, аудит, тохиргоо (§38).
type AdminService struct{}

// ── Хэрэглэгч ────────────────────────────────────────────────────────────

func (s *AdminService) UserList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.UserListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		fields, values := req.GetQueries()

		page := model.Paginate[model.User](req.Page)
		if page.Sort == "" {
			page.Sort = "username asc"
		}
		// `Employee` preload — `password_hash` нь `json:"-"` тул хариултад орохгүй
		res, err := model.PageListPreload(page, fields, values, []string{"Employee"})
		if err != nil {
			return dbError(err, "хэрэглэгч")
		}
		return result.SuccessWithParams(res)
	})
}

// UserSave — хэрэглэгч үүсгэх / засах.
//
// Шинэ хэрэглэгчид нууц үг заавал. Засах үед нууц үг хоосон бол ХЭВЭЭР үлдэнэ
// (сэргээх нь тусдаа endpoint — /admin/users/reset-password).
func (s *AdminService) UserSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.UserSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if !req.Role.Valid() {
			return result.InvalidField("role", "oneof", "роль буруу байна")
		}

		item := &model.User{}
		action := model.AuditUserCreated
		if req.ID != nil {
			found, err := model.FindByID[model.User](*req.ID)
			if err != nil {
				return dbError(err, "хэрэглэгч")
			}
			item = found
			action = model.AuditUserUpdated
		} else if req.Password == "" {
			return result.InvalidField("password", "required", "шинэ хэрэглэгчид нууц үг шаардлагатай")
		}

		taken, err := fieldTaken[model.User]("username", req.Username, req.ID)
		if err != nil {
			return dbError(err, "нэвтрэх нэр")
		}
		if taken {
			return result.InvalidField("username", "duplicate", "энэ нэвтрэх нэр бүртгэгдсэн байна")
		}
		if req.EmployeeID != nil {
			if _, err := model.FindByID[model.Employee](*req.EmployeeID); err != nil {
				return result.InvalidField("employee_id", "not_found", "ажилтан олдсонгүй")
			}
		}

		if req.Password != "" {
			hash, err := auth.HashPassword(req.Password, core.config.Auth.BcryptCost)
			if err != nil {
				return result.ErrorWithCode(util.ErrWeakPassword)
			}
			item.PasswordHash = hash
			item.MustChangePassword = true // админ тавьсан нууц үгийг эзэн нь солино
		}

		item.Username = req.Username
		item.Role = req.Role
		item.EmployeeID = req.EmployeeID
		item.Email = req.Email
		item.IsActive = req.IsActive == nil || *req.IsActive

		if err := model.Save(item); err != nil {
			return dbError(err, "хэрэглэгч хадгалах")
		}

		// §43 — эрхийн өөрчлөлтийг ЗААВАЛ бүртгэнэ
		audit(c, act, action, "user", &item.ID, model.JSONB{
			"username":  item.Username,
			"role":      string(item.Role),
			"is_active": item.IsActive,
		})

		item.PasswordHash = ""
		return result.SuccessWithParams(item)
	})
}

// ResetPassword — админ нууц үг сэргээх. Эзэн нь дараагийн нэвтрэлтэд солино.
func (s *AdminService) ResetPassword(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.ResetPasswordReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		user, err := model.FindByID[model.User](req.UserID)
		if err != nil {
			return dbError(err, "хэрэглэгч")
		}
		hash, err := auth.HashPassword(req.NewPassword, core.config.Auth.BcryptCost)
		if err != nil {
			return result.ErrorWithCode(util.ErrWeakPassword)
		}
		if err := model.UpdateFields[model.User](user.ID, map[string]any{
			"password_hash":        hash,
			"must_change_password": true,
		}); err != nil {
			return dbError(err, "нууц үг хадгалах")
		}

		audit(c, act, model.AuditPasswordReset, "user", &user.ID, model.JSONB{"username": user.Username})
		return result.SuccessWithMessage("Нууц үг сэргээгдлээ", nil)
	})
}

// ── Аудит ────────────────────────────────────────────────────────────────

// AuditList — аудитын лог (§43). Зөвхөн УНШИНА — устгах, засах endpoint байхгүй.
func (s *AdminService) AuditList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.AuditListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}

		b := filter.New()
		b.Eq("action", req.Action)
		b.Eq("resource", req.Resource)
		if req.ResourceID != nil {
			b.Eq("resource_id", *req.ResourceID)
		}
		if req.ActorID != nil {
			b.Eq("actor_user_id", *req.ActorID)
		}
		if req.FromDate != "" {
			b.Raw("created_at >= ?", req.FromDate+" 00:00:00")
		}
		if req.ToDate != "" {
			b.Raw("created_at <= ?", req.ToDate+" 23:59:59")
		}
		fields, values := b.Build()

		page := model.Paginate[model.AuditLog](req.Page)
		if page.Sort == "" {
			page.Sort = "created_at desc"
		}
		res, err := model.PageList(page, fields, values)
		if err != nil {
			return dbError(err, "аудит")
		}
		return result.SuccessWithParams(res)
	})
}
