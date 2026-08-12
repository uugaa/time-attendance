// Package filter нь `[]string` нөхцөл + `[]any` утгыг GORM query болгоно.
// Талбарын нэрийг ЭНЭ ПАКЕТ МЭДЭХГҮЙ — DTO өгнө (`GetQueries()`, §37).
package filter

import (
	"reflect"
	"strings"

	"gorm.io/gorm"
)

// Builder нь нөхцөлүүдийг цуглуулна.
//
//	b := filter.New()
//	b.Eq("status", req.Status)              // хоосон бол алгасана
//	b.Like("last_name", req.Search)
//	b.In("site_id", actor.SiteScope())
//	fields, values := b.Build()
type Builder struct {
	fields []string
	values []any
}

func New() *Builder { return &Builder{} }

// Raw нь бэлэн нөхцөл нэмнэ: Raw("start_date <= ?", date).
// Нөхцөлийн мөрийг ХЭРЭГЛЭГЧИЙН ОРОЛТООС бүтээж болохгүй.
func (b *Builder) Raw(condition string, values ...any) *Builder {
	if condition == "" {
		return b
	}
	b.fields = append(b.fields, condition)
	b.values = append(b.values, values...)
	return b
}

// Eq нь утга хоосон биш үед `field = ?` нэмнэ.
func (b *Builder) Eq(field string, value any) *Builder {
	if isEmpty(value) {
		return b
	}
	return b.Raw(field+" = ?", value)
}

// Like нь `field ILIKE %value%` (том/жижиг үсэг ялгахгүй).
func (b *Builder) Like(field, value string) *Builder {
	value = strings.TrimSpace(value)
	if value == "" {
		return b
	}
	return b.Raw(field+" ILIKE ?", "%"+escapeLike(value)+"%")
}

// LikeAny нь хэд хэдэн талбарын аль нэгэнд тохирвол.
func (b *Builder) LikeAny(fields []string, value string) *Builder {
	value = strings.TrimSpace(value)
	if value == "" || len(fields) == 0 {
		return b
	}
	parts := make([]string, len(fields))
	values := make([]any, len(fields))
	for i, f := range fields {
		parts[i] = f + " ILIKE ?"
		values[i] = "%" + escapeLike(value) + "%"
	}
	return b.Raw("("+strings.Join(parts, " OR ")+")", values...)
}

// In нь жагсаалт хоосон биш үед `field IN (?)`.
// Хоосон жагсаалт ирвэл нөхцөл нэмэхгүй — БҮГДИЙГ харуулна. Эрхийн хамрах
// хүрээнд ашиглахдаа `InStrict`-ийг сонго.
func (b *Builder) In(field string, values any) *Builder {
	if isEmptySlice(values) {
		return b
	}
	return b.Raw(field+" IN (?)", values)
}

// InStrict нь хоосон жагсаалт ирвэл `1 = 0` нэмнэ — ЮУ Ч харагдахгүй.
// Эрхийн хамрах хүрээнд (`site_id IN (...)`) заавал үүнийг ашиглана (§5):
// хоосон хамрах хүрээ = хандах эрхгүй, бүх өгөгдөл БИШ.
func (b *Builder) InStrict(field string, values any) *Builder {
	if isEmptySlice(values) {
		return b.Raw("1 = 0")
	}
	return b.Raw(field+" IN (?)", values)
}

// Between нь огнооны интервал (хоёулаа хоосон биш үед).
func (b *Builder) Between(field string, from, to any) *Builder {
	switch {
	case !isEmpty(from) && !isEmpty(to):
		return b.Raw(field+" BETWEEN ? AND ?", from, to)
	case !isEmpty(from):
		return b.Raw(field+" >= ?", from)
	case !isEmpty(to):
		return b.Raw(field+" <= ?", to)
	}
	return b
}

// Bool нь заагчтай bool (nil = шүүлтгүй).
func (b *Builder) Bool(field string, value *bool) *Builder {
	if value == nil {
		return b
	}
	return b.Raw(field+" = ?", *value)
}

// Build нь GORM-д дамжуулах нөхцөл ба утгыг буцаана.
func (b *Builder) Build() ([]string, []any) { return b.fields, b.values }

// Apply нь нөхцөлүүдийг GORM query дээр тавина.
func Apply(db *gorm.DB, fields []string, values []any) *gorm.DB {
	valueIdx := 0
	for _, field := range fields {
		n := strings.Count(field, "?")
		if n == 0 {
			db = db.Where(field)
			continue
		}
		if valueIdx+n > len(values) {
			// Утга дутуу — нөхцөлийг алгасана (query бүтэн унахаас сэргийлнэ)
			break
		}
		db = db.Where(field, values[valueIdx:valueIdx+n]...)
		valueIdx += n
	}
	return db
}

func isEmpty(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(t) == ""
	case *string:
		return t == nil || strings.TrimSpace(*t) == ""
	case int:
		return t == 0
	case int64:
		return t == 0
	}
	return false
}

func isEmptySlice(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() == 0
	case reflect.Ptr:
		return rv.IsNil()
	}
	return false
}

// escapeLike нь ILIKE-ийн тусгай тэмдэгтүүдийг саармагжуулна.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}
