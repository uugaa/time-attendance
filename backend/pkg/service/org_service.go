package service

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// OrgService — /org/* : алба, объект, бригад, албан тушаал (§6).
type OrgService struct{}

// ── Мод ──────────────────────────────────────────────────────────────────

// Tree — байгууллага → алба / объект → бригадын мод.
// Хэрэглэгчийн хамрах хүрээгээр шүүгдэнэ.
func (s *OrgService) Tree(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var result *util.ResponseWrapper

		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		org, err := currentOrganization()
		if err != nil {
			return dbError(err, "байгууллага")
		}

		var departments []*model.Department
		if err := model.DB().Where("status = ?", model.StatusEnabled).
			Order("name asc").Find(&departments).Error; err != nil {
			return dbError(err, "алба")
		}

		tree := model.OrgTreeResp{
			Organization: org,
			Departments:  buildDepartmentTree(departments),
			Sites:        []*model.SiteNode{},
		}

		siteQuery := model.DB().Order("code asc")
		if scope := act.siteScope(); scope != nil {
			if len(scope) == 0 {
				return result.SuccessWithParams(tree) // хамрах хүрээгүй — хоосон мод
			}
			siteQuery = siteQuery.Where("id IN (?)", scope)
		}

		var sites []*model.Site
		if err := siteQuery.Find(&sites).Error; err != nil {
			return dbError(err, "объект")
		}

		siteIDs := make([]uuid.UUID, len(sites))
		for i, st := range sites {
			siteIDs[i] = st.ID
		}

		brigadesBySite := map[uuid.UUID][]*model.Brigade{}
		if len(siteIDs) > 0 {
			var brigades []*model.Brigade
			if err := model.DB().Where("site_id IN (?)", siteIDs).
				Order("name asc").Find(&brigades).Error; err != nil {
				return dbError(err, "бригад")
			}
			for _, b := range brigades {
				brigadesBySite[b.SiteID] = append(brigadesBySite[b.SiteID], b)
			}
		}

		counts, err := brigadeMemberCounts(siteIDs)
		if err != nil {
			return dbError(err, "бригадын бүрэлдэхүүн")
		}

		for _, st := range sites {
			node := &model.SiteNode{Site: st, Brigades: []*model.BrigadeNode{}}
			for _, b := range brigadesBySite[st.ID] {
				node.Brigades = append(node.Brigades, &model.BrigadeNode{
					Brigade:     b,
					MemberCount: counts[b.ID],
				})
			}
			tree.Sites = append(tree.Sites, node)
		}
		return result.SuccessWithParams(tree)
	})
}

// ── Алба ─────────────────────────────────────────────────────────────────

func (s *OrgService) DepartmentList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.DepartmentListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		fields, values := req.GetQueries()
		items, err := model.List[model.Department](fields, values, "name asc")
		if err != nil {
			return dbError(err, "алба")
		}
		return result.SuccessWithParams(items)
	})
}

func (s *OrgService) DepartmentSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.DepartmentSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		org, err := currentOrganization()
		if err != nil {
			return dbError(err, "байгууллага")
		}
		// Мод дотор өөрийгөө эцэг болгохоос сэргийлнэ
		if req.ID != nil && req.ParentID != nil && *req.ID == *req.ParentID {
			return result.InvalidField("parent_id", "self_parent", "алба өөрийнхөө харьяа байж болохгүй")
		}

		item := &model.Department{}
		if req.ID != nil {
			found, err := model.FindByID[model.Department](*req.ID)
			if err != nil {
				return dbError(err, "алба")
			}
			item = found
		}
		item.OrganizationID = org.ID
		item.ParentID = req.ParentID
		item.Name = req.Name
		item.Code = req.Code
		item.HeadEmployeeID = req.HeadEmployeeID
		item.Status = orStatus(req.Status, item.Status)

		if err := model.Save(item); err != nil {
			return dbError(err, "алба хадгалах")
		}
		audit(c, act, model.AuditDepartmentSaved, "department", &item.ID, model.JSONB{"name": item.Name})
		return result.SuccessWithParams(item)
	})
}

// ── Объект ───────────────────────────────────────────────────────────────

func (s *OrgService) SiteList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.SiteListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		b := filter.New()
		b.LikeAny([]string{"name", "code", "contract_no"}, req.Search)
		b.Eq("site_type", string(req.SiteType))
		b.Eq("status", string(req.Status))
		act.applySiteScope(b, "id")
		fields, values := b.Build()

		page := model.Paginate[model.Site](req.Page)
		if page.Sort == "" {
			page.Sort = "code asc"
		}
		res, err := model.PageList(page, fields, values)
		if err != nil {
			return dbError(err, "объект")
		}
		return result.SuccessWithParams(res)
	})
}

func (s *OrgService) SiteGet(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.IDReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireSite(req.ID); resp != nil {
			return resp
		}
		site, err := model.FindByID[model.Site](req.ID)
		if err != nil {
			return dbError(err, "объект")
		}
		return result.SuccessWithParams(site)
	})
}

func (s *OrgService) SiteSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.SiteSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}

		org, err := currentOrganization()
		if err != nil {
			return dbError(err, "байгууллага")
		}
		startDate, endDate, resp := parseOptionalRange(req.StartDate, req.EndDate)
		if resp != nil {
			return resp
		}

		item := &model.Site{}
		if req.ID != nil {
			found, err := model.FindByID[model.Site](*req.ID)
			if err != nil {
				return dbError(err, "объект")
			}
			if resp := act.requireSite(found.ID); resp != nil {
				return resp
			}
			item = found
		}

		taken, err := codeTaken[model.Site](req.Code, req.ID)
		if err != nil {
			return dbError(err, "объектын код")
		}
		if taken {
			return result.InvalidField("code", "duplicate", "энэ код бүртгэгдсэн байна")
		}

		item.OrganizationID = org.ID
		item.Code = req.Code
		item.Name = req.Name
		item.ContractNo = req.ContractNo
		item.SiteType = req.SiteType
		item.Lat = req.Lat
		item.Lng = req.Lng
		item.StartDate = startDate
		item.EndDate = endDate
		item.ManagerEmployeeID = req.ManagerEmployeeID
		if req.Status != "" {
			item.Status = req.Status
		} else if item.Status == "" {
			item.Status = model.SiteStatusPlanning
		}
		if item.GeofenceType == "" {
			// Зам барилгын объект нь ШУГАМАН — тойрог тохирохгүй (§12)
			if item.SiteType == model.SiteTypeRoad {
				item.GeofenceType = model.GeofenceCorridor
			} else {
				item.GeofenceType = model.GeofenceCircle
			}
		}

		if err := model.Save(item); err != nil {
			return dbError(err, "объект хадгалах")
		}
		audit(c, act, model.AuditSiteSaved, "site", &item.ID, model.JSONB{"code": item.Code, "name": item.Name})
		return result.SuccessWithParams(item)
	})
}

// SiteGeofence — объектын geofence тохируулах (§12).
func (s *OrgService) SiteGeofence(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.SiteGeofenceReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		site, err := model.FindByID[model.Site](req.SiteID)
		if err != nil {
			return dbError(err, "объект")
		}
		if resp := act.requireSite(site.ID); resp != nil {
			return resp
		}

		// Төрөл бүрийн заавал шаардах талбарууд
		switch req.GeofenceType {
		case model.GeofenceCircle:
			if req.Lat == nil || req.Lng == nil {
				return result.InvalidField("lat", "required", "тойрог geofence-д төв цэг шаардлагатай")
			}
			if req.GeofenceRadiusM <= 0 {
				return result.InvalidField("geofence_radius_m", "required", "радиус 0-ээс их байна")
			}
		case model.GeofencePolygon:
			if len(req.GeofencePolygon) < 3 {
				return result.InvalidField("geofence_polygon", "min", "полигон доод тал нь 3 цэгтэй байна")
			}
		case model.GeofenceCorridor:
			if len(req.GeofencePolygon) < 2 {
				return result.InvalidField("geofence_polygon", "min", "коридорын тэнхлэг доод тал нь 2 цэгтэй байна")
			}
			if req.CorridorWidthM <= 0 {
				return result.InvalidField("corridor_width_m", "required", "коридорын өргөн 0-ээс их байна")
			}
		}

		polygon := make(model.JSONArray, 0, len(req.GeofencePolygon))
		for _, point := range req.GeofencePolygon {
			polygon = append(polygon, []any{point[0], point[1]})
		}

		values := map[string]any{
			"geofence_type":     req.GeofenceType,
			"geofence_radius_m": req.GeofenceRadiusM,
			"geofence_polygon":  polygon,
			"corridor_width_m":  req.CorridorWidthM,
		}
		if req.Lat != nil {
			values["lat"] = *req.Lat
		}
		if req.Lng != nil {
			values["lng"] = *req.Lng
		}
		if err := model.UpdateFields[model.Site](site.ID, values); err != nil {
			return dbError(err, "geofence хадгалах")
		}

		audit(c, act, model.AuditSiteGeofence, "site", &site.ID, model.JSONB{"type": string(req.GeofenceType)})
		updated, err := model.FindByID[model.Site](site.ID)
		if err != nil {
			return dbError(err, "объект")
		}
		return result.SuccessWithParams(updated)
	})
}

// ── Бригад ───────────────────────────────────────────────────────────────

func (s *OrgService) BrigadeList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.BrigadeListReq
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

		b := filter.New()
		if req.SiteID != nil {
			b.Eq("site_id", *req.SiteID)
		}
		b.LikeAny([]string{"name", "code"}, req.Search)
		b.Eq("brigade_type", string(req.BrigadeType))
		b.Eq("status", string(req.Status))
		act.applySiteScope(b, "site_id")
		fields, values := b.Build()

		items, err := model.List[model.Brigade](fields, values, "name asc")
		if err != nil {
			return dbError(err, "бригад")
		}
		return result.SuccessWithParams(items)
	})
}

func (s *OrgService) BrigadeSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.BrigadeSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if resp := act.requireSite(req.SiteID); resp != nil {
			return resp
		}
		if _, err := model.FindByID[model.Site](req.SiteID); err != nil {
			return result.InvalidField("site_id", "not_found", "объект олдсонгүй")
		}

		item := &model.Brigade{}
		if req.ID != nil {
			found, err := model.FindByID[model.Brigade](*req.ID)
			if err != nil {
				return dbError(err, "бригад")
			}
			if resp := act.requireSite(found.SiteID); resp != nil {
				return resp
			}
			item = found
		}
		item.SiteID = req.SiteID
		item.Name = req.Name
		item.Code = req.Code
		item.ForemanEmployeeID = req.ForemanEmployeeID
		item.BrigadeType = req.BrigadeType
		item.Status = orStatus(req.Status, item.Status)

		if err := model.Save(item); err != nil {
			return dbError(err, "бригад хадгалах")
		}
		audit(c, act, model.AuditBrigadeSaved, "brigade", &item.ID, model.JSONB{"name": item.Name})
		return result.SuccessWithParams(item)
	})
}

// BrigadeMembers — тухайн ОГНООНД бригадад харьяалагдаж байсан ажилтнууд.
func (s *OrgService) BrigadeMembers(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.BrigadeMembersReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		act, resp := currentActor(c)
		if resp != nil {
			return resp
		}
		if !act.canAccessBrigade(req.BrigadeID) {
			return result.ErrorWithCode(util.ErrSiteScope)
		}

		onDate := req.OnDate
		if onDate == "" {
			onDate = model.LocalDate()
		}
		rows, err := employeeRows(employeeRowQuery{brigadeID: &req.BrigadeID, onDate: onDate})
		if err != nil {
			return dbError(err, "бригадын бүрэлдэхүүн")
		}
		return result.SuccessWithParams(rows)
	})
}

// ── Албан тушаал ─────────────────────────────────────────────────────────

func (s *OrgService) PositionList(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.PositionListReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}
		fields, values := req.GetQueries()
		items, err := model.List[model.Position](fields, values, "sort_order asc", "name asc")
		if err != nil {
			return dbError(err, "албан тушаал")
		}
		return result.SuccessWithParams(items)
	})
}

func (s *OrgService) PositionSave(c fiber.Ctx) error {
	return safe(c, func() *util.ResponseWrapper {
		var (
			req    model.PositionSaveReq
			result *util.ResponseWrapper
		)
		if resp := api.Scan(c, &req); resp != nil {
			return resp
		}

		item := &model.Position{}
		if found, err := model.FindBy[model.Position]("code", req.Code); err == nil {
			item = found
		} else if !model.IsNotFound(err) {
			return dbError(err, "албан тушаал")
		}

		item.Code = req.Code
		item.Name = req.Name
		item.Category = req.Category
		item.IsOperator = req.IsOperator
		item.SortOrder = req.SortOrder
		item.IsActive = req.IsActive == nil || *req.IsActive

		if err := model.Save(item); err != nil {
			return dbError(err, "албан тушаал хадгалах")
		}
		return result.SuccessWithParams(item)
	})
}

// ── Туслах функцүүд ──────────────────────────────────────────────────────

// currentOrganization — идэвхтэй байгууллага.
// MVP-д нэг мөр; олон компанийн үед config-ийн код тохирохыг сонгоно.
func currentOrganization() (*model.Organization, error) {
	if code := core.config.Core.OrganizationCode; code != "" {
		if org, err := model.FindBy[model.Organization]("code", code); err == nil {
			return org, nil
		} else if !model.IsNotFound(err) {
			return nil, err
		}
	}
	var org model.Organization
	if err := model.DB().Order("created_at asc").First(&org).Error; err != nil {
		return nil, err
	}
	return &org, nil
}

// buildDepartmentTree — хавтгай жагсаалтыг мод болгоно.
func buildDepartmentTree(items []*model.Department) []*model.Department {
	byID := make(map[uuid.UUID]*model.Department, len(items))
	for _, d := range items {
		d.Children = []*model.Department{}
		byID[d.ID] = d
	}
	roots := make([]*model.Department, 0)
	for _, d := range items {
		if d.ParentID != nil {
			if parent, ok := byID[*d.ParentID]; ok {
				parent.Children = append(parent.Children, d)
				continue
			}
		}
		roots = append(roots, d)
	}
	return roots
}

// brigadeMemberCounts — бригад тус бүрийн одоогийн бүрэлдэхүүний тоо.
func brigadeMemberCounts(siteIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	counts := map[uuid.UUID]int{}
	if len(siteIDs) == 0 {
		return counts, nil
	}
	today := model.LocalDate()

	type row struct {
		BrigadeID uuid.UUID
		Total     int
	}
	var rows []row
	err := model.DB().
		Table(model.Pg().Table("employment")+" AS em").
		Select("em.brigade_id AS brigade_id, COUNT(DISTINCT em.employee_id) AS total").
		Where("em.deleted_at IS NULL AND em.brigade_id IS NOT NULL").
		Where("em.site_id IN (?)", siteIDs).
		Where("em.start_date <= ? AND (em.end_date IS NULL OR em.end_date >= ?)", today, today).
		Group("em.brigade_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		counts[r.BrigadeID] = r.Total
	}
	return counts, nil
}

// codeTaken — `code` талбар давхардсан эсэх (soft delete-ийг тооцно).
func codeTaken[T any](code string, excludeID *uuid.UUID) (bool, error) {
	var item T
	q := model.DB().Model(&item).Where("code = ?", code)
	if excludeID != nil {
		q = q.Where("id <> ?", *excludeID)
	}
	var count int64
	err := q.Limit(1).Count(&count).Error
	return count > 0, err
}

// parseOptionalRange — заавал биш огнооны интервалыг задална.
func parseOptionalRange(from, to string) (*model.JSONDate, *model.JSONDate, *util.ResponseWrapper) {
	var (
		fromDate, toDate *model.JSONDate
		result           *util.ResponseWrapper
	)
	if from != "" {
		d, err := model.NewDate(from)
		if err != nil {
			return nil, nil, result.InvalidField("start_date", "datetime", "YYYY-MM-DD")
		}
		fromDate = &d
	}
	if to != "" {
		d, err := model.NewDate(to)
		if err != nil {
			return nil, nil, result.InvalidField("end_date", "datetime", "YYYY-MM-DD")
		}
		toDate = &d
	}
	if fromDate != nil && toDate != nil && toDate.Time().Before(fromDate.Time()) {
		return nil, nil, result.ErrorWithCode(util.ErrDateRange)
	}
	return fromDate, toDate, nil
}

func orStatus(next, current model.Status) model.Status {
	if next != "" {
		return next
	}
	if current != "" {
		return current
	}
	return model.StatusEnabled
}
