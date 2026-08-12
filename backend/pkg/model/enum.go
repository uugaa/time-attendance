package model

// Enum-ыг Go-д `type X string` + константууд + `Valid()` методоор.
// DB-д varchar(N) — Postgres enum ашиглахгүй (шинэ утга нэмэхэд migration хэрэгтэй болно) (§37).

// ── Роль (§5) ────────────────────────────────────────────────────────────

type Role string

const (
	RoleSuper       Role = "super"        // Системийн админ — бүх зүйл
	RoleHR          Role = "hr"           // ХН-ийн менежер
	RoleSiteManager Role = "site_manager" // Объектын дарга
	RoleForeman     Role = "foreman"      // Бригадир
	RoleMechanic    Role = "mechanic"     // Механикч
	RoleSupply      Role = "supply"       // Нярав / түлш хариуцагч
	RoleAccountant  Role = "accountant"   // Нягтлан (унших + экспорт)
	RoleEmployee    Role = "employee"     // Ажилтан — зөвхөн өөрийн өгөгдөл
)

// AllRoles нь бүх роль (seed, шалгалт, UI жагсаалтад).
var AllRoles = []Role{
	RoleSuper, RoleHR, RoleSiteManager, RoleForeman,
	RoleMechanic, RoleSupply, RoleAccountant, RoleEmployee,
}

// roleNames нь UI-д харуулах монгол нэр.
var roleNames = map[Role]string{
	RoleSuper:       "Системийн админ",
	RoleHR:          "ХН-ийн менежер",
	RoleSiteManager: "Объектын дарга",
	RoleForeman:     "Бригадир",
	RoleMechanic:    "Механикч",
	RoleSupply:      "Нярав",
	RoleAccountant:  "Нягтлан бодогч",
	RoleEmployee:    "Ажилтан",
}

func (r Role) String() string { return string(r) }

func (r Role) Name() string {
	if name, ok := roleNames[r]; ok {
		return name
	}
	return string(r)
}

func (r Role) Valid() bool {
	_, ok := roleNames[r]
	return ok
}

// IsSuper нь бүх зүйлд зөвшөөрөгдөх эсэх (§5).
func (r Role) IsSuper() bool { return r == RoleSuper }

// SeesAllSites нь байгууллагын хэмжээнд бүх объект харах эсэх.
// `site_manager`, `foreman` нь ЗӨВХӨН харьяалагдах объектоо харна (§5).
func (r Role) SeesAllSites() bool {
	switch r {
	case RoleSuper, RoleHR, RoleAccountant:
		return true
	}
	return false
}

// SeesOnlySelf нь зөвхөн өөрийн өгөгдлийг харах эсэх.
func (r Role) SeesOnlySelf() bool { return r == RoleEmployee }

// RoleStrings нь middleware-д дамжуулах мөрийн жагсаалт үүсгэнэ.
func RoleStrings(roles ...Role) []string {
	out := make([]string, len(roles))
	for i, r := range roles {
		out[i] = string(r)
	}
	return out
}

// ── Ерөнхий төлөв ────────────────────────────────────────────────────────

type Status string

const (
	StatusEnabled  Status = "enabled"
	StatusDisabled Status = "disabled"
)

func (s Status) Valid() bool { return s == StatusEnabled || s == StatusDisabled }

// ── Объектын төлөв (§6) ──────────────────────────────────────────────────

type SiteStatus string

const (
	SiteStatusPlanning  SiteStatus = "planning"
	SiteStatusActive    SiteStatus = "active"
	SiteStatusSuspended SiteStatus = "suspended"
	SiteStatusCompleted SiteStatus = "completed"
)

func (s SiteStatus) Valid() bool {
	switch s {
	case SiteStatusPlanning, SiteStatusActive, SiteStatusSuspended, SiteStatusCompleted:
		return true
	}
	return false
}

type SiteType string

const (
	SiteTypeRoad   SiteType = "road" // шугаман объект — тойрог geofence тохирохгүй (§12)
	SiteTypeBridge SiteType = "bridge"
	SiteTypePlant  SiteType = "plant"
	SiteTypeBase   SiteType = "base"
	SiteTypeOffice SiteType = "office"
)

func (s SiteType) Valid() bool {
	switch s {
	case SiteTypeRoad, SiteTypeBridge, SiteTypePlant, SiteTypeBase, SiteTypeOffice:
		return true
	}
	return false
}

type GeofenceType string

const (
	GeofenceCircle   GeofenceType = "circle"
	GeofencePolygon  GeofenceType = "polygon"
	GeofenceCorridor GeofenceType = "corridor" // зам барилгын шугаман объект
)

func (g GeofenceType) Valid() bool {
	switch g {
	case GeofenceCircle, GeofencePolygon, GeofenceCorridor:
		return true
	}
	return false
}

// ── Бригадын төрөл ───────────────────────────────────────────────────────

type BrigadeType string

const (
	BrigadeAsphalt   BrigadeType = "asphalt"
	BrigadeEarthwork BrigadeType = "earthwork"
	BrigadeBridge    BrigadeType = "bridge"
	BrigadeTransport BrigadeType = "transport"
	BrigadeRepair    BrigadeType = "repair"
)

func (b BrigadeType) Valid() bool {
	switch b {
	case BrigadeAsphalt, BrigadeEarthwork, BrigadeBridge, BrigadeTransport, BrigadeRepair:
		return true
	}
	return false
}

// ── Ажилтны төлөв (§7) ───────────────────────────────────────────────────

type EmployeeStatus string

const (
	EmployeeActive     EmployeeStatus = "active"
	EmployeeOnLeave    EmployeeStatus = "on_leave"
	EmployeeTerminated EmployeeStatus = "terminated"
)

func (s EmployeeStatus) Valid() bool {
	switch s {
	case EmployeeActive, EmployeeOnLeave, EmployeeTerminated:
		return true
	}
	return false
}

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

func (g Gender) Valid() bool { return g == GenderMale || g == GenderFemale }

// ── Хөдөлмөрийн гэрээ (§7) ───────────────────────────────────────────────

type ContractType string

const (
	ContractPermanent  ContractType = "permanent"
	ContractFixedTerm  ContractType = "fixed_term"
	ContractSeasonal   ContractType = "seasonal" // улирлын ажилтан давтагдан ажиллана (§4)
	ContractContractor ContractType = "contractor"
)

func (c ContractType) Valid() bool {
	switch c {
	case ContractPermanent, ContractFixedTerm, ContractSeasonal, ContractContractor:
		return true
	}
	return false
}

type PayType string

const (
	PayHourly    PayType = "hourly"
	PayDaily     PayType = "daily"
	PayMonthly   PayType = "monthly"
	PayPieceRate PayType = "piece_rate" // оператор: мото-цаг эсвэл м³ дээр (§28)
)

func (p PayType) Valid() bool {
	switch p {
	case PayHourly, PayDaily, PayMonthly, PayPieceRate:
		return true
	}
	return false
}

// ── Албан тушаалын ангилал ───────────────────────────────────────────────

type PositionCategory string

const (
	PositionWorker   PositionCategory = "worker"
	PositionOperator PositionCategory = "operator"
	PositionDriver   PositionCategory = "driver"
	PositionEngineer PositionCategory = "engineer"
	PositionAdmin    PositionCategory = "admin"
)

func (p PositionCategory) Valid() bool {
	switch p {
	case PositionWorker, PositionOperator, PositionDriver, PositionEngineer, PositionAdmin:
		return true
	}
	return false
}
