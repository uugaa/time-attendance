package model

import (
	"github.com/google/uuid"

	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
)

// ── /org/departments ─────────────────────────────────────────────────────

type DepartmentListReq struct {
	Search   string     `json:"search" validate:"omitempty,max=100"`
	ParentID *uuid.UUID `json:"parent_id"`
	Status   Status     `json:"status" validate:"omitempty,oneof=enabled disabled"`
}

func (r *DepartmentListReq) GetQueries() ([]string, []any) {
	b := filter.New()
	b.Like("name", r.Search)
	b.Eq("status", string(r.Status))
	if r.ParentID != nil {
		b.Eq("parent_id", *r.ParentID)
	}
	return b.Build()
}

type DepartmentSaveReq struct {
	ID             *uuid.UUID `json:"id"` // nil = шинэ
	ParentID       *uuid.UUID `json:"parent_id"`
	Name           string     `json:"name" validate:"required,max=200"`
	Code           string     `json:"code" validate:"omitempty,max=64"`
	HeadEmployeeID *uuid.UUID `json:"head_employee_id"`
	Status         Status     `json:"status" validate:"omitempty,oneof=enabled disabled"`
}

// ── /org/sites ───────────────────────────────────────────────────────────

type SiteListReq struct {
	Page     PageReq    `json:"page"`
	Search   string     `json:"search" validate:"omitempty,max=100"`
	SiteType SiteType   `json:"site_type" validate:"omitempty,oneof=road bridge plant base office"`
	Status   SiteStatus `json:"status" validate:"omitempty,oneof=planning active suspended completed"`
}

func (r *SiteListReq) GetQueries() ([]string, []any) {
	b := filter.New()
	b.LikeAny([]string{"name", "code", "contract_no"}, r.Search)
	b.Eq("site_type", string(r.SiteType))
	b.Eq("status", string(r.Status))
	return b.Build()
}

type SiteSaveReq struct {
	ID         *uuid.UUID `json:"id"`
	Code       string     `json:"code" validate:"required,max=64"`
	Name       string     `json:"name" validate:"required,max=200"`
	ContractNo string     `json:"contract_no" validate:"omitempty,max=64"`
	SiteType   SiteType   `json:"site_type" validate:"required,oneof=road bridge plant base office"`

	Lat *float64 `json:"lat" validate:"omitempty,gte=-90,lte=90"`
	Lng *float64 `json:"lng" validate:"omitempty,gte=-180,lte=180"`

	StartDate         string     `json:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate           string     `json:"end_date" validate:"omitempty,datetime=2006-01-02"`
	ManagerEmployeeID *uuid.UUID `json:"manager_employee_id"`
	Status            SiteStatus `json:"status" validate:"omitempty,oneof=planning active suspended completed"`
}

// SiteGeofenceReq — geofence тохируулах (§12).
// Зам барилгын шугаман объектод `corridor`, эсвэл `polygon` ашиглана.
type SiteGeofenceReq struct {
	SiteID          uuid.UUID    `json:"site_id" validate:"required"`
	GeofenceType    GeofenceType `json:"geofence_type" validate:"required,oneof=circle polygon corridor"`
	Lat             *float64     `json:"lat" validate:"omitempty,gte=-90,lte=90"`
	Lng             *float64     `json:"lng" validate:"omitempty,gte=-180,lte=180"`
	GeofenceRadiusM int          `json:"geofence_radius_m" validate:"omitempty,gte=0,lte=100000"`
	// [[lat,lng], …] — polygon эсвэл коридорын тэнхлэг
	GeofencePolygon []([]float64) `json:"geofence_polygon" validate:"omitempty,dive,len=2"`
	CorridorWidthM  int           `json:"corridor_width_m" validate:"omitempty,gte=0,lte=10000"`
}

// ── /org/brigades ────────────────────────────────────────────────────────

type BrigadeListReq struct {
	SiteID      *uuid.UUID  `json:"site_id"`
	Search      string      `json:"search" validate:"omitempty,max=100"`
	BrigadeType BrigadeType `json:"brigade_type" validate:"omitempty,oneof=asphalt earthwork bridge transport repair"`
	Status      Status      `json:"status" validate:"omitempty,oneof=enabled disabled"`
}

func (r *BrigadeListReq) GetQueries() ([]string, []any) {
	b := filter.New()
	if r.SiteID != nil {
		b.Eq("site_id", *r.SiteID)
	}
	b.LikeAny([]string{"name", "code"}, r.Search)
	b.Eq("brigade_type", string(r.BrigadeType))
	b.Eq("status", string(r.Status))
	return b.Build()
}

type BrigadeSaveReq struct {
	ID                *uuid.UUID  `json:"id"`
	SiteID            uuid.UUID   `json:"site_id" validate:"required"`
	Name              string      `json:"name" validate:"required,max=200"`
	Code              string      `json:"code" validate:"omitempty,max=64"`
	ForemanEmployeeID *uuid.UUID  `json:"foreman_employee_id"`
	BrigadeType       BrigadeType `json:"brigade_type" validate:"omitempty,oneof=asphalt earthwork bridge transport repair"`
	Status            Status      `json:"status" validate:"omitempty,oneof=enabled disabled"`
}

type BrigadeMembersReq struct {
	BrigadeID uuid.UUID `json:"brigade_id" validate:"required"`
	// Тухайн огноонд ХҮЧИНТЭЙ байсан бүрэлдэхүүн. Хоосон бол өнөөдөр.
	OnDate string `json:"on_date" validate:"omitempty,datetime=2006-01-02"`
}

// ── /org/tree ────────────────────────────────────────────────────────────

// OrgTreeResp — алба/объект/бригадын мод.
type OrgTreeResp struct {
	Organization *Organization `json:"organization"`
	Departments  []*Department `json:"departments"`
	Sites        []*SiteNode   `json:"sites"`
}

type SiteNode struct {
	*Site
	Brigades []*BrigadeNode `json:"brigades"`
}

type BrigadeNode struct {
	*Brigade
	MemberCount int `json:"member_count"`
}
