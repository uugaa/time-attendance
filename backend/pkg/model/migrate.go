package model

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
)

//go:embed migrations/*.sql
var rawMigrations embed.FS

// migrationOrder нь гадаад түлхүүрийн хамаарлын дагуу эрэмбэлэгдсэн entity жагсаалт
// (docs/data-model.md § Migration-ий дараалал).
//
// Үе бүрт шинэ entity нэмэгдэхэд ЭНД бүртгэнэ — өөр газар биш.
func migrationOrder() []any {
	return []any{
		// 2. Лавлах хүснэгтүүд (хамааралгүй)
		&Position{},

		// 3. Байгууллагын бүтэц
		&Organization{},
		&Department{},
		&Site{},
		&Brigade{},

		// 4. Хүн ба хөдөлмөрийн харилцаа
		&Employee{},
		&Employment{},
		&EmployeeAssignment{},
		&User{},

		// Систем. Аудит нь Үе 1-ээс эхлэн бичигдэнэ (§43) — сүүлд нэмбэл
		// эхний сарын гэрээ, эрхийн өөрчлөлт мөшгих боломжгүй үлдэнэ.
		&AuditLog{},

		// Үе 2: attendance_event, attendance_day, pay_rule_set, holiday, shift_template…
		// Үе 5: timesheet_*, absence_*, roster, vahta_cycle…
		// Үе 6: machine, machine_shift_log, fuel_*, maintenance_*…
	}
}

// AutoMigrate нь схемийг үүсгэж/шинэчилнэ, дараа нь түүхий SQL блокийг ажиллуулна (§37).
// Дахин ажиллуулахад аюулгүй (idempotent).
func AutoMigrate(ctx context.Context, drop bool) error {
	for _, entity := range migrationOrder() {
		if err := Migrate(entity, drop); err != nil {
			return fmt.Errorf("migration амжилтгүй (%T): %w", entity, err)
		}
	}
	return RunRawMigrations(ctx)
}

// RunRawMigrations нь AutoMigrate хийж чадахгүй зүйлсийг гүйцэтгэнэ:
// partial unique index, шалгалтын constraint, generated column.
func RunRawMigrations(ctx context.Context) error {
	entries, err := fs.ReadDir(rawMigrations, "migrations")
	if err != nil {
		return err
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names) // 001_, 002_ … дарааллаар

	prefix := Pg().Prefix()
	for _, name := range names {
		content, err := rawMigrations.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		// SQL дотор {{prefix}} гэсэн орлуулга — угтвар config-оос ирнэ
		sql := replacePrefix(string(content), prefix)
		if err := Pg().Exec(ctx, sql); err != nil {
			return fmt.Errorf("түүхий SQL амжилтгүй (%s): %w", name, err)
		}
	}
	return nil
}

func replacePrefix(sql, prefix string) string {
	out := make([]byte, 0, len(sql))
	for i := 0; i < len(sql); {
		if i+10 <= len(sql) && sql[i:i+10] == "{{prefix}}" {
			out = append(out, prefix...)
			i += 10
			continue
		}
		out = append(out, sql[i])
		i++
	}
	return string(out)
}
