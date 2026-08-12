package model

import "github.com/google/uuid"

// Organization — компани (§6). MVP-д нэг мөр, гэхдээ олон компанийн бүтцийг
// анхнаас нь дэмжинэ (холдингийн салбар компаниуд).
type Organization struct {
	Base
	Name       string `json:"name" gorm:"column:name;type:varchar(200);not null"`
	RegisterNo string `json:"register_no" gorm:"column:register_no;type:varchar(20)"`
	Code       string `json:"code" gorm:"column:code;type:varchar(64);not null;index"`
	Timezone   string `json:"timezone" gorm:"column:timezone;type:varchar(64);not null;default:'Asia/Ulaanbaatar'"`
	Settings   JSONB  `json:"settings" gorm:"column:settings;type:jsonb"`
	Status     Status `json:"status" gorm:"column:status;type:varchar(20);not null;default:'enabled'"`
}

// Department — алба, хэлтэс. Мод хэлбэртэй (`parent_id` өөрөө өөрийгөө заана).
type Department struct {
	Base
	OrganizationID uuid.UUID  `json:"organization_id" gorm:"column:organization_id;type:uuid;not null;index"`
	ParentID       *uuid.UUID `json:"parent_id" gorm:"column:parent_id;type:uuid;index"`
	Name           string     `json:"name" gorm:"column:name;type:varchar(200);not null"`
	Code           string     `json:"code" gorm:"column:code;type:varchar(64);index"`
	HeadEmployeeID *uuid.UUID `json:"head_employee_id" gorm:"column:head_employee_id;type:uuid"`
	Status         Status     `json:"status" gorm:"column:status;type:varchar(20);not null;default:'enabled'"`

	// Модны хариултад ашиглагдана — DB-д хадгалагдахгүй
	Children []*Department `json:"children,omitempty" gorm:"-"`
}

// Site — объект / төсөл (§6). Систем дэх бүх өртөг эцэстээ энд нийлнэ.
type Site struct {
	Base
	OrganizationID uuid.UUID `json:"organization_id" gorm:"column:organization_id;type:uuid;not null;index"`
	Code           string    `json:"code" gorm:"column:code;type:varchar(64);not null;index"`
	Name           string    `json:"name" gorm:"column:name;type:varchar(200);not null"`
	ContractNo     string    `json:"contract_no" gorm:"column:contract_no;type:varchar(64)"`
	SiteType       SiteType  `json:"site_type" gorm:"column:site_type;type:varchar(30);not null;default:'road'"`

	// Geofence (§12). Зам барилгын объект нь ШУГАМАН тул `corridor` төрөл
	// анхнаасаа дэмжигдэнэ — тойрог тохирохгүй.
	Lat             *float64     `json:"lat" gorm:"column:lat;type:numeric(10,7)"`
	Lng             *float64     `json:"lng" gorm:"column:lng;type:numeric(10,7)"`
	GeofenceType    GeofenceType `json:"geofence_type" gorm:"column:geofence_type;type:varchar(20);default:'circle'"`
	GeofenceRadiusM int          `json:"geofence_radius_m" gorm:"column:geofence_radius_m;default:500"`
	GeofencePolygon JSONArray    `json:"geofence_polygon" gorm:"column:geofence_polygon;type:jsonb"`
	CorridorWidthM  int          `json:"corridor_width_m" gorm:"column:corridor_width_m;default:0"`

	StartDate         *JSONDate  `json:"start_date" gorm:"column:start_date;type:date"`
	EndDate           *JSONDate  `json:"end_date" gorm:"column:end_date;type:date"`
	ManagerEmployeeID *uuid.UUID `json:"manager_employee_id" gorm:"column:manager_employee_id;type:uuid"`
	Status            SiteStatus `json:"status" gorm:"column:status;type:varchar(20);not null;default:'planning'"`
}

// Brigade — бригад / звено (§6). Бригадир бол өдөр тутмын ирцийн ЭХ СУРВАЛЖ (§14).
type Brigade struct {
	Base
	SiteID            uuid.UUID   `json:"site_id" gorm:"column:site_id;type:uuid;not null;index"`
	Name              string      `json:"name" gorm:"column:name;type:varchar(200);not null"`
	Code              string      `json:"code" gorm:"column:code;type:varchar(64);index"`
	ForemanEmployeeID *uuid.UUID  `json:"foreman_employee_id" gorm:"column:foreman_employee_id;type:uuid;index"`
	BrigadeType       BrigadeType `json:"brigade_type" gorm:"column:brigade_type;type:varchar(30)"`
	Status            Status      `json:"status" gorm:"column:status;type:varchar(20);not null;default:'enabled'"`
}
