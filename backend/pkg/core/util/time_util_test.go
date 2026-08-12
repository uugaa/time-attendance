package util

import (
	"testing"
	"time"
)

// Монгол цагийн бүс UTC+8. Шөнийн ээлжийн өдөр тодорхойлохад хамгийн эмзэг
// хэсэг нь өдрийн хил (23:59 / 00:01) — эндээс алдаа гардаг (§44).
func TestWorkDateOfDayBoundary(t *testing.T) {
	if err := SetLocation("Asia/Ulaanbaatar"); err != nil {
		t.Fatalf("SetLocation: %v", err)
	}

	cases := []struct {
		name string
		utc  string // UTC дэх мөч
		want string // локал ажлын өдөр
	}{
		// UB 2026-08-12 23:59 = UTC 2026-08-12 15:59
		{"өдрийн сүүл", "2026-08-12T15:59:00Z", "2026-08-12"},
		// UB 2026-08-13 00:01 = UTC 2026-08-12 16:01
		{"дараагийн өдрийн эхэн", "2026-08-12T16:01:00Z", "2026-08-13"},
		// Шөнийн ээлжийн эхлэл: UB 20:00 = UTC 12:00
		{"шөнийн ээлж эхлэх", "2026-08-12T12:00:00Z", "2026-08-12"},
		// Шөнийн ээлжийн төгсгөл: UB маргааш 08:00 = UTC 2026-08-13 00:00
		{"шөнийн ээлж дуусах", "2026-08-13T00:00:00Z", "2026-08-13"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			moment, err := time.Parse(time.RFC3339, tc.utc)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := WorkDateOf(moment); got != tc.want {
				t.Fatalf("WorkDateOf(%s) = %s, хүлээсэн %s", tc.utc, got, tc.want)
			}
		})
	}
}

func TestSetLocationFallsBackToUTC(t *testing.T) {
	if err := SetLocation("Mars/Olympus"); err == nil {
		t.Fatal("буруу цагийн бүс алдаа буцаах ёстой")
	}
	if Location() != time.UTC {
		t.Fatal("буруу цагийн бүсэд UTC руу шилжих ёстой")
	}
	// Дараагийн тестүүдэд нөлөөлөхгүйн тулд сэргээнэ
	_ = SetLocation("Asia/Ulaanbaatar")
}

func TestStartAndEndOfDay(t *testing.T) {
	_ = SetLocation("Asia/Ulaanbaatar")
	moment := MustParseDate("2026-08-12").Add(14 * time.Hour)

	start := StartOfDay(moment)
	if start.Hour() != 0 || start.Minute() != 0 {
		t.Fatalf("StartOfDay = %v", start)
	}
	end := EndOfDay(moment)
	if end.Hour() != 23 || end.Minute() != 59 {
		t.Fatalf("EndOfDay = %v", end)
	}
	if !end.After(start) {
		t.Fatal("EndOfDay нь StartOfDay-ээс хойш байх ёстой")
	}
}

func TestDaysBetween(t *testing.T) {
	_ = SetLocation("Asia/Ulaanbaatar")
	cases := []struct {
		from, to string
		want     int
	}{
		{"2026-08-01", "2026-08-01", 1},  // нэг өдөр
		{"2026-08-01", "2026-08-31", 31}, // бүтэн сар
		{"2026-08-01", "2026-08-14", 14}, // вахтын 14 хоног (§16)
		{"2026-08-31", "2026-08-01", 0},  // урвуу — 0
	}
	for _, tc := range cases {
		got := DaysBetween(MustParseDate(tc.from), MustParseDate(tc.to))
		if got != tc.want {
			t.Errorf("DaysBetween(%s, %s) = %d, хүлээсэн %d", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestEachDayCoversVahtaCycle(t *testing.T) {
	_ = SetLocation("Asia/Ulaanbaatar")
	var days []string
	EachDay(MustParseDate("2026-08-01"), MustParseDate("2026-08-14"), func(d time.Time) {
		days = append(days, d.Format(DateLayout))
	})
	if len(days) != 14 {
		t.Fatalf("14/14 вахтын мөчлөгт %d өдөр гарлаа", len(days))
	}
	if days[0] != "2026-08-01" || days[13] != "2026-08-14" {
		t.Fatalf("хил буруу: %s … %s", days[0], days[13])
	}
}

// Цаг тооцоололд float64 ашиглахгүй — минутыг int-ээр (§51.5).
func TestMinutesBetween(t *testing.T) {
	from := time.Date(2026, 8, 12, 8, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		to   time.Time
		want int
	}{
		{"8 цагийн өдөр", from.Add(8 * time.Hour), 480},
		{"10.5 цагийн ээлж", from.Add(10*time.Hour + 30*time.Minute), 630},
		{"урвуу — 0", from.Add(-time.Hour), 0},
		{"тэнцүү — 0", from, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MinutesBetween(from, tc.to); got != tc.want {
				t.Fatalf("= %d, хүлээсэн %d", got, tc.want)
			}
		})
	}
}

func TestParseDateRejectsGarbage(t *testing.T) {
	for _, s := range []string{"12/08/2026", "2026-13-01", "", "tomorrow"} {
		if _, err := ParseDate(s); err == nil {
			t.Errorf("буруу огноо зөвшөөрөгдсөн: %q", s)
		}
	}
}

func TestToSnakeCase(t *testing.T) {
	cases := map[string]string{
		"EmployeeID":  "employee_id",
		"SiteID":      "site_id",
		"WorkDate":    "work_date",
		"MeterStart":  "meter_start",
		"ID":          "id",
		"employee_no": "employee_no",
	}
	for input, want := range cases {
		if got := ToSnakeCase(input); got != want {
			t.Errorf("ToSnakeCase(%q) = %q, хүлээсэн %q", input, got, want)
		}
	}
}
