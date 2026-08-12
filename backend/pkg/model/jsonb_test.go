package model

import (
	"encoding/json"
	"testing"
	"time"
)

// JSONB-ийн Value() нь ЗААВАЛ string буцаана. []byte буцаавал simple protocol
// дээр bytea болж хувирч, jsonb багана хүлээж авахгүй (§37).
func TestJSONBValueReturnsString(t *testing.T) {
	j := JSONB{"lat": 47.9184, "geofence_ok": true}
	v, err := j.Value()
	if err != nil {
		t.Fatalf("Value() алдаа: %v", err)
	}
	if _, ok := v.(string); !ok {
		t.Fatalf("Value() нь string буцаах ёстой, гарсан: %T", v)
	}
}

func TestJSONBRoundTrip(t *testing.T) {
	original := JSONB{"lat": 47.9184, "lng": 106.9177, "geofence_ok": true}

	raw, err := original.Value()
	if err != nil {
		t.Fatalf("Value() алдаа: %v", err)
	}

	var scanned JSONB
	if err := scanned.Scan(raw); err != nil {
		t.Fatalf("Scan() алдаа: %v", err)
	}
	if scanned["lat"] != 47.9184 || scanned["geofence_ok"] != true {
		t.Fatalf("round-trip зөрсөн: %+v", scanned)
	}

	// DB-ээс []byte хэлбэрээр ирэх тохиолдол
	var fromBytes JSONB
	if err := fromBytes.Scan([]byte(raw.(string))); err != nil {
		t.Fatalf("Scan([]byte) алдаа: %v", err)
	}
	if fromBytes["lng"] != 106.9177 {
		t.Fatalf("[]byte-аас scan хийхэд зөрсөн: %+v", fromBytes)
	}
}

func TestJSONBNil(t *testing.T) {
	var j JSONB
	v, err := j.Value()
	if err != nil || v != nil {
		t.Fatalf("nil JSONB нь NULL байх ёстой, гарсан: %v, %v", v, err)
	}
	if err := j.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) алдаа: %v", err)
	}
}

func TestStringArrayFlags(t *testing.T) {
	flags := StringArray{}
	flags = flags.Add("geofence_warning", "clock_skew", "geofence_warning")

	if len(flags) != 2 {
		t.Fatalf("давхардсан тэмдэглэгээ нэмэгдсэн: %+v", flags)
	}
	if !flags.Has("clock_skew") || flags.Has("mock_location") {
		t.Fatalf("Has() буруу: %+v", flags)
	}

	raw, err := flags.Value()
	if err != nil {
		t.Fatalf("Value() алдаа: %v", err)
	}
	var scanned StringArray
	if err := scanned.Scan(raw); err != nil {
		t.Fatalf("Scan() алдаа: %v", err)
	}
	if len(scanned) != 2 || !scanned.Has("geofence_warning") {
		t.Fatalf("round-trip зөрсөн: %+v", scanned)
	}
}

// JSONDate нь ЦАГИЙН БҮСГҮЙ. Цагийн бүсийн шилжилтээс болж өдөр урагш/хойш
// явах нь шөнийн ээлжийн тооцоог гуйвуулна (§44).
func TestJSONDateNoTimezoneShift(t *testing.T) {
	d, err := NewDate("2026-08-12")
	if err != nil {
		t.Fatalf("NewDate алдаа: %v", err)
	}
	if got := d.String(); got != "2026-08-12" {
		t.Fatalf("огноо шилжсэн: %s", got)
	}

	v, err := d.Value()
	if err != nil {
		t.Fatalf("Value() алдаа: %v", err)
	}
	if v != "2026-08-12" {
		t.Fatalf("DB-д бичигдэх утга буруу: %v", v)
	}

	// PostgreSQL `date` баганаас time.Time хэлбэрээр ирнэ
	var scanned JSONDate
	if err := scanned.Scan(time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Scan алдаа: %v", err)
	}
	if scanned.String() != "2026-08-12" {
		t.Fatalf("Scan хийсний дараа огноо шилжсэн: %s", scanned.String())
	}
}

func TestJSONDateJSON(t *testing.T) {
	type payload struct {
		WorkDate JSONDate `json:"work_date"`
	}
	var p payload
	if err := json.Unmarshal([]byte(`{"work_date":"2026-08-12"}`), &p); err != nil {
		t.Fatalf("Unmarshal алдаа: %v", err)
	}
	if p.WorkDate.String() != "2026-08-12" {
		t.Fatalf("Unmarshal буруу: %s", p.WorkDate.String())
	}

	out, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal алдаа: %v", err)
	}
	if string(out) != `{"work_date":"2026-08-12"}` {
		t.Fatalf("Marshal буруу: %s", out)
	}
}

func TestJSONDateTimeIsUTC(t *testing.T) {
	// Улаанбаатарын цагаар ирсэн утга UTC-д хадгалагдана (§44)
	loc := time.FixedZone("UB", 8*3600)
	local := time.Date(2026, 8, 12, 9, 3, 22, 0, loc)

	d := JSONDateTime(local)
	v, err := d.Value()
	if err != nil {
		t.Fatalf("Value() алдаа: %v", err)
	}
	stored, ok := v.(time.Time)
	if !ok {
		t.Fatalf("Value() нь time.Time буцаах ёстой: %T", v)
	}
	if stored.Location() != time.UTC {
		t.Fatalf("UTC-д хадгалагдаагүй: %v", stored.Location())
	}
	if stored.Hour() != 1 {
		t.Fatalf("UTC хөрвүүлэлт буруу: %v", stored)
	}
}
