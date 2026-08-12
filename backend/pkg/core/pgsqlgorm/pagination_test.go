package pgsqlgorm

import "testing"

// Sort нь хэрэглэгчийн оролт бөгөөд шууд ORDER BY-д ордог.
// Энэ тест унавал SQL тарилгын нүх нээгдсэн гэсэн үг.
func TestSanitizeSortRejectsInjection(t *testing.T) {
	malicious := []string{
		"created_at desc; DROP TABLE t_employee",
		"1; DELETE FROM t_attendance_event",
		"name asc, (SELECT password_hash FROM t_user)",
		"name/**/desc",
		"CASE WHEN 1=1 THEN name END",
		"name desc--",
		"name'",
	}
	for _, sort := range malicious {
		if got := SanitizeSort(sort); got != "" {
			t.Errorf("SanitizeSort(%q) = %q — хаагдах ёстой", sort, got)
		}
	}
}

func TestSanitizeSortAccepts(t *testing.T) {
	cases := map[string]string{
		"":                       "",
		"employee_no":            "employee_no",
		"employee_no asc":        "employee_no asc",
		"  employee_no   DESC  ": "employee_no desc",
		"e.last_name asc":        "e.last_name asc",
		"code asc, name desc":    "code asc, name desc",
	}
	for input, want := range cases {
		if got := SanitizeSort(input); got != want {
			t.Errorf("SanitizeSort(%q) = %q, хүлээсэн %q", input, got, want)
		}
	}
}

func TestPaginationBounds(t *testing.T) {
	cases := []struct {
		name       string
		page       Pagination[[]string]
		wantPage   int
		wantLimit  int
		wantOffset int
	}{
		{"хоосон", Pagination[[]string]{}, 1, 20, 0},
		{"сөрөг", Pagination[[]string]{Page: -5, PageSize: -10}, 1, 20, 0},
		{"хэт том", Pagination[[]string]{Page: 3, PageSize: 100000}, 3, maxPageSize, 2 * maxPageSize},
		{"хэвийн", Pagination[[]string]{Page: 2, PageSize: 50}, 2, 50, 50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.page
			if got := p.GetPage(); got != tc.wantPage {
				t.Errorf("GetPage() = %d, хүлээсэн %d", got, tc.wantPage)
			}
			if got := p.GetLimit(); got != tc.wantLimit {
				t.Errorf("GetLimit() = %d, хүлээсэн %d", got, tc.wantLimit)
			}
			if got := p.GetOffset(); got != tc.wantOffset {
				t.Errorf("GetOffset() = %d, хүлээсэн %d", got, tc.wantOffset)
			}
		})
	}
}

func TestPaginationGetSortFallback(t *testing.T) {
	p := Pagination[[]string]{Sort: "DROP TABLE x"}
	if got := p.GetSort("code asc"); got != "code asc" {
		t.Fatalf("буруу эрэмбэ ирэхэд fallback ашиглах ёстой, гарсан: %q", got)
	}
	p.Sort = "name desc"
	if got := p.GetSort("code asc"); got != "name desc" {
		t.Fatalf("зөв эрэмбийг ашиглах ёстой, гарсан: %q", got)
	}
}

func TestPaginationFill(t *testing.T) {
	p := Pagination[[]string]{Page: 1, PageSize: 20}
	p.Fill([]string{"a", "b"}, 41)

	if p.TotalRows != 41 {
		t.Errorf("TotalRows = %d", p.TotalRows)
	}
	if p.TotalPages != 3 { // ceil(41/20)
		t.Errorf("TotalPages = %d, хүлээсэн 3", p.TotalPages)
	}
	if len(p.Items) != 2 {
		t.Errorf("Items = %v", p.Items)
	}

	// Хоосон үр дүнд ч 1 хуудас — UI "0 / 0" харуулахгүй
	empty := Pagination[[]string]{}
	empty.Fill(nil, 0)
	if empty.TotalPages != 1 {
		t.Errorf("хоосон үр дүнд TotalPages = %d, хүлээсэн 1", empty.TotalPages)
	}
}
