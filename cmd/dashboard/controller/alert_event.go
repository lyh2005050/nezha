package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/nezhahq/nezha/model"
	"github.com/nezhahq/nezha/service/singleton"
)

// alertEventListLimit bounds the history returned to the management UI.
const alertEventListLimit = 500

// List alert events (trigger / recovery history and active incidents).
// @Summary List alert events
// @Security BearerAuth
// @Schemes
// @Description List alert events
// @Tags auth required
// @Param status query string false "active | resolved"
// @Param level query string false "incident | recovery"
// @Param rule_id query uint false "alert rule id"
// @Param server_id query uint false "server id"
// @Produce json
// @Success 200 {object} model.CommonResponse[[]model.AlertEvent]
// @Router /alert-event [get]
func listAlertEvent(c *gin.Context) ([]*model.AlertEvent, error) {
	q := singleton.DB.Model(&model.AlertEvent{})

	if v := c.Query("status"); v != "" {
		q = q.Where("status = ?", v)
	}
	if v := c.Query("level"); v != "" {
		q = q.Where("level = ?", v)
	}
	if v := c.Query("rule_id"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			q = q.Where("rule_id = ?", id)
		}
	}
	if v := c.Query("server_id"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			q = q.Where("server_id = ?", id)
		}
	}

	var events []*model.AlertEvent
	if err := q.Order("created_at DESC").Limit(alertEventListLimit).Find(&events).Error; err != nil {
		return nil, newGormError("%v", err)
	}
	return events, nil
}

// listActiveAlertEvents 返回当前仍处于活跃状态的触发告警（供访客公开面板展示）。
// 只取 active + incident，同一主机只保留最新一条；事件本身不含通知凭据。
// @Summary List active alert events
// @Security BearerAuth
// @Schemes
// @Description List active alert events
// @Tags auth required
// @Produce json
// @Success 200 {object} model.CommonResponse[[]model.AlertEvent]
// @Router /alert-event/active [get]
func listActiveAlertEvents(c *gin.Context) ([]*model.AlertEvent, error) {
	var events []*model.AlertEvent
	if err := singleton.DB.
		Where("status = ? AND level = ?", model.AlertStatusActive, model.AlertLevelIncident).
		Order("created_at DESC").
		Limit(alertEventListLimit).
		Find(&events).Error; err != nil {
		return nil, newGormError("%v", err)
	}

	// 同主机去重：列表按时间倒序，首次出现即最新一条。
	seen := make(map[uint64]bool)
	out := make([]*model.AlertEvent, 0, len(events))
	for _, e := range events {
		if seen[e.ServerID] {
			continue
		}
		seen[e.ServerID] = true
		out = append(out, e)
	}
	return out, nil
}
