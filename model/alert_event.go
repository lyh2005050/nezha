package model

import "time"

// 告警事件级别
const (
	AlertLevelIncident = "incident" // 触发告警
	AlertLevelRecovery = "recovery" // 恢复通知
)

// 告警事件状态
const (
	AlertStatusActive   = "active"   // 仍处于告警中
	AlertStatusResolved = "resolved" // 已恢复
)

// AlertEvent 记录一次告警触发 / 恢复事件，用于后台历史时间线与当前活跃告警展示。
// 一条 incident 事件在对应服务器恢复后被标记为 resolved；同时另落一条
// Level=recovery 的记录，便于在时间线上区分触发与恢复两个动作。
type AlertEvent struct {
	Common
	RuleID      uint64     `gorm:"index" json:"rule_id"`
	ServerID    uint64     `gorm:"index" json:"server_id"`
	ServerName  string     `json:"server_name"`
	Level       string     `gorm:"index" json:"level"`
	Status      string     `gorm:"index" json:"status"`
	Message     string     `gorm:"type:longtext" json:"message"`
	Detail      string     `gorm:"type:longtext" json:"detail,omitempty"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}
