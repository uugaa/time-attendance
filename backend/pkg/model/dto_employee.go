package model

import (
	"github.com/google/uuid"

	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
)

// ── /employees ───────────────────────────────────────────────────────────

type EmployeeListReq struct {
	Page         PageReq        `json:"page"`
	Search       string         `json:"search" validate:"omitempty,max=100"`
	SiteID       *uuid.UUID     `json:"site_id"`
	BrigadeID    *uuid.UUID     `json:"brigade_id"`
	DepartmentID *uuid.UUID     `json:"department_id"`
	PositionCode string         `json:"position_code" validate:"omitempty,max=64"`
	Status       EmployeeStatus `json:"status" validate:"omitempty,oneof=active on_leave terminated"`
}

// GetQueries нь зөвхөн `employee` хүснэгтийн шүүлтүүрийг буцаана.
// Объект/бригад/албаар шүүх нь `employment`-той JOIN шаарддаг тул
// service давхаргад JOIN нэмэгдэнэ (доорх EmploymentJoinQueries).
func (r *EmployeeListReq) GetQueries() ([]string, []any) {
	b := filter.New()
	b.LikeAny([]string{"e.last_name", "e.first_name", "e.employee_no", "e.register_no", "e.phone"}, r.Search)
	b.Eq("e.status", string(r.Status))
	return b.Build()
}

// EmploymentQueries нь хүчинтэй гэрээгээр шүүх нөхцөлүүд.
// `em` нь `employment` хүснэгтийн alias.
func (r *EmployeeListReq) EmploymentQueries() ([]string, []any) {
	b := filter.New()
	if r.SiteID != nil {
		b.Eq("em.site_id", *r.SiteID)
	}
	if r.BrigadeID != nil {
		b.Eq("em.brigade_id", *r.BrigadeID)
	}
	if r.DepartmentID != nil {
		b.Eq("em.department_id", *r.DepartmentID)
	}
	b.Eq("em.position_code", r.PositionCode)
	return b.Build()
}

type EmployeeSaveReq struct {
	ID         *uuid.UUID `json:"id"`
	EmployeeNo string     `json:"employee_no" validate:"required,max=32"`
	LastName   string     `json:"last_name" validate:"required,max=100"`
	FirstName  string     `json:"first_name" validate:"required,max=100"`
	RegisterNo string     `json:"register_no" validate:"omitempty,max=20"`
	BirthDate  string     `json:"birth_date" validate:"omitempty,datetime=2006-01-02"`
	Gender     Gender     `json:"gender" validate:"omitempty,oneof=male female"`
	Phone      string     `json:"phone" validate:"omitempty,max=20"`
	Email      string     `json:"email" validate:"omitempty,email,max=150"`

	Address          JSONB  `json:"address"`
	EmergencyContact JSONB  `json:"emergency_contact"`
	BloodType        string `json:"blood_type" validate:"omitempty,max=5"`

	Status EmployeeStatus `json:"status" validate:"omitempty,oneof=active on_leave terminated"`
}

type EmployeeGetReq struct {
	ID uuid.UUID `json:"id" validate:"required"`
	// Хүчинтэй гэрээг тодорхойлох огноо. Хоосон бол өнөөдөр.
	OnDate string `json:"on_date" validate:"omitempty,datetime=2006-01-02"`
}

// EmployeeDetailResp — ажилтны дэлгэрэнгүй.
type EmployeeDetailResp struct {
	Employee    *Employee             `json:"employee"`
	Current     *Employment           `json:"current_employment"`
	History     []*Employment         `json:"employment_history"`
	Assignments []*EmployeeAssignment `json:"assignments"`
	HasUser     bool                  `json:"has_user"`
}

// EmployeeRow — жагсаалтын нэг мөр (гэрээний мэдээлэл хавсарсан).
type EmployeeRow struct {
	ID           uuid.UUID      `json:"id"`
	EmployeeNo   string         `json:"employee_no"`
	LastName     string         `json:"last_name"`
	FirstName    string         `json:"first_name"`
	Phone        string         `json:"phone"`
	Status       EmployeeStatus `json:"status"`
	PositionCode string         `json:"position_code"`
	PositionName string         `json:"position_name"`
	SiteID       *uuid.UUID     `json:"site_id"`
	SiteName     string         `json:"site_name"`
	BrigadeID    *uuid.UUID     `json:"brigade_id"`
	BrigadeName  string         `json:"brigade_name"`
	ContractType ContractType   `json:"contract_type"`
	StartDate    *JSONDate      `json:"start_date"`
}

type EmployeeTerminateReq struct {
	EmployeeID uuid.UUID `json:"employee_id" validate:"required"`
	EndDate    string    `json:"end_date" validate:"required,datetime=2006-01-02"`
	Reason     string    `json:"reason" validate:"required,max=200"`
}

// ── /employees/employment ────────────────────────────────────────────────

type EmploymentListReq struct {
	EmployeeID uuid.UUID `json:"employee_id" validate:"required"`
}

type EmploymentSaveReq struct {
	ID           *uuid.UUID   `json:"id"`
	EmployeeID   uuid.UUID    `json:"employee_id" validate:"required"`
	ContractNo   string       `json:"contract_no" validate:"omitempty,max=64"`
	ContractType ContractType `json:"contract_type" validate:"required,oneof=permanent fixed_term seasonal contractor"`
	PositionCode string       `json:"position_code" validate:"required,max=64"`

	DepartmentID *uuid.UUID `json:"department_id"`
	SiteID       *uuid.UUID `json:"site_id"`
	BrigadeID    *uuid.UUID `json:"brigade_id"`

	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"omitempty,datetime=2006-01-02"`

	PayType  PayType `json:"pay_type" validate:"required,oneof=hourly daily monthly piece_rate"`
	BaseRate float64 `json:"base_rate" validate:"gte=0"`

	ShiftTemplateCode string     `json:"shift_template_code" validate:"omitempty,max=64"`
	PayRuleSetID      *uuid.UUID `json:"pay_rule_set_id"`
	VahtaPattern      string     `json:"vahta_pattern" validate:"omitempty,max=20"`
}

// ── /employees/assignment ────────────────────────────────────────────────

type AssignmentSaveReq struct {
	ID         *uuid.UUID `json:"id"`
	EmployeeID uuid.UUID  `json:"employee_id" validate:"required"`
	SiteID     uuid.UUID  `json:"site_id" validate:"required"`
	BrigadeID  *uuid.UUID `json:"brigade_id"`
	FromDate   string     `json:"from_date" validate:"required,datetime=2006-01-02"`
	ToDate     string     `json:"to_date" validate:"omitempty,datetime=2006-01-02"`
	Reason     string     `json:"reason" validate:"omitempty,max=500"`
}

// ── /org/positions ───────────────────────────────────────────────────────

type PositionListReq struct {
	Search     string           `json:"search" validate:"omitempty,max=100"`
	Category   PositionCategory `json:"category" validate:"omitempty,oneof=worker operator driver engineer admin"`
	OnlyActive bool             `json:"only_active"`
}

func (r *PositionListReq) GetQueries() ([]string, []any) {
	b := filter.New()
	b.LikeAny([]string{"name", "code"}, r.Search)
	b.Eq("category", string(r.Category))
	if r.OnlyActive {
		b.Raw("is_active = ?", true)
	}
	return b.Build()
}

type PositionSaveReq struct {
	Code       string           `json:"code" validate:"required,max=64"`
	Name       string           `json:"name" validate:"required,max=200"`
	Category   PositionCategory `json:"category" validate:"required,oneof=worker operator driver engineer admin"`
	IsOperator bool             `json:"is_operator"`
	SortOrder  int              `json:"sort_order"`
	IsActive   *bool            `json:"is_active"`
}

// ── /admin/users ─────────────────────────────────────────────────────────

type UserListReq struct {
	Page   PageReq `json:"page"`
	Search string  `json:"search" validate:"omitempty,max=100"`
	Role   Role    `json:"role" validate:"omitempty,oneof=super hr site_manager foreman mechanic supply accountant employee"`
	Active *bool   `json:"is_active"`
}

func (r *UserListReq) GetQueries() ([]string, []any) {
	b := filter.New()
	b.Like("username", r.Search)
	b.Eq("role", string(r.Role))
	b.Bool("is_active", r.Active)
	return b.Build()
}

type UserSaveReq struct {
	ID         *uuid.UUID `json:"id"`
	Username   string     `json:"username" validate:"required,min=3,max=64,alphanum"`
	Password   string     `json:"password" validate:"omitempty,min=8,max=128"` // шинэ хэрэглэгчид заавал
	Role       Role       `json:"role" validate:"required,oneof=super hr site_manager foreman mechanic supply accountant employee"`
	EmployeeID *uuid.UUID `json:"employee_id"`
	Email      string     `json:"email" validate:"omitempty,email,max=150"`
	IsActive   *bool      `json:"is_active"`
}

type ResetPasswordReq struct {
	UserID      uuid.UUID `json:"user_id" validate:"required"`
	NewPassword string    `json:"new_password" validate:"required,min=8,max=128"`
}
