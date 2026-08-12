// Package handler — HTTP route-уудыг сервистэй холбоно (§38).
//
// ⚠ Энэ давхарга ЗӨВХӨН route бүртгэнэ. Бизнес логик агуулахгүй (§3).
package handler

import (
	"github.com/gofiber/fiber/v3"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// RBAC-д ашиглах богино нэрс (docs/api-map.md-ийн товчлолтой тохирно).
var (
	rHR          = string(model.RoleHR)          // HR
	rSiteManager = string(model.RoleSiteManager) // SM
	rForeman     = string(model.RoleForeman)     // FM
	rMechanic    = string(model.RoleMechanic)    // MC
	rSupply      = string(model.RoleSupply)      // SP
	rAccountant  = string(model.RoleAccountant)  // AC
	rEmployee    = string(model.RoleEmployee)    // EM
)

// authenticated — нэвтэрсэн дурын хэрэглэгч (`A`).
func authenticated(s *api.Server) fiber.Handler {
	return auth.Authenticate(s.Gjwt)
}

// allowRoles — заасан ролиуд. `super` үргэлж зөвшөөрөгдөнө (§5).
//
// ⚠ Энэ нь ЭХНИЙ шат. Хоёрдугаар шат нь service доторх объектын хамрах
// хүрээ — `actor.applySiteScope()`.
func allowRoles(s *api.Server, roles ...string) fiber.Handler {
	return auth.HasAnyAuthenticate(s.Gjwt, roles...)
}

// RegisterAll — бүх handler-ийг нэг дор бүртгэнэ.
func RegisterAll(s *api.Server) {
	new(AuthHandler).Register(s)
	new(OrgHandler).Register(s)
	new(EmployeeHandler).Register(s)
	new(AdminHandler).Register(s)

	// Үе 2: AttendanceHandler, TimesheetHandler
	// Үе 3: MobileHandler
	// Үе 4: DeviceHandler
	// Үе 5: ScheduleHandler, AbsenceHandler
	// Үе 6: MachineHandler, MachineLogHandler, FuelHandler, MaintenanceHandler
	// Үе 7: ReportHandler, DashboardHandler, NotificationHandler
}
