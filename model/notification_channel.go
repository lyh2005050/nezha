package model

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"

	"github.com/goccy/go-json"
)

// channelRequest 是内置渠道适配器构造出的一次 HTTP 请求。
type channelRequest struct {
	method      string
	url         string
	contentType string
	headers     map[string]string
	body        string
}

// sendChannel 按专用渠道类型投递消息。ChannelSMTP 走邮件协议，其余走 HTTP。
func (ns *NotificationServerBundle) sendChannel(ctx context.Context, message string, verifyTLS bool) error {
	n := ns.Notification

	if n.ChannelType == ChannelSMTP {
		return ns.sendSMTP(message)
	}

	req, err := n.buildChannelRequest(message)
	if err != nil {
		return err
	}

	client, err := newNotificationHTTPClient(ctx, req.url, verifyTLS)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.method, req.url, strings.NewReader(req.body))
	if err != nil {
		return err
	}
	if req.contentType != "" {
		httpReq.Header.Set("Content-Type", req.contentType)
	}
	for k, v := range req.headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return notificationResponseError(resp)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// buildChannelRequest 把专用渠道配置翻译成通用 HTTP 请求。URL/Token/Target 语义随渠道不同。
func (n *Notification) buildChannelRequest(message string) (*channelRequest, error) {
	const title = "NEZHA"
	req := &channelRequest{method: http.MethodPost, headers: map[string]string{}}

	switch n.ChannelType {
	case ChannelTelegram:
		if n.ChannelToken == "" {
			return nil, fmt.Errorf("telegram bot token 未配置")
		}
		req.url = fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.ChannelToken)
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"chat_id": n.ChannelTarget, "text": message})
		req.body = string(body)

	case ChannelBark:
		if n.ChannelToken == "" {
			return nil, fmt.Errorf("bark device key 未配置")
		}
		req.url = "https://api.day.app/push"
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"device_key": n.ChannelToken, "title": title, "body": message})
		req.body = string(body)

	case ChannelNtfy:
		if n.ChannelTarget == "" {
			return nil, fmt.Errorf("ntfy topic 未配置")
		}
		req.url = "https://ntfy.sh/" + url.PathEscape(n.ChannelTarget)
		req.contentType = "text/plain"
		req.headers["Title"] = title
		if n.ChannelToken != "" {
			req.headers["Authorization"] = "Bearer " + n.ChannelToken
		}
		req.body = message

	case ChannelGotify:
		if n.URL == "" || n.ChannelToken == "" {
			return nil, fmt.Errorf("gotify 服务地址或 token 未配置")
		}
		u, err := url.Parse(n.URL)
		if err != nil {
			return nil, err
		}
		q := u.Query()
		q.Set("token", n.ChannelToken)
		u.RawQuery = q.Encode()
		req.url = u.String()
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"title": title, "message": message, "priority": 5})
		req.body = string(body)

	case ChannelServerChan:
		if n.ChannelToken == "" {
			return nil, fmt.Errorf("serverchan sendkey 未配置")
		}
		req.url = fmt.Sprintf("https://sctapi.ftqq.com/%s.send", n.ChannelToken)
		req.contentType = "application/x-www-form-urlencoded"
		form := url.Values{"title": {title}, "desp": {message}}
		req.body = form.Encode()

	case ChannelDingTalk:
		if n.URL == "" {
			return nil, fmt.Errorf("钉钉 webhook 地址未配置")
		}
		req.url = n.URL
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"msgtype": "text", "text": map[string]any{"content": message}})
		req.body = string(body)

	case ChannelFeishu:
		if n.URL == "" {
			return nil, fmt.Errorf("飞书 webhook 地址未配置")
		}
		req.url = n.URL
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"msg_type": "text", "content": map[string]any{"text": message}})
		req.body = string(body)

	case ChannelWeCom:
		if n.URL == "" {
			return nil, fmt.Errorf("企业微信 webhook 地址未配置")
		}
		req.url = n.URL
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"msgtype": "text", "text": map[string]any{"content": message}})
		req.body = string(body)

	case ChannelDiscord:
		if n.URL == "" {
			return nil, fmt.Errorf("discord webhook 地址未配置")
		}
		req.url = n.URL
		req.contentType = "application/json"
		body, _ := json.Marshal(map[string]any{"content": message})
		req.body = string(body)

	default:
		return nil, fmt.Errorf("不支持的通知渠道类型 %d", n.ChannelType)
	}

	return req, nil
}

type smtpConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	From     string `json:"from"`
}

// sendSMTP 通过 SMTP 发送告警邮件。ChannelToken 为邮箱授权码/密码，ChannelTarget 为收件人。
func (ns *NotificationServerBundle) sendSMTP(message string) error {
	n := ns.Notification
	var cfg smtpConfig
	if n.ChannelExtra != "" {
		_ = json.Unmarshal([]byte(n.ChannelExtra), &cfg)
	}
	if cfg.Host == "" || cfg.Port == 0 || cfg.Username == "" || n.ChannelTarget == "" {
		return fmt.Errorf("SMTP 配置不完整（host/port/username/收件人）")
	}
	from := cfg.From
	if from == "" {
		from = cfg.Username
	}
	auth := smtp.PlainAuth("", cfg.Username, n.ChannelToken, cfg.Host)
	to := strings.Split(n.ChannelTarget, ",")
	for i := range to {
		to[i] = strings.TrimSpace(to[i])
	}
	subject := "NEZHA 告警通知"
	header := "From: " + from + "\r\nTo: " + n.ChannelTarget + "\r\nSubject: " + subject + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"
	return smtp.SendMail(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), auth, from, to, []byte(header+message))
}
