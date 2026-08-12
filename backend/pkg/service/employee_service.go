package service

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// EmployeeService — /employees/* : ажилтан, хөдөлмөрийн гэрээ, түр томилолт (§7).
type EmployeeService struct{}

// ── Ажилтан ──────────────────────────────────────────────────────────────

// PageList — хуудаслалттай жагсаалт.
//
// Ажилтны объект/бригадын харьяалал нь `employment`-д байдаг тул JOIN хийнэ.
// Хамрах хүрээний шүүлтүүр ч мөн адил `employment.site_id` дээр (§5).
func (s *EmployeeService) PageList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.EmployeeListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if req.SiteID != nil {
			if resp := act.requireSite(*req.SiteID); resp != nil {
				return resp
			}
		}

		page := model.Paginate[model.EmployeeRow](req.Page)
		if page.Sort == "" {
			page.Sort = "e.employee_no asc"
		}

		q := employeeRowQuery{
			search:       req.Search,
			status:       req.Status,
			siteID:       req.SiteID,
			brigadeID:    req.BrigadeID,
			departmentID: req.DepartmentID,
			positionCode: req.PositionCode,
			onDate:       model.LocalDate(),
			actor:        act,
		}

		total, err := q.count()
		if err != nil {
			return dbError(err, "ажилтны тоо")
		}
		rows, err := q.page(page.GetOffset(), page.GetLimit(), page.GetSort("e.employee_no asc"))
		if err != nil {
			return dbError(err, "ажилтны жагсаалт")
		}
		return result.SuccessWithParams(page.Fill(rows, total))
	})
}

// Get — ажилтны дэлгэрэнгүй: гэрээний түүх, түр томилолтууд.
func (s *EmployeeService) Get(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.EmployeeGetReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireEmployee(req.ID); resp != nil {
			return resp
		}

		employee, err := model.FindByID[model.Employee](req.ID)
		if err != nil {
			return dbError(err, "ажилтан")
		}

		onDate := req.OnDate
		if onDate == "" {
			onDate = model.LocalDate()
		}
		at, err := util.ParseDate(onDate)
		if err != nil {
			return result.InvalidField("on_date", "datetime", "YYYY-MM-DD")
		}

		detail := model.EmployeeDetailResp{Employee: employee}

		if current, err := employmentOn(req.ID, at); err == nil {
			detail.Current = current
		} else if !model.IsNotFound(err) {
			return dbError(err, "хөдөлмөрийн гэрээ")
		}

		if err := model.DB().Preload("Position").
			Where("employee_id = ?", req.ID).
			Order("start_date desc").
			Find(&detail.History).Error; err != nil {
			return dbError(err, "гэрээний түүх")
		}
		if err := model.DB().
			Where("employee_id = ?", req.ID).
			Order("from_date desc").
			Find(&detail.Assignments).Error; err != nil {
			return dbError(err, "түр томилолт")
		}

		var userCount int64
		if err := model.DB().Model(&model.User{}).
			Where("employee_id = ?", req.ID).
			Limit(1).Count(&userCount).Error; err != nil {
			return dbError(err, "хэрэглэгч")
		}
		detail.HasUser = userCount > 0

		return result.SuccessWithParams(detail)
	})
}

// Save — ажилтан үүсгэх / засах.
func (s *EmployeeService) Save(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.EmployeeSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		item := &model.Employee{}
		action := model.AuditEmployeeCreated
		if req.ID != nil {
			found, err := model.FindByID[model.Employee](*req.ID)
			if err != nil {
				return dbError(err, "ажилтан")
			}
			if resp := act.requireEmployee(found.ID); resp != nil {
				return resp
			}
			item = found
			action = model.AuditEmployeeUpdated
		}

		// Ажилтны дугаар байгууллагын хэмжээнд давхардахгүй (§7)
		taken, err := fieldTaken[model.Employee]("employee_no", req.EmployeeNo, req.ID)
		if err != nil {
			return dbError(err, "ажилтны дугаар")
		}
		if taken {
			return result.InvalidField("employee_no", "duplicate", "энэ дугаартай ажилтан бүртгэгдсэн байна")
		}
		if req.RegisterNo != "" {
			taken, err := fieldTaken[model.Employee]("register_no", req.RegisterNo, req.ID)
			if err != nil {
				return dbError(err, "регистрийн дугаар")
			}
			if taken {
				return result.InvalidField("register_no", "duplicate", "энэ регистрээр ажилтан бүртгэгдсэн байна")
			}
		}

		birthDate, _, resp := parseOptionalRange(req.BirthDate, "")
		if resp != nil {
			return resp
		}

		item.EmployeeNo = req.EmployeeNo
		item.LastName = req.LastName
		item.FirstName = req.FirstName
		item.RegisterNo = req.RegisterNo
		item.BirthDate = birthDate
		item.Gender = req.Gender
		item.Phone = req.Phone
		item.Email = req.Email
		item.Address = req.Address
		item.EmergencyContact = req.EmergencyContact
		item.BloodType = req.BloodType
		if req.Status != "" {
			item.Status = req.Status
		} else if item.Status == "" {
			item.Status = model.EmployeeActive
		}

		if err := model.Save(item); err != nil {
			return dbError(err, "ажилтан хадгалах")
		}
		audit(c, act, action, "employee", &item.ID, model.JSONB{
			"employee_no": item.EmployeeNo,
			"name":        item.FullName(),
		})
		return result.SuccessWithParams(item)
	})
}

// Terminate — ажлаас гаргах.
//
// Ажилтныг УСТГАХГҮЙ: хүчинтэй гэрээг хаагаад төлөвийг `terminated` болгоно.
// Түүхэн ирц, табель бүрэн хэвээр үлдэнэ (§6 — хаагдсан объектын түүх устахгүй).
// Улирлын ажилтан дараа жил дахин орж ирэхэд ШИНЭ `employment` мөр нэмнэ (§4).
func (s *EmployeeService) Terminate(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.EmployeeTerminateReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireEmployee(req.EmployeeID); resp != nil {
			return resp
		}

		endDate, err := model.NewDate(req.EndDate)
		if err != nil {
			return result.InvalidField("end_date", "datetime", "YYYY-MM-DD")
		}

		employee, err := model.FindByID[model.Employee](req.EmployeeID)
		if err != nil {
			return dbError(err, "ажилтан")
		}

		err = model.Tx(c.Context(), func(tx *gorm.DB) error {
			if err := tx.Model(&model.Employment{}).
				Where("employee_id = ? AND end_date IS NULL", req.EmployeeID).
				Updates(map[string]any{
					"end_date":           endDate,
					"termination_reason": req.Reason,
					"updated_at":         util.NowUTC(),
				}).Error; err != nil {
				return err
			}
			return tx.Model(&model.Employee{}).
				Where("id = ?", req.EmployeeID).
				Updates(map[string]any{
					"status":     model.EmployeeTerminated,
					"updated_at": util.NowUTC(),
				}).Error
		})
		if err != nil {
			return dbError(err, "ажлаас гаргах")
		}

		audit(c, act, model.AuditEmployeeTerminate, "employee", &employee.ID, model.JSONB{
			"end_date": req.EndDate,
			"reason":   req.Reason,
		})
		return result.SuccessWithMessage("Ажилтан ажлаас гарсанаар бүртгэгдлээ", nil)
	})
}

// ── Хөдөлмөрийн гэрээ ────────────────────────────────────────────────────

func (s *EmployeeService) EmploymentList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.EmploymentListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireEmployee(req.EmployeeID); resp != nil {
			return resp
		}

		var items []*model.Employment
		if err := model.DB().Preload("Position").
			Where("employee_id = ?", req.EmployeeID).
			Order("start_date desc").
			Find(&items).Error; err != nil {
			return dbError(err, "гэрээний түүх")
		}
		return result.SuccessWithParams(items)
	})
}

// EmploymentSave — гэрээ үүсгэх / засах.
//
// ⚠ Гэрээ бол ТҮҮХЭН бичлэг. Албан тушаал, объект өөрчлөгдвөл хуучин мөрийг
// ЗАСАХГҮЙ — хуучныг хааж (end_date) шинэ мөр нэмнэ. Эс тэгвээс өнгөрсөн
// сарын табель шинэ нөхцөлөөр дахин бодогдоно (§7, §52).
func (s *EmployeeService) EmploymentSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.EmploymentSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireEmployee(req.EmployeeID); resp != nil {
			return resp
		}
		if req.SiteID != nil {
			if resp := act.requireSite(*req.SiteID); resp != nil {
				return resp
			}
		}

		startDate, endDate, resp := parseOptionalRange(req.StartDate, req.EndDate)
		if resp != nil || startDate == nil {
			if resp == nil {
				resp = result.InvalidField("start_date", "required", "YYYY-MM-DD")
			}
			return resp
		}

		if _, err := model.FindBy[model.Position]("code", req.PositionCode); err != nil {
			return result.InvalidField("position_code", "not_found", "албан тушаал олдсонгүй")
		}
		if req.BrigadeID != nil {
			brigade, err := model.FindByID[model.Brigade](*req.BrigadeID)
			if err != nil {
				return result.InvalidField("brigade_id", "not_found", "бригад олдсонгүй")
			}
			// Бригад нь заавал өөрийн объект дээрээ байна
			if req.SiteID != nil && brigade.SiteID != *req.SiteID {
				return result.InvalidField("brigade_id", "site_mismatch", "бригад өөр объектод харьяалагдаж байна")
			}
		}

		// Нэг ажилтанд нэг үед хоёр хүчинтэй гэрээ байж болохгүй
		overlap, err := employmentOverlaps(req.EmployeeID, *startDate, endDate, req.ID)
		if err != nil {
			return dbError(err, "гэрээний давхцал")
		}
		if overlap {
			return result.ErrorWithCode(util.ErrOverlapPeriod)
		}

		item := &model.Employment{}
		action := model.AuditEmploymentCreated
		if req.ID != nil {
			found, err := model.FindByID[model.Employment](*req.ID)
			if err != nil {
				return dbError(err, "гэрээ")
			}
			item = found
			action = model.AuditEmploymentUpdated
		}

		item.EmployeeID = req.EmployeeID
		item.ContractNo = req.ContractNo
		item.ContractType = req.ContractType
		item.PositionCode = req.PositionCode
		item.DepartmentID = req.DepartmentID
		item.SiteID = req.SiteID
		item.BrigadeID = req.BrigadeID
		item.StartDate = *startDate
		item.EndDate = endDate
		item.PayType = req.PayType
		item.BaseRate = req.BaseRate
		item.ShiftTemplateCode = req.ShiftTemplateCode
		item.PayRuleSetID = req.PayRuleSetID
		item.VahtaPattern = req.VahtaPattern

		if err := model.Save(item); err != nil {
			return dbError(err, "гэрээ хадгалах")
		}

		// §43 — гэрээний өөрчлөлтийг ЗААВАЛ бүртгэнэ (цалингийн үндэс)
		audit(c, act, action, "employment", &item.ID, model.JSONB{
			"employee_id": req.EmployeeID,
			"position":    req.PositionCode,
			"start_date":  req.StartDate,
			"end_date":    req.EndDate,
			"pay_type":    string(req.PayType),
			"base_rate":   req.BaseRate,
		})
		return result.SuccessWithParams(item)
	})
}

// ── Түр томилолт ─────────────────────────────────────────────────────────

// AssignmentSave — ажилтныг өөр объект руу түр томилох (§6).
func (s *EmployeeService) AssignmentSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.AssignmentSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireEmployee(req.EmployeeID); resp != nil {
			return resp
		}
		if resp := act.requireSite(req.SiteID); resp != nil {
			return resp
		}

		fromDate, toDate, resp := parseOptionalRange(req.FromDate, req.ToDate)
		if resp != nil || fromDate == nil {
			if resp == nil {
				resp = result.InvalidField("from_date", "required", "YYYY-MM-DD")
			}
			return resp
		}

		item := &model.EmployeeAssignment{}
		if req.ID != nil {
			found, err := model.FindByID[model.EmployeeAssignment](*req.ID)
			if err != nil {
				return dbError(err, "түр томилолт")
			}
			item = found
		}
		item.EmployeeID = req.EmployeeID
		item.SiteID = req.SiteID
		item.BrigadeID = req.BrigadeID
		item.FromDate = *fromDate
		item.ToDate = toDate
		item.Reason = req.Reason
		item.CreatedBy = &act.UserID

		if err := model.Save(item); err != nil {
			return dbError(err, "түр томилолт хадгалах")
		}
		audit(c, act, model.AuditAssignmentSaved, "employee_assignment", &item.ID, model.JSONB{
			"employee_id": req.EmployeeID,
			"site_id":     req.SiteID,
			"from_date":   req.FromDate,
		})
		return result.SuccessWithParams(item)
	})
}

// ── Жагсаалтын query ─────────────────────────────────────────────────────

// employeeRowQuery — ажилтны жагсаалтыг хүчинтэй гэрээтэй нь хамт татна.
//
// `employment`-той LEFT JOIN хийхдээ тухайн ОГНООНД хүчинтэй мөрийг сонгоно.
// Ингэснээр ажлаас гарсан хүн ч түүхэн огноогоор хайхад зөв харьяалалтай гарна.
type employeeRowQuery struct {
	search       string
	status       model.EmployeeStatus
	siteID       *uuid.UUID
	brigadeID    *uuid.UUID
	departmentID *uuid.UUID
	positionCode string
	onDate       string
	actor        *actor
}

func (q employeeRowQuery) build() *gorm.DB {
	onDate := q.onDate
	if onDate == "" {
		onDate = model.LocalDate()
	}
	pg := model.Pg()

	tx := model.DB().
		Table(pg.Table("employee")+" AS e").
		Joins("LEFT JOIN "+pg.Table("employment")+" AS em"+
			" ON em.employee_id = e.id AND em.deleted_at IS NULL"+
			" AND em.start_date <= ? AND (em.end_date IS NULL OR em.end_date >= ?)", onDate, onDate).
		Joins("LEFT JOIN " + pg.Table("position") + " AS p ON p.code = em.position_code").
		Joins("LEFT JOIN " + pg.Table("site") + " AS st ON st.id = em.site_id").
		Joins("LEFT JOIN " + pg.Table("brigade") + " AS br ON br.id = em.brigade_id").
		Where("e.deleted_at IS NULL")

	b := filter.New()
	b.LikeAny([]string{"e.last_name", "e.first_name", "e.employee_no", "e.register_no", "e.phone"}, q.search)
	b.Eq("e.status", string(q.status))
	b.Eq("em.position_code", q.positionCode)
	if q.siteID != nil {
		b.Eq("em.site_id", *q.siteID)
	}
	if q.brigadeID != nil {
		b.Eq("em.brigade_id", *q.brigadeID)
	}
	if q.departmentID != nil {
		b.Eq("em.department_id", *q.departmentID)
	}
	if q.actor != nil {
		// Хамрах хүрээ — DB query түвшинд (§5)
		q.actor.applySiteScope(b, "em.site_id")
		if q.actor.Role.SeesOnlySelf() && q.actor.EmployeeID != nil {
			b.Eq("e.id", *q.actor.EmployeeID)
		}
	}
	fields, values := b.Build()
	return filter.Apply(tx, fields, values)
}

func (q employeeRowQuery) count() (int64, error) {
	var total int64
	err := q.build().Distinct("e.id").Count(&total).Error
	return total, err
}

func (q employeeRowQuery) page(offset, limit int, order string) ([]*model.EmployeeRow, error) {
	var rows []*model.EmployeeRow
	err := q.build().
		Select(`e.id, e.employee_no, e.last_name, e.first_name, e.phone, e.status,
		        em.position_code, p.name AS position_name,
		        em.site_id, st.name AS site_name,
		        em.brigade_id, br.name AS brigade_name,
		        em.contract_type, em.start_date`).
		Order(order).Offset(offset).Limit(limit).
		Scan(&rows).Error
	return rows, err
}

// employeeRows — хуудаслалтгүй жагсаалт (бригадын бүрэлдэхүүн г.м).
func employeeRows(q employeeRowQuery) ([]*model.EmployeeRow, error) {
	return q.page(0, 500, "e.employee_no asc")
}

// employmentOverlaps — нэг ажилтанд хугацаа давхцсан гэрээ байгаа эсэх.
func employmentOverlaps(employeeID uuid.UUID, from model.JSONDate, to *model.JSONDate, excludeID *uuid.UUID) (bool, error) {
	q := model.DB().Model(&model.Employment{}).Where("employee_id = ?", employeeID)
	if excludeID != nil {
		q = q.Where("id <> ?", *excludeID)
	}
	// Давхцал: (a.start <= b.end OR b.end IS NULL) AND (b.start <= a.end OR a.end IS NULL)
	if to != nil && !to.IsZero() {
		q = q.Where("start_date <= ?", to)
	}
	q = q.Where("end_date IS NULL OR end_date >= ?", from)

	var count int64
	err := q.Limit(1).Count(&count).Error
	return count > 0, err
}

// fieldTaken — талбарын утга давхардсан эсэх (soft delete-ийг тооцно).
func fieldTaken[T any](field, value string, excludeID *uuid.UUID) (bool, error) {
	if value == "" {
		return false, nil
	}
	var item T
	q := model.DB().Model(&item).Where(field+" = ?", value)
	if excludeID != nil {
		q = q.Where("id <> ?", *excludeID)
	}
	var count int64
	err := q.Limit(1).Count(&count).Error
	return count > 0, err
}
