package util

import (
	"fmt"
	"sync/atomic"
	"time"
	"unicode"
)

// DateLayout — `work_date` төрлийн бүх огнооны формат (§44).
const DateLayout = "2006-01-02"

// location — ХАРУУЛАХ ба ажлын өдөр тодорхойлох бүс. Хадгалалт үргэлж UTC.
var location atomic.Pointer[time.Location]

// SetLocation — bootstrap дээр нэг удаа дуудагдана (config-оос).
// Алдаатай бол UTC руу шилжинэ — систем зогсохгүй.
func SetLocation(tz string) error {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		location.Store(time.UTC)
		return fmt.Errorf("цагийн бүс ачаалж чадсангүй (%q), UTC ашиглана: %w", tz, err)
	}
	location.Store(loc)
	return nil
}

// Location — тохируулсан цагийн бүс (анхдагч UTC).
func Location() *time.Location {
	if loc := location.Load(); loc != nil {
		return loc
	}
	return time.UTC
}

// NowUTC — хадгалалтад ашиглах цаг.
func NowUTC() time.Time { return time.Now().UTC() }

// LocalNow — харуулахад ашиглах цаг.
func LocalNow() time.Time { return time.Now().In(Location()) }

// LocalDate — өнөөдрийн локал огноо "2006-01-02".
func LocalDate() string { return LocalNow().Format(DateLayout) }

// ToLocal — UTC цагийг локал бүс рүү.
func ToLocal(t time.Time) time.Time { return t.In(Location()) }

// WorkDateOf — тухайн мөч аль ЛОКАЛ өдөрт байгааг буцаана.
//
// ⚠ Шөнийн ээлжийн харьяаллыг энэ функц ШИЙДЭХГҮЙ — тэр нь дүрмийн
// хөдөлгүүрийн ажил (`pay_rule_set.shift_date_rule`, §44).
func WorkDateOf(t time.Time) string { return t.In(Location()).Format(DateLayout) }

// ParseDate — "2006-01-02" мөрийг локал бүсийн шөнө дундаас эхлэх time болгоно.
func ParseDate(s string) (time.Time, error) {
	t, err := time.ParseInLocation(DateLayout, s, Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %q", ErrInvalidDate.Message, s)
	}
	return t, nil
}

// MustParseDate — тестэд зориулсан хувилбар.
func MustParseDate(s string) time.Time {
	t, err := ParseDate(s)
	if err != nil {
		panic(err)
	}
	return t
}

// StartOfDay / EndOfDay — локал бүсийн өдрийн хил.
func StartOfDay(t time.Time) time.Time {
	l := t.In(Location())
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, Location())
}

func EndOfDay(t time.Time) time.Time {
	return StartOfDay(t).AddDate(0, 0, 1).Add(-time.Nanosecond)
}

// DateOnlyUTC — цагийг хаяж зөвхөн огноог UTC-д үлдээнэ.
// Огнооны харьцуулалт цагийн бүсээс болж гуйвахаас сэргийлнэ (§44).
func DateOnlyUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// DaysBetween — [from, to] хаалттай интервал дахь өдрийн тоо.
func DaysBetween(from, to time.Time) int {
	f, t := StartOfDay(from), StartOfDay(to)
	if t.Before(f) {
		return 0
	}
	return int(t.Sub(f).Hours()/24) + 1
}

// EachDay — интервалын өдөр бүрийг давтана.
func EachDay(from, to time.Time, fn func(date time.Time)) {
	for d := StartOfDay(from); !d.After(StartOfDay(to)); d = d.AddDate(0, 0, 1) {
		fn(d)
	}
}

// MinutesBetween — хоёр мөчийн хоорондох минут (сөрөг бол 0).
//
// ⚠ Цаг тооцоололд `float64` ХЭРЭГЛЭХГҮЙ — минутыг `int`-ээр (§51.5).
func MinutesBetween(from, to time.Time) int {
	if !to.After(from) {
		return 0
	}
	return int(to.Sub(from).Minutes())
}

// ToSnakeCase — "EmployeeID" → "employee_id". Шалгалтын алдааны талбарын нэрд.
func ToSnakeCase(s string) string {
	var out []rune
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			// Дараалсан том үсгийг (ID, URL) нэг бүлэг болгож үзнэ
			prevLower := i > 0 && !unicode.IsUpper(runes[i-1]) && runes[i-1] != '_'
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if i > 0 && (prevLower || nextLower) {
				out = append(out, '_')
			}
			out = append(out, unicode.ToLower(r))
			continue
		}
		out = append(out, r)
	}
	return string(out)
}
