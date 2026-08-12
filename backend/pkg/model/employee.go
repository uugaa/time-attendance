package model

import (
	"time"

	"github.com/google/uuid"

	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// Position — албан тушаал (лавлах хүснэгт, §7).
type Position struct {
	BaseSlug
	Name                string           `json:"name" gorm:"column:name;type:varchar(200);not null"`
	Category            PositionCategory `json:"category" gorm:"column:category;type:varchar(30);not null;default:'worker'"`
	IsOperator          bool             `json:"is_operator" gorm:"column:is_operator;not null;default:false"`
	DefaultPayRuleSetID *uuid.UUID       `json:"default_pay_rule_set_id" gorm:"column:default_pay_rule_set_id;type:uuid"`
	SortOrder           int              `json:"sort_order" gorm:"column:sort_order;not null;default:0"`
	IsActive            bool             `json:"is_active" gorm:"column:is_active;not null"` // default таг тавихгүй — доорх User.IsActive-ийн тайлбарыг үз
}

// Employee — ХҮН (§7). Тогтмол мэдээлэл. Хөдөлмөрийн харилцаа нь `Employment`-д.
type Employee struct {
	Base
	EmployeeNo string `json:"employee_no" gorm:"column:employee_no;type:varchar(32);not null;index"`
	LastName   string `json:"last_name" gorm:"column:last_name;type:varchar(100);not null"`
	FirstName  string `json:"first_name" gorm:"column:first_name;type:varchar(100);not null"`
	RegisterNo string `json:"register_no" gorm:"column:register_no;type:varchar(20);index"`

	BirthDate *JSONDate `json:"birth_date" gorm:"column:birth_date;type:date"`
	Gender    Gender    `json:"gender" gorm:"column:gender;type:varchar(10)"`
	Phone     string    `json:"phone" gorm:"column:phone;type:varchar(20);index"`
	Email     string    `json:"email" gorm:"column:email;type:varchar(150)"`

	Address          JSONB  `json:"address" gorm:"column:address;type:jsonb"`
	EmergencyContact JSONB  `json:"emergency_contact" gorm:"column:emergency_contact;type:jsonb"`
	PhotoKey         string `json:"photo_key" gorm:"column:photo_key;type:varchar(255)"`
	BloodType        string `json:"blood_type" gorm:"column:blood_type;type:varchar(5)"` // талбайн ажилд ач холбогдолтой

	Status EmployeeStatus `json:"status" gorm:"column:status;type:varchar(20);not null;default:'active'"`

	// Хариултад ачаалагдана
	CurrentEmployment *Employment `json:"current_employment,omitempty" gorm:"-"`
}

// FullName нь "Овог Нэр" хэлбэр.
func (e *Employee) FullName() string {
	if e == nil {
		return ""
	}
	return e.LastName + " " + e.FirstName
}

// ShortName нь "Овгийн эхний үсэг. Нэр" — жагсаалт, табельд (жишээ: "Д. Батбаяр").
func (e *Employee) ShortName() string {
	if e == nil {
		return ""
	}
	r := []rune(e.LastName)
	if len(r) == 0 {
		return e.FirstName
	}
	return string(r[0]) + ". " + e.FirstName
}

// IsMinor нь тухайн огноонд насанд хүрээгүй эсэхийг заана.
// Шөнийн ажлын хязгаарлалтад ашиглагдана (§18 анхааруулга).
func (e *Employee) IsMinor(at time.Time) bool {
	if e == nil || e.BirthDate == nil || e.BirthDate.IsZero() {
		return false
	}
	return e.BirthDate.Time().AddDate(18, 0, 0).After(at)
}

// Employment — ХӨДӨЛМӨРИЙН ХАРИЛЦАА (§7). ТҮҮХ ХАДГАЛАГДАНА.
//
// ⚠ Цаг тооцоолохдоо `work_date`-д ХҮЧИНТЭЙ БАЙСАН мөрийг ашиглана.
// Одоогийн мөрийг ашиглавал өнгөрсөн сарын табель өөрчлөгдөнө (§52).
type Employment struct {
	Base
	EmployeeID   uuid.UUID    `json:"employee_id" gorm:"column:employee_id;type:uuid;not null;index"`
	ContractNo   string       `json:"contract_no" gorm:"column:contract_no;type:varchar(64)"`
	ContractType ContractType `json:"contract_type" gorm:"column:contract_type;type:varchar(20);not null;default:'permanent'"`
	PositionCode string       `json:"position_code" gorm:"column:position_code;type:varchar(64);index"`

	DepartmentID *uuid.UUID `json:"department_id" gorm:"column:department_id;type:uuid;index"`
	SiteID       *uuid.UUID `json:"site_id" gorm:"column:site_id;type:uuid;index"`
	BrigadeID    *uuid.UUID `json:"brigade_id" gorm:"column:brigade_id;type:uuid;index"`

	StartDate JSONDate  `json:"start_date" gorm:"column:start_date;type:date;not null;index"`
	EndDate   *JSONDate `json:"end_date" gorm:"column:end_date;type:date;index"` // nil = идэвхтэй

	PayType  PayType `json:"pay_type" gorm:"column:pay_type;type:varchar(20);not null;default:'monthly'"`
	BaseRate float64 `json:"base_rate" gorm:"column:base_rate;type:numeric(18,2);not null;default:0"`

	ShiftTemplateCode string     `json:"shift_template_code" gorm:"column:shift_template_code;type:varchar(64)"`
	PayRuleSetID      *uuid.UUID `json:"pay_rule_set_id" gorm:"column:pay_rule_set_id;type:uuid"`
	VahtaPattern      string     `json:"vahta_pattern" gorm:"column:vahta_pattern;type:varchar(20)"` // "14/14", хоосон = вахтгүй

	TerminationReason string `json:"termination_reason" gorm:"column:termination_reason;type:varchar(200)"`

	Position *Position `json:"position,omitempty" gorm:"foreignKey:PositionCode;references:Code"`
}

// ActiveOn нь тухайн огноонд гэрээ хүчинтэй эсэхийг шалгана.
//
//	start_date <= date AND (end_date IS NULL OR end_date >= date)
func (e *Employment) ActiveOn(date time.Time) bool {
	if e == nil {
		return false
	}
	d := util.DateOnlyUTC(date)
	if util.DateOnlyUTC(e.StartDate.Time()).After(d) {
		return false
	}
	if e.EndDate != nil && !e.EndDate.IsZero() && util.DateOnlyUTC(e.EndDate.Time()).Before(d) {
		return false
	}
	return true
}

// IsActive нь одоогийн байдлаар хүчинтэй эсэх.
func (e *Employment) IsActive() bool { return e.ActiveOn(util.LocalNow()) }

// IsVahta нь вахтын горимтой эсэх (§16).
func (e *Employment) IsVahta() bool { return e != nil && e.VahtaPattern != "" }

// EmployeeAssignment — түр томилолт өөр объект руу (§6).
// Ажилтан үндсэн бригадаасаа өөр объект дээр түр ажиллах үед.
type EmployeeAssignment struct {
	Base
	EmployeeID uuid.UUID  `json:"employee_id" gorm:"column:employee_id;type:uuid;not null;index"`
	SiteID     uuid.UUID  `json:"site_id" gorm:"column:site_id;type:uuid;not null;index"`
	BrigadeID  *uuid.UUID `json:"brigade_id" gorm:"column:brigade_id;type:uuid"`
	FromDate   JSONDate   `json:"from_date" gorm:"column:from_date;type:date;not null;index"`
	ToDate     *JSONDate  `json:"to_date" gorm:"column:to_date;type:date;index"`
	Reason     string     `json:"reason" gorm:"column:reason;type:varchar(500)"`
	CreatedBy  *uuid.UUID `json:"created_by" gorm:"column:created_by;type:uuid"`
}

// ActiveOn нь тухайн огноонд томилолт хүчинтэй эсэх.
func (a *EmployeeAssignment) ActiveOn(date time.Time) bool {
	if a == nil {
		return false
	}
	d := util.DateOnlyUTC(date)
	if util.DateOnlyUTC(a.FromDate.Time()).After(d) {
		return false
	}
	if a.ToDate != nil && !a.ToDate.IsZero() && util.DateOnlyUTC(a.ToDate.Time()).Before(d) {
		return false
	}
	return true
}

// User — системийн хэрэглэгч (§7). Бүх ажилтан хэрэглэгчгүй.
type User struct {
	Base
	Username     string     `json:"username" gorm:"column:username;type:varchar(64);not null;index"`
	PasswordHash string     `json:"-" gorm:"column:password_hash;type:varchar(255);not null"` // ХЭЗЭЭ Ч JSON-д гарахгүй
	Role         Role       `json:"role" gorm:"column:role;type:varchar(30);not null;index"`
	EmployeeID   *uuid.UUID `json:"employee_id" gorm:"column:employee_id;type:uuid;index"`
	Email        string     `json:"email" gorm:"column:email;type:varchar(150)"`
	// ⚠ `default:true` ТАВИХГҮЙ. GORM нь default-тай багананд `false`-ыг
	// INSERT-ээс хасдаг тул идэвхгүйгээр үүсгэсэн хэрэглэгч чимээгүй идэвхтэй
	// болно — эрхийн цоорхой. Утгыг Go талд үргэлж тодорхой ононо.
	IsActive           bool       `json:"is_active" gorm:"column:is_active;not null"`
	LastLoginAt        *time.Time `json:"last_login_at" gorm:"column:last_login_at"`
	MustChangePassword bool       `json:"must_change_password" gorm:"column:must_change_password;not null;default:false"`

	Employee *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
}
