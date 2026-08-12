package filter

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// ⚠ Хамгийн чухал тест: хамрах хүрээ хоосон үед ЮУ Ч харагдахгүй байх ёстой.
// `In` ашигласан бол хоосон жагсаалт нөхцөл нэмэхгүй → бүх ажилтны өгөгдөл
// нээгдэнэ. `InStrict` нь `1 = 0` тавьж хаана (§5).
func TestInStrictBlocksEmptyScope(t *testing.T) {
	b := New()
	b.InStrict("site_id", []uuid.UUID{})
	fields, values := b.Build()

	if len(fields) != 1 || fields[0] != "1 = 0" {
		t.Fatalf("хоосон хамрах хүрээ хаагдаагүй: %v", fields)
	}
	if len(values) != 0 {
		t.Fatalf("утга нэмэгдсэн: %v", values)
	}
}

func TestInStrictWithScope(t *testing.T) {
	id := uuid.New()
	b := New()
	b.InStrict("site_id", []uuid.UUID{id})
	fields, values := b.Build()

	if len(fields) != 1 || fields[0] != "site_id IN (?)" {
		t.Fatalf("нөхцөл буруу: %v", fields)
	}
	if len(values) != 1 {
		t.Fatalf("утга буруу: %v", values)
	}
}

func TestInSkipsEmpty(t *testing.T) {
	b := New()
	b.In("site_id", []uuid.UUID{})
	fields, _ := b.Build()
	if len(fields) != 0 {
		t.Fatalf("In нь хоосон жагсаалтад нөхцөл нэмэх ёсгүй: %v", fields)
	}
}

func TestEqSkipsEmptyValues(t *testing.T) {
	b := New()
	b.Eq("status", "")     // шүүлтгүй
	b.Eq("site_type", " ") // зөвхөн зай — мөн адил
	b.Eq("code", 0)
	b.Eq("name", "road")
	fields, values := b.Build()

	if len(fields) != 1 || fields[0] != "name = ?" {
		t.Fatalf("хоосон утга шүүлтүүр болсон: %v", fields)
	}
	if len(values) != 1 || values[0] != "road" {
		t.Fatalf("утга буруу: %v", values)
	}
}

// ILIKE-ийн тусгай тэмдэгтүүд хайлтыг гуйвуулах ёсгүй.
func TestLikeEscapesWildcards(t *testing.T) {
	b := New()
	b.Like("name", "100%_road")
	_, values := b.Build()

	got, ok := values[0].(string)
	if !ok {
		t.Fatalf("утга string биш: %T", values[0])
	}
	if !strings.Contains(got, `\%`) || !strings.Contains(got, `\_`) {
		t.Fatalf("тусгай тэмдэгт саармагжаагүй: %q", got)
	}
}

func TestLikeAny(t *testing.T) {
	b := New()
	b.LikeAny([]string{"last_name", "first_name"}, "Бат")
	fields, values := b.Build()

	if len(fields) != 1 || !strings.HasPrefix(fields[0], "(") || !strings.Contains(fields[0], " OR ") {
		t.Fatalf("OR бүлэг үүсээгүй: %v", fields)
	}
	if len(values) != 2 {
		t.Fatalf("утгын тоо буруу: %v", values)
	}
}

func TestBetween(t *testing.T) {
	cases := []struct {
		name       string
		from, to   string
		wantField  string
		wantValues int
	}{
		{"хоёулаа", "2026-08-01", "2026-08-31", "work_date BETWEEN ? AND ?", 2},
		{"зөвхөн эхлэл", "2026-08-01", "", "work_date >= ?", 1},
		{"зөвхөн төгсгөл", "", "2026-08-31", "work_date <= ?", 1},
		{"хоосон", "", "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := New()
			b.Between("work_date", tc.from, tc.to)
			fields, values := b.Build()

			if tc.wantField == "" {
				if len(fields) != 0 {
					t.Fatalf("нөхцөл нэмэгдсэн: %v", fields)
				}
				return
			}
			if len(fields) != 1 || fields[0] != tc.wantField {
				t.Fatalf("нөхцөл = %v, хүлээсэн %q", fields, tc.wantField)
			}
			if len(values) != tc.wantValues {
				t.Fatalf("утгын тоо = %d, хүлээсэн %d", len(values), tc.wantValues)
			}
		})
	}
}

func TestBoolPointer(t *testing.T) {
	b := New()
	b.Bool("is_active", nil)
	if fields, _ := b.Build(); len(fields) != 0 {
		t.Fatalf("nil bool шүүлтүүр болсон: %v", fields)
	}

	yes := true
	b2 := New()
	b2.Bool("is_active", &yes)
	fields, values := b2.Build()
	if len(fields) != 1 || values[0] != true {
		t.Fatalf("bool шүүлтүүр буруу: %v %v", fields, values)
	}
}
