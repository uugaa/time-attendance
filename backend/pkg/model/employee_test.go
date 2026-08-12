package model

import (
	"testing"
	"time"

	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// Цаг тооцоолохдоо тухайн ӨДӨРТ хүчинтэй байсан гэрээг ашиглана.
// Одоогийн мөрийг ашиглавал өнгөрсөн сарын табель өөрчлөгдөнө (§7, §52).
func TestEmploymentActiveOn(t *testing.T) {
	mustDate := func(s string) JSONDate {
		d, err := NewDate(s)
		if err != nil {
			t.Fatalf("NewDate(%q): %v", s, err)
		}
		return d
	}
	ptr := func(d JSONDate) *JSONDate { return &d }

	closed := &Employment{
		StartDate: mustDate("2026-04-01"),
		EndDate:   ptr(mustDate("2026-10-31")), // улирлын ажилтан (§4)
	}
	open := &Employment{StartDate: mustDate("2026-04-01")}

	cases := []struct {
		name string
		empl *Employment
		date string
		want bool
	}{
		{"хаагдсан гэрээ — эхлэхийн өмнө", closed, "2026-03-31", false},
		{"хаагдсан гэрээ — эхлэх өдөр", closed, "2026-04-01", true},
		{"хаагдсан гэрээ — дунд", closed, "2026-08-12", true},
		{"хаагдсан гэрээ — дуусах өдөр", closed, "2026-10-31", true},
		{"хаагдсан гэрээ — дараа өдөр", closed, "2026-11-01", false},
		{"нээлттэй гэрээ — ирээдүй", open, "2027-01-15", true},
		{"нээлттэй гэрээ — өмнө", open, "2026-01-15", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			date := util.MustParseDate(tc.date)
			if got := tc.empl.ActiveOn(date); got != tc.want {
				t.Fatalf("ActiveOn(%s) = %v, хүлээсэн %v", tc.date, got, tc.want)
			}
		})
	}
}

// Цагийн бүсийн шилжилтээс болж гэрээний хил гуйвах ёсгүй (§44).
func TestEmploymentActiveOnTimezoneEdge(t *testing.T) {
	if err := util.SetLocation("Asia/Ulaanbaatar"); err != nil {
		t.Fatalf("SetLocation: %v", err)
	}
	d, _ := NewDate("2026-10-31")
	empl := &Employment{StartDate: mustDateHelper(t, "2026-04-01"), EndDate: &d}

	// Улаанбаатарын 23:59 (UTC 15:59) — сүүлийн өдөр хэвээр
	lateEvening := time.Date(2026, 10, 31, 23, 59, 0, 0, util.Location())
	if !empl.ActiveOn(lateEvening) {
		t.Fatal("сүүлийн өдрийн 23:59-д гэрээ хүчинтэй байх ёстой")
	}

	// Дараагийн өдрийн 00:01 — хүчингүй
	justAfter := time.Date(2026, 11, 1, 0, 1, 0, 0, util.Location())
	if empl.ActiveOn(justAfter) {
		t.Fatal("дараагийн өдрийн 00:01-д гэрээ хүчингүй байх ёстой")
	}
}

func TestEmployeeNames(t *testing.T) {
	e := &Employee{LastName: "Дорж", FirstName: "Батбаяр"}
	if got := e.FullName(); got != "Дорж Батбаяр" {
		t.Fatalf("FullName = %q", got)
	}
	if got := e.ShortName(); got != "Д. Батбаяр" {
		t.Fatalf("ShortName = %q", got)
	}

	// nil дээр panic үүсгэхгүй — жагсаалтад холбоос ачаалагдаагүй байж болно
	var nilEmp *Employee
	if nilEmp.FullName() != "" || nilEmp.ShortName() != "" {
		t.Fatal("nil ажилтны нэр хоосон байх ёстой")
	}
}

// Насанд хүрээгүй ажилтан шөнө ажилласан эсэхийг илрүүлэхэд ашиглагдана (§18).
func TestEmployeeIsMinor(t *testing.T) {
	birth, _ := NewDate("2009-06-15")
	e := &Employee{BirthDate: &birth}

	if !e.IsMinor(util.MustParseDate("2027-06-14")) {
		t.Fatal("18 нас хүрэхийн өмнөх өдөр насанд хүрээгүй байх ёстой")
	}
	if e.IsMinor(util.MustParseDate("2027-06-16")) {
		t.Fatal("18 нас хүрсний дараа насанд хүрсэн байх ёстой")
	}

	// Төрсөн огноогүй бол насанд хүрээгүй гэж ҮЗЭХГҮЙ (буруу анхааруулга үүсгэнэ)
	noBirth := &Employee{}
	if noBirth.IsMinor(util.LocalNow()) {
		t.Fatal("төрсөн огноогүй ажилтныг насанд хүрээгүй гэж үзэхгүй")
	}
}

func mustDateHelper(t *testing.T, s string) JSONDate {
	t.Helper()
	d, err := NewDate(s)
	if err != nil {
		t.Fatalf("NewDate(%q): %v", s, err)
	}
	return d
}
