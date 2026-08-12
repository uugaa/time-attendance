package handler

import (
	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/service"
)

// Бүх endpoint POST — жагсаалт, шүүлт, дэлгэрэнгүй бүгд (§38 POST-first).
// GET нь зөвхөн /health, /ready, статик, файл татах.

// ---------------------------------------------------------------------------
// /api/v1/auth/*
// ---------------------------------------------------------------------------

type AuthHandler struct{}

func (*AuthHandler) Register(s *api.Server) {
	svc := new(service.AuthService)

	g := s.Router.Group("/auth")
	g.Post("/login", svc.Login)
	g.Post("/refresh", svc.Refresh)

	p := s.Router.Group("/auth", authenticated(s))
	p.Post("/logout", svc.Logout)
	p.Post("/me", svc.Me)
	p.Post("/change-password", svc.ChangePassword)
}

// ---------------------------------------------------------------------------
// /api/v1/org/*  — алба, объект, бригад, албан тушаал
// ---------------------------------------------------------------------------

type OrgHandler struct{}

func (*OrgHandler) Register(s *api.Server) {
	svc := new(service.OrgService)

	// Унших — нэвтэрсэн бүх хэрэглэгч. Хамрах хүрээг service шүүнэ (§5).
	g := s.Router.Group("/org", authenticated(s))
	g.Post("/tree", svc.Tree)
	g.Post("/departments/list", svc.DepartmentList)
	g.Post("/sites/list", svc.SiteList)
	g.Post("/sites/get", svc.SiteGet)
	g.Post("/brigades/list", svc.BrigadeList)
	g.Post("/brigades/members", svc.BrigadeMembers)
	g.Post("/positions/list", svc.PositionList)

	// Бүтэц өөрчлөх — ХН ба админ
	m := s.Router.Group("/org", allowRoles(s, rHR))
	m.Post("/departments/save", svc.DepartmentSave)
	m.Post("/sites/save", svc.SiteSave)
	m.Post("/sites/geofence", svc.SiteGeofence)
	m.Post("/positions/save", svc.PositionSave)

	// Бригад — объектын дарга өөрийн объект дээрээ үүсгэж болно
	b := s.Router.Group("/org", allowRoles(s, rHR, rSiteManager))
	b.Post("/brigades/save", svc.BrigadeSave)
}

// ---------------------------------------------------------------------------
// /api/v1/employees/*
// ---------------------------------------------------------------------------

type EmployeeHandler struct{}

func (*EmployeeHandler) Register(s *api.Server) {
	svc := new(service.EmployeeService)

	// Жагсаалт — бригадир өөрийн бригадаа, нягтлан тайлангийн зорилгоор
	r := s.Router.Group("/employees", allowRoles(s, rHR, rSiteManager, rForeman, rAccountant, rMechanic))
	r.Post("/list", svc.PageList)
	r.Post("/get", svc.Get)
	r.Post("/employment/list", svc.EmploymentList)

	// Хүний нөөцийн бүртгэл — зөвхөн ХН
	m := s.Router.Group("/employees", allowRoles(s, rHR))
	m.Post("/save", svc.Save)
	m.Post("/terminate", svc.Terminate)
	m.Post("/employment/save", svc.EmploymentSave)

	// Түр томилолт — объектын дарга ч хийж болно (өдөр тутмын хэрэгцээ)
	a := s.Router.Group("/employees", allowRoles(s, rHR, rSiteManager))
	a.Post("/assignment/save", svc.AssignmentSave)
}

// ---------------------------------------------------------------------------
// /api/v1/admin/*  — хэрэглэгч, аудит
// ---------------------------------------------------------------------------

type AdminHandler struct{}

func (*AdminHandler) Register(s *api.Server) {
	svc := new(service.AdminService)

	// Хэрэглэгчийн удирдлага — зөвхөн `super` (allowRoles-д роль заахгүй)
	g := s.Router.Group("/admin", allowRoles(s))
	g.Post("/users/list", svc.UserList)
	g.Post("/users/save", svc.UserSave)
	g.Post("/users/reset-password", svc.ResetPassword)

	// Аудит — ХН нягтлан шалгах шаардлагатай (§43)
	a := s.Router.Group("/admin", allowRoles(s, rHR))
	a.Post("/audit/list", svc.AuditList)
}

// Ашиглагдаагүй роль тогтмолууд — дараагийн үе шатуудад route нэмэгдэнэ.
var _ = []string{rSupply, rEmployee}
