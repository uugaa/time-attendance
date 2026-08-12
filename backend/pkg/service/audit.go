package service

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/core/zaplogger"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// audit нь чухал үйлдлийг `audit_log`-д бичнэ (§43).
//
// Аудит бичих нь үндсэн үйлдлийг ЗОГСООХГҮЙ — алдаа гарвал логлоод үргэлжилнэ.
// (Аудит бичигдээгүйгээс болж ажилтны гэрээ хадгалагдахгүй байх нь дор.)
func audit(c fiber.Ctx, act *actor, action, resource string, resourceID *uuid.UUID, meta model.JSONB) {
	entry := &model.AuditLog{
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Success:    true,
		Meta:       meta,
		IPAddress:  c.IP(),
		UserAgent:  truncate(c.Get(fiber.HeaderUserAgent), 255),
		RequestID:  api.RequestID(c),
		CreatedAt:  model.JSONDateTime(util.NowUTC()),
	}
	if act != nil {
		entry.ActorUserID = &act.UserID
		entry.ActorRole = act.Role
	}
	if err := model.Create(entry); err != nil {
		zaplogger.L().Error("аудит бичигдсэнгүй",
			zap.String("action", action),
			zap.Error(err))
	}
}

// auditFailure нь амжилтгүй үйлдлийг бичнэ (нэвтрэлтийн алдаа, эрх хүрэлцээгүй).
func auditFailure(c fiber.Ctx, act *actor, action, resource, reason string) {
	entry := &model.AuditLog{
		Action:    action,
		Resource:  resource,
		Success:   false,
		Meta:      model.JSONB{"reason": reason},
		IPAddress: c.IP(),
		UserAgent: truncate(c.Get(fiber.HeaderUserAgent), 255),
		RequestID: api.RequestID(c),
		CreatedAt: model.JSONDateTime(util.NowUTC()),
	}
	if act != nil {
		entry.ActorUserID = &act.UserID
		entry.ActorRole = act.Role
	}
	if err := model.Create(entry); err != nil {
		zaplogger.L().Error("аудит бичигдсэнгүй", zap.String("action", action), zap.Error(err))
	}
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
