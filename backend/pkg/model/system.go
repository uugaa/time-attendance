package model

import (
	"github.com/google/uuid"
)

// AuditLog — бүх чухал үйлдлийн бүртгэл (§43).
//
// ⚠ Аудит бичлэг УСТГАГДАХГҮЙ, ӨӨРЧЛӨГДӨХГҮЙ. Тиймээс `Base` биш —
// `deleted_at`, `updated_at` талбаргүй. INSERT only.
//
// Үе 1-д орж байгаа шалтгаан: гэрээний өөрчлөлт, эрхийн өөрчлөлт,
// нэвтрэлтийн алдаа нь Үе 1-д аль хэдийн үүсдэг (§43-ийн заавал бүртгэх жагсаалт).
type AuditLog struct {
	ID          uuid.UUID    `json:"id" gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt   JSONDateTime `json:"created_at" gorm:"column:created_at;not null;default:now();index"`
	ActorUserID *uuid.UUID   `json:"actor_user_id" gorm:"column:actor_user_id;type:uuid;index"`
	ActorRole   Role         `json:"actor_role" gorm:"column:actor_role;type:varchar(30)"`
	Action      string       `json:"action" gorm:"column:action;type:varchar(100);not null;index"`
	Resource    string       `json:"resource" gorm:"column:resource;type:varchar(64);index"`
	ResourceID  *uuid.UUID   `json:"resource_id" gorm:"column:resource_id;type:uuid;index"`
	// ⚠ `default` таг ТАВИХГҮЙ. GORM нь default-тай багананд Go-гийн тэг утгыг
	// (false) INSERT-ээс ХАСДАГ тул DB-ийн default = true хүчин төгөлдөр болж,
	// амжилтгүй үйлдэл "амжилттай" болж бичигдэнэ (§43-ын бүх утга гуйвна).
	Success   bool   `json:"success" gorm:"column:success;not null"`
	Meta      JSONB  `json:"meta" gorm:"column:meta;type:jsonb"` // { before, after, reason }
	IPAddress string `json:"ip_address" gorm:"column:ip_address;type:varchar(64)"`
	UserAgent string `json:"user_agent" gorm:"column:user_agent;type:varchar(255)"`
	RequestID string `json:"request_id" gorm:"column:request_id;type:varchar(64)"`
}

// Аудитын үйлдлийн нэрс. Цэг тусгаарлагчтай: `<домэйн>.<үйлдэл>`.
const (
	AuditLoginFailed     = "auth.login_failed"
	AuditLoginSuccess    = "auth.login"
	AuditPasswordChanged = "auth.password_changed"
	AuditPasswordReset   = "auth.password_reset"

	AuditEmployeeCreated   = "employee.create"
	AuditEmployeeUpdated   = "employee.update"
	AuditEmployeeTerminate = "employee.terminate"

	AuditEmploymentCreated = "employment.create"
	AuditEmploymentUpdated = "employment.update"
	AuditAssignmentSaved   = "employee.assignment"

	AuditUserCreated = "user.create"
	AuditUserUpdated = "user.update"

	AuditSiteSaved       = "site.save"
	AuditSiteGeofence    = "site.geofence"
	AuditBrigadeSaved    = "brigade.save"
	AuditDepartmentSaved = "department.save"
)

// AuditListReq — /admin/audit/list.
type AuditListReq struct {
	Page       PageReq    `json:"page"`
	Action     string     `json:"action" validate:"omitempty,max=100"`
	Resource   string     `json:"resource" validate:"omitempty,max=64"`
	ResourceID *uuid.UUID `json:"resource_id"`
	ActorID    *uuid.UUID `json:"actor_user_id"`
	FromDate   string     `json:"from_date" validate:"omitempty,datetime=2006-01-02"`
	ToDate     string     `json:"to_date" validate:"omitempty,datetime=2006-01-02"`
}
