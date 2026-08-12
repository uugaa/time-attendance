package service

import (
	"errors"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// Seed нь `-seed` флагаар ажиллана. БҮГД IDEMPOTENT —
// хэдэн ч удаа ажиллуулахад давхардал үүсгэхгүй.

// SeedReference — лавлах өгөгдөл: байгууллага, албан тушаалууд.
func SeedReference() error {
	if err := seedOrganization(); err != nil {
		return err
	}
	return seedPositions()
}

// SeedSuperUser — системийн админ хэрэглэгч үүсгэнэ.
// Байгаа бол ЗАСАХГҮЙ — production-д нууц үг санамсаргүй дарагдахаас сэргийлнэ.
func SeedSuperUser(username, password string) error {
	if username == "" || password == "" {
		return errors.New("seed: нэвтрэх нэр ба нууц үг шаардлагатай")
	}

	existing, err := model.FindBy[model.User]("username", username)
	if err != nil && !model.IsNotFound(err) {
		return err
	}
	if existing != nil {
		zap.L().Info("админ хэрэглэгч аль хэдийн байна", zap.String("username", username))
		return nil
	}

	cost := 12
	if cfg := model.Config(); cfg != nil {
		cost = cfg.Auth.BcryptCost
	}
	hash, err := auth.HashPassword(password, cost)
	if err != nil {
		return fmt.Errorf("seed: нууц үг шаардлага хангахгүй: %w", err)
	}

	user := &model.User{
		Username:     username,
		PasswordHash: hash,
		Role:         model.RoleSuper,
		IsActive:     true,
		// Анхны нууц үг нь env/командын мөрөөр дамжсан тул солиулна (§42)
		MustChangePassword: true,
	}
	if cfg := model.Config(); cfg != nil {
		user.Email = cfg.Seed.AdminEmail
	}
	if err := model.Create(user); err != nil {
		return err
	}
	zap.L().Info("админ хэрэглэгч үүслээ", zap.String("username", username))
	return nil
}

func seedOrganization() error {
	cfg := model.Config()
	code := "MAIN"
	timezone := "Asia/Ulaanbaatar"
	if cfg != nil {
		if cfg.Core.OrganizationCode != "" {
			code = cfg.Core.OrganizationCode
		}
		if cfg.Core.DefaultTimezone != "" {
			timezone = cfg.Core.DefaultTimezone
		}
	}

	existing, err := model.FindBy[model.Organization]("code", code)
	if err != nil && !model.IsNotFound(err) {
		return err
	}
	if existing != nil {
		return nil
	}

	org := &model.Organization{
		Name:     "Зам барилгын компани",
		Code:     code,
		Timezone: timezone,
		Status:   model.StatusEnabled,
	}
	if err := model.Create(org); err != nil {
		return err
	}
	zap.L().Info("байгууллага үүслээ", zap.String("code", code))
	return nil
}

// seedPositions — зам барилгын салбарын түгээмэл албан тушаалууд (§4).
// `is_operator` нь машины ээлжийн хуудас бөглөх эрхийг тодорхойлно (Үе 6).
func seedPositions() error {
	positions := []model.Position{
		{BaseSlug: model.BaseSlug{Code: "DIRECTOR"}, Name: "Захирал", Category: model.PositionAdmin, SortOrder: 10},
		{BaseSlug: model.BaseSlug{Code: "HR_MANAGER"}, Name: "ХН-ийн менежер", Category: model.PositionAdmin, SortOrder: 20},
		{BaseSlug: model.BaseSlug{Code: "ACCOUNTANT"}, Name: "Нягтлан бодогч", Category: model.PositionAdmin, SortOrder: 30},
		{BaseSlug: model.BaseSlug{Code: "SITE_MANAGER"}, Name: "Объектын дарга", Category: model.PositionEngineer, SortOrder: 40},
		{BaseSlug: model.BaseSlug{Code: "ENGINEER"}, Name: "Инженер", Category: model.PositionEngineer, SortOrder: 50},
		{BaseSlug: model.BaseSlug{Code: "SURVEYOR"}, Name: "Геодезич", Category: model.PositionEngineer, SortOrder: 60},
		{BaseSlug: model.BaseSlug{Code: "MECHANIC_ENG"}, Name: "Механик инженер", Category: model.PositionEngineer, SortOrder: 70},
		{BaseSlug: model.BaseSlug{Code: "FOREMAN"}, Name: "Бригадир", Category: model.PositionWorker, SortOrder: 80},

		{BaseSlug: model.BaseSlug{Code: "EXCAVATOR_OP"}, Name: "Экскаваторын оператор", Category: model.PositionOperator, IsOperator: true, SortOrder: 100},
		{BaseSlug: model.BaseSlug{Code: "BULLDOZER_OP"}, Name: "Бульдозерийн оператор", Category: model.PositionOperator, IsOperator: true, SortOrder: 110},
		{BaseSlug: model.BaseSlug{Code: "GRADER_OP"}, Name: "Автогрейдерийн оператор", Category: model.PositionOperator, IsOperator: true, SortOrder: 120},
		{BaseSlug: model.BaseSlug{Code: "ROLLER_OP"}, Name: "Катокны оператор", Category: model.PositionOperator, IsOperator: true, SortOrder: 130},
		{BaseSlug: model.BaseSlug{Code: "LOADER_OP"}, Name: "Ачигчийн оператор", Category: model.PositionOperator, IsOperator: true, SortOrder: 140},
		{BaseSlug: model.BaseSlug{Code: "PAVER_OP"}, Name: "Асфальт зөөгчийн оператор", Category: model.PositionOperator, IsOperator: true, SortOrder: 150},

		{BaseSlug: model.BaseSlug{Code: "TRUCK_DRIVER"}, Name: "Самосвалын жолооч", Category: model.PositionDriver, IsOperator: true, SortOrder: 200},
		{BaseSlug: model.BaseSlug{Code: "FUEL_DRIVER"}, Name: "Бензин зөөгчийн жолооч", Category: model.PositionDriver, IsOperator: true, SortOrder: 210},
		{BaseSlug: model.BaseSlug{Code: "DRIVER"}, Name: "Жолооч", Category: model.PositionDriver, SortOrder: 220},

		{BaseSlug: model.BaseSlug{Code: "WORKER"}, Name: "Ажилчин", Category: model.PositionWorker, SortOrder: 300},
		{BaseSlug: model.BaseSlug{Code: "ASPHALT_WORKER"}, Name: "Асфальтчин", Category: model.PositionWorker, SortOrder: 310},
		{BaseSlug: model.BaseSlug{Code: "CONCRETE_WORKER"}, Name: "Бетончин", Category: model.PositionWorker, SortOrder: 320},
		{BaseSlug: model.BaseSlug{Code: "WELDER"}, Name: "Гагнуурчин", Category: model.PositionWorker, SortOrder: 330},
		{BaseSlug: model.BaseSlug{Code: "MECHANIC"}, Name: "Механикч", Category: model.PositionWorker, SortOrder: 340},
		{BaseSlug: model.BaseSlug{Code: "STOREKEEPER"}, Name: "Нярав", Category: model.PositionWorker, SortOrder: 350},
		{BaseSlug: model.BaseSlug{Code: "COOK"}, Name: "Тогооч", Category: model.PositionWorker, SortOrder: 360},
		{BaseSlug: model.BaseSlug{Code: "GUARD"}, Name: "Харуул", Category: model.PositionWorker, SortOrder: 370},
	}

	created := 0
	for i := range positions {
		p := positions[i]
		p.IsActive = true

		var existing model.Position
		err := model.DB().Where("code = ?", p.Code).First(&existing).Error
		if err == nil {
			continue // байгааг ЗАСАХГҮЙ — админ нэрийг өөрчилсөн байж болно
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := model.Create(&p); err != nil {
			return err
		}
		created++
	}
	if created > 0 {
		zap.L().Info("албан тушаал үүслээ", zap.Int("count", created))
	}
	return nil
}
