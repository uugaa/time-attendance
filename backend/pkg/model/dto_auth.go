package model

import (
	"time"

	"github.com/google/uuid"
)

// ── /auth (§38) ──────────────────────────────────────────────────────────

type LoginReq struct {
	Username string `json:"username" validate:"required,min=3,max=64"`
	Password string `json:"password" validate:"required,min=6,max=128"`
}

type RefreshReq struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutReq struct {
	RefreshToken string `json:"refresh_token"`
}

type ChangePasswordReq struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=128"`
}

// LoginResp — нэвтрэлтийн хариу. `access_token` нь opaque UUID (§42).
type LoginResp struct {
	AccessToken        string    `json:"access_token"`
	RefreshToken       string    `json:"refresh_token"`
	TokenType          string    `json:"token_type"`
	ExpiresAt          time.Time `json:"expires_at"`
	MustChangePassword bool      `json:"must_change_password"`
	Profile            *MeResp   `json:"profile"`
}

// MeResp — /auth/me. Хэрэглэгчийн профайл + эрх + харьяалагдах объект.
// Frontend нь энэ мэдээллээр цэс, товчны эрхийг тодорхойлно (UI тав тух —
// жинхэнэ хамгаалалт backend дээр, §45).
type MeResp struct {
	UserID     uuid.UUID   `json:"user_id"`
	Username   string      `json:"username"`
	Role       Role        `json:"role"`
	RoleName   string      `json:"role_name"`
	EmployeeID *uuid.UUID  `json:"employee_id"`
	FullName   string      `json:"full_name"`
	Position   string      `json:"position"`
	SiteIDs    []uuid.UUID `json:"site_ids"`
	BrigadeIDs []uuid.UUID `json:"brigade_ids"`
	Sites      []SiteBrief `json:"sites"`
	Timezone   string      `json:"timezone"`
	ServerTime time.Time   `json:"server_time"`
}

// SiteBrief нь объектын товч мэдээлэл (цэс, сонголтод).
type SiteBrief struct {
	ID   uuid.UUID  `json:"id"`
	Code string     `json:"code"`
	Name string     `json:"name"`
	Type SiteType   `json:"site_type"`
	Stat SiteStatus `json:"status"`
}
