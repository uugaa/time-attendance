package model

import (
	"reflect"
	"strings"
	"testing"
)

// GORM нь `default` таг бүхий багананд Go-гийн ТЭГ УТГЫГ INSERT-ээс хасдаг.
// Тиймээс `bool` талбарт `default:true` тавибал `false` гэж үүсгэсэн бичлэг
// чимээгүй `true` болно:
//
//	auth.login_failed → success = true   (аудит худал болно, §43)
//	user.is_active=false → идэвхтэй      (эрхийн цоорхой, §42)
//
// Энэ тест нь тэр алдааг схем рүү дахин орж ирэхээс хамгаална.
func TestNoBoolColumnHasTrueDefault(t *testing.T) {
	for _, entity := range migrationOrder() {
		typ := reflect.TypeOf(entity).Elem()
		checkStruct(t, typ, typ.Name())
	}
}

func checkStruct(t *testing.T, typ reflect.Type, path string) {
	t.Helper()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			checkStruct(t, field.Type, path+"."+field.Name)
			continue
		}
		if field.Type.Kind() != reflect.Bool {
			continue
		}
		tag := strings.ToLower(field.Tag.Get("gorm"))
		if strings.Contains(tag, "default:true") {
			t.Errorf("%s.%s — bool талбарт `default:true` тавьж болохгүй "+
				"(GORM нь false утгыг INSERT-ээс хасна). Утгыг Go талд тодорхой ононо уу",
				path, field.Name)
		}
	}
}

// Migration дараалал нь гадаад түлхүүрийн хамаарлыг дагана (data-model.md).
// Шинэ entity нэмэхэд энэ жагсаалтад бүртгэхээ мартвал хүснэгт үүсэхгүй.
func TestMigrationOrderCoversPhase1(t *testing.T) {
	want := []string{
		"Position",
		"Organization", "Department", "Site", "Brigade",
		"Employee", "Employment", "EmployeeAssignment", "User",
		"AuditLog",
	}

	got := make(map[string]int, len(want))
	for i, entity := range migrationOrder() {
		got[reflect.TypeOf(entity).Elem().Name()] = i
	}

	for _, name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("%s нь migrationOrder()-д бүртгэгдээгүй", name)
		}
	}

	// Хамаарлын дараалал: эцэг нь хүүхдээсээ ӨМНӨ байна
	pairs := [][2]string{
		{"Organization", "Department"},
		{"Organization", "Site"},
		{"Site", "Brigade"},
		{"Employee", "Employment"},
		{"Employee", "User"},
		{"Employee", "EmployeeAssignment"},
	}
	for _, p := range pairs {
		if got[p[0]] > got[p[1]] {
			t.Errorf("%s нь %s-ээс өмнө migrate хийгдэх ёстой", p[0], p[1])
		}
	}
}

// Entity-үүд `TableName()` тодорхойлбол config-ийн хүснэгтийн угтвар үйлчлэхээ
// болино (GORM-д TableName нь NamingStrategy-г бүрэн дардаг).
func TestEntitiesDoNotOverrideTableName(t *testing.T) {
	type tabler interface{ TableName() string }

	for _, entity := range migrationOrder() {
		if tn, ok := entity.(tabler); ok {
			t.Errorf("%T нь TableName() = %q тодорхойлсон — угтвар (t_) үйлчлэхгүй болно",
				entity, tn.TableName())
		}
	}
}
