// Package model нь GORM entity, DTO ба ТЕСТЛЭГДЭХ ЦЭВЭР ФУНКЦҮҮДийг агуулна.
// Цаг тооцох дүрмийн логик ЭНД байна — service эсвэл SQL дотор БИШ (§17, §51.4).
//
// `model` нь `service`-ийг импортлохгүй.
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// ⚠ Entity-үүд `TableName()` метод ТОДОРХОЙЛОХГҮЙ.
//
// GORM-д `TableName()` нь NamingStrategy-г бүрэн дардаг тул config-ийн
// хүснэгтийн угтвар (`postgre.table_prefix`) үйлчлэхээ болино. Хүснэгтийн
// нэр нь struct-ийн нэрээс автоматаар гарна:
//
//	Employment          → t_employment
//	EmployeeAssignment  → t_employee_assignment
//	AuditLog            → t_audit_log
//
// Түүхий SQL дотор нэр хэрэгтэй бол `model.Pg().Table("employment")`.

// Base нь UUID түлхүүртэй бүх entity-ийн суурь (§37).
type Base struct {
	ID        uuid.UUID      `json:"id" gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time      `json:"created_at" gorm:"column:created_at;not null;default:now()"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"column:deleted_at;index;default:null"`
}

// BeforeCreate нь ID ба цагийг баталгаажуулна.
func (b *Base) BeforeCreate(*gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	now := util.NowUTC()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
	return nil
}

// BeforeUpdate нь өөрчлөлтийн цагийг тэмдэглэнэ.
func (b *Base) BeforeUpdate(*gorm.DB) error {
	b.UpdatedAt = util.NowUTC()
	return nil
}

// GetID нь generic функцүүдэд entity-ийн түлхүүрийг авах интерфэйс.
func (b *Base) GetID() uuid.UUID { return b.ID }

// BaseSlug нь код түлхүүртэй лавлах хүснэгтүүдийн суурь
// (position, work_type, shift_template, absence_type г.м).
// Эдгээр нь soft delete-гүй — устгах биш идэвхгүй болгоно.
type BaseSlug struct {
	Code      string    `json:"code" gorm:"column:code;type:varchar(64);primaryKey"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;not null;default:now()"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (b *BaseSlug) BeforeCreate(*gorm.DB) error {
	now := util.NowUTC()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
	return nil
}

func (b *BaseSlug) BeforeUpdate(*gorm.DB) error {
	b.UpdatedAt = util.NowUTC()
	return nil
}

// Identifiable нь Base-тэй entity-үүдийн нийтлэг интерфэйс.
type Identifiable interface {
	GetID() uuid.UUID
}
