package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// ⚠ Value() нь ЗААВАЛ `string` буцаана. `[]byte` буцаавал simple protocol дээр
// `bytea` болж хувирч, `jsonb` багана хүлээж авахгүй (§37).

// ── JSONB ────────────────────────────────────────────────────────────────

// JSONB нь чөлөөт бүтэцтэй JSON багана (meta, settings, conflict_detail).
type JSONB map[string]any

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSONB) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	b, err := toBytes(src)
	if err != nil {
		return fmt.Errorf("JSONB: %w", err)
	}
	return json.Unmarshal(b, j)
}

func (JSONB) GormDataType() string                          { return "jsonb" }
func (JSONB) GormDBDataType(*gorm.DB, *schema.Field) string { return "jsonb" }

// ── JSONArray ────────────────────────────────────────────────────────────

// JSONArray нь объектын массив (shift_pattern.days, approval_chain).
type JSONArray []any

func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (j *JSONArray) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	b, err := toBytes(src)
	if err != nil {
		return fmt.Errorf("JSONArray: %w", err)
	}
	return json.Unmarshal(b, j)
}

func (JSONArray) GormDataType() string                          { return "jsonb" }
func (JSONArray) GormDBDataType(*gorm.DB, *schema.Field) string { return "jsonb" }

// ── StringArray ──────────────────────────────────────────────────────────

// StringArray нь мөрийн массив (flags: ["geofence_warning","clock_skew"]).
// jsonb-д хадгалагдана — Postgres text[]-ээс уян хатан, GORM-той тохиромжтой.
type StringArray []string

func (s StringArray) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (s *StringArray) Scan(src any) error {
	if src == nil {
		*s = nil
		return nil
	}
	b, err := toBytes(src)
	if err != nil {
		return fmt.Errorf("StringArray: %w", err)
	}
	return json.Unmarshal(b, s)
}

func (StringArray) GormDataType() string                          { return "jsonb" }
func (StringArray) GormDBDataType(*gorm.DB, *schema.Field) string { return "jsonb" }

// Has нь тэмдэглэгээ байгаа эсэхийг шалгана.
func (s StringArray) Has(flag string) bool {
	for _, v := range s {
		if v == flag {
			return true
		}
	}
	return false
}

// Add нь давхардуулахгүйгээр тэмдэглэгээ нэмнэ.
func (s StringArray) Add(flags ...string) StringArray {
	for _, f := range flags {
		if !s.Has(f) {
			s = append(s, f)
		}
	}
	return s
}

// ── JSONDate ─────────────────────────────────────────────────────────────

// JSONDate нь ЦАГИЙН БҮСГҮЙ огноо — `work_date`, `start_date` г.м (§44).
// PostgreSQL `date` төрөлтэй харгалзана. JSON-д "2006-01-02".
type JSONDate time.Time

func (d JSONDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(d).Format(util.DateLayout))
}

func (d *JSONDate) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*d = JSONDate(time.Time{})
		return nil
	}
	// Огноог UTC-д цэвэр огноо болгон хадгална — цагийн бүсийн шилжилтээс
	// болж өдөр урагш/хойш явахаас сэргийлнэ.
	t, err := time.Parse(util.DateLayout, s)
	if err != nil {
		return fmt.Errorf("%s: %q", util.ErrInvalidDate.Message, s)
	}
	*d = JSONDate(t)
	return nil
}

func (d JSONDate) Value() (driver.Value, error) {
	t := time.Time(d)
	if t.IsZero() {
		return nil, nil
	}
	return t.Format(util.DateLayout), nil
}

func (d *JSONDate) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*d = JSONDate(time.Time{})
	case time.Time:
		*d = JSONDate(time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC))
	case string:
		t, err := time.Parse(util.DateLayout, v)
		if err != nil {
			return err
		}
		*d = JSONDate(t)
	case []byte:
		t, err := time.Parse(util.DateLayout, string(v))
		if err != nil {
			return err
		}
		*d = JSONDate(t)
	default:
		return fmt.Errorf("JSONDate: дэмжигдээгүй төрөл %T", src)
	}
	return nil
}

func (JSONDate) GormDataType() string                          { return "date" }
func (JSONDate) GormDBDataType(*gorm.DB, *schema.Field) string { return "date" }

func (d JSONDate) Time() time.Time { return time.Time(d) }
func (d JSONDate) String() string  { return time.Time(d).Format(util.DateLayout) }
func (d JSONDate) IsZero() bool    { return time.Time(d).IsZero() }

// NewDate нь мөрөөс JSONDate үүсгэнэ.
func NewDate(s string) (JSONDate, error) {
	t, err := time.Parse(util.DateLayout, s)
	if err != nil {
		return JSONDate{}, fmt.Errorf("%s: %q", util.ErrInvalidDate.Message, s)
	}
	return JSONDate(t), nil
}

// ── JSONDateTime ─────────────────────────────────────────────────────────

// JSONDateTime нь RFC3339 цаг (UTC-д хадгалагдана).
type JSONDateTime time.Time

func (d JSONDateTime) MarshalJSON() ([]byte, error) {
	t := time.Time(d)
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.UTC().Format(time.RFC3339))
}

func (d *JSONDateTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*d = JSONDateTime(time.Time{})
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fmt.Errorf("цагийн формат буруу (RFC3339 хүлээж байна): %q", s)
	}
	*d = JSONDateTime(t.UTC())
	return nil
}

func (d JSONDateTime) Value() (driver.Value, error) {
	t := time.Time(d)
	if t.IsZero() {
		return nil, nil
	}
	return t.UTC(), nil
}

func (d *JSONDateTime) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*d = JSONDateTime(time.Time{})
	case time.Time:
		*d = JSONDateTime(v.UTC())
	default:
		return fmt.Errorf("JSONDateTime: дэмжигдээгүй төрөл %T", src)
	}
	return nil
}

func (d JSONDateTime) Time() time.Time { return time.Time(d) }
func (d JSONDateTime) IsZero() bool    { return time.Time(d).IsZero() }

func toBytes(src any) ([]byte, error) {
	switch v := src.(type) {
	case []byte:
		return v, nil
	case string:
		return []byte(v), nil
	default:
		return nil, fmt.Errorf("дэмжигдээгүй төрөл %T", src)
	}
}
