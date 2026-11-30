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
