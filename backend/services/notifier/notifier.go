package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"godns-backend/models"
)

type NotificationRequest struct {
	DomainName    string
	GroupName     string
	DaysRemaining int
	ExpirationStr string
	Registrar     string
	Message       string
}

// Config structs for various channels
type EmailConfig struct {
	SMTPHost string `json:"smtp_host"`
	SMTPPort int    `json:"smtp_port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	To       string `json:"to"`
}

type TelegramConfig struct {
	BotToken string `json:"bot_token"`
	ChatID   string `json:"chat_id"`
}

type WebhookConfig struct {
	URL    string            `json:"url"`
	Secret string            `json:"secret,omitempty"`
	Header map[string]string `json:"header,omitempty"`
}

// SendNotification routes alert payload to specified channel type
func SendNotification(channel *models.AlertChannel, req *NotificationRequest) error {
	if !channel.Enabled {
		return fmt.Errorf("channel %s is disabled", channel.Name)
	}

	switch strings.ToLower(channel.Type) {
	case "email":
		return sendEmail(channel.ConfigJSON, req)
	case "telegram":
		return sendTelegram(channel.ConfigJSON, req)
	case "dingtalk":
		return sendDingTalk(channel.ConfigJSON, req)
	case "feishu":
		return sendFeishu(channel.ConfigJSON, req)
	case "wechat":
		return sendWeChat(channel.ConfigJSON, req)
	case "webhook":
		return sendCustomWebhook(channel.ConfigJSON, req)
	default:
		return fmt.Errorf("unsupported channel type: %s", channel.Type)
	}
}

func sendEmail(configJSON string, req *NotificationRequest) error {
	var cfg EmailConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid email config: %v", err)
	}

	subject := fmt.Sprintf("【域名到期提醒】域名 %s 将在 %d 天后到期！", req.DomainName, req.DaysRemaining)
	if req.DaysRemaining < 0 {
		subject = fmt.Sprintf("【域名已到期告警】域名 %s 已经过期 %d 天！", req.DomainName, -req.DaysRemaining)
	}

	body := fmt.Sprintf(`
<h2>🌐 GoDNS 域名到期提醒服务</h2>
<hr/>
<p><b>域名:</b> %s</p>
<p><b>项目/分组:</b> %s</p>
<p><b>到期时间:</b> %s</p>
<p><b>剩余天数:</b> <span style="color:red;font-size:18px;font-weight:bold;">%d 天</span></p>
<p><b>注册商:</b> %s</p>
<br/>
<p style="color:#888;">请及时联系域名注册商进行续费，以免影响线上业务正常使用。</p>
`, req.DomainName, req.GroupName, req.ExpirationStr, req.DaysRemaining, req.Registrar)

	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=UTF-8;\n"
	msg := []byte(fmt.Sprintf("From: %s\nTo: %s\nSubject: %s\n%s\n\n%s", cfg.From, cfg.To, subject, mime, body))

	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)

	return smtp.SendMail(addr, auth, cfg.From, []string{cfg.To}, msg)
}

func sendTelegram(configJSON string, req *NotificationRequest) error {
	var cfg TelegramConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid telegram config: %v", err)
	}

	text := fmt.Sprintf("🚨 <b>GoDNS 域名到期提醒</b>\n\n"+
		"🌐 域名: <code>%s</code>\n"+
		"📂 项目: %s\n"+
		"⏳ 剩余天数: <b>%d 天</b>\n"+
		"📅 到期日期: %s\n"+
		"🏢 注册商: %s",
		req.DomainName, req.GroupName, req.DaysRemaining, req.ExpirationStr, req.Registrar)

	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", cfg.BotToken)
	payload := map[string]interface{}{
		"chat_id":    cfg.ChatID,
		"text":       text,
		"parse_mode": "HTML",
	}

	return postJSON(apiURL, payload)
}

func sendDingTalk(configJSON string, req *NotificationRequest) error {
	var cfg WebhookConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid dingtalk config: %v", err)
	}

	text := fmt.Sprintf("### 🚨 GoDNS 域名到期提醒\n"+
		"- **域名**: `%s`\n"+
		"- **项目**: %s\n"+
		"- **剩余天数**: **%d 天**\n"+
		"- **到期日期**: %s\n"+
		"- **注册商**: %s",
		req.DomainName, req.GroupName, req.DaysRemaining, req.ExpirationStr, req.Registrar)

	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": "GoDNS 域名到期提醒",
			"text":  text,
		},
	}

	return postJSON(cfg.URL, payload)
}

func sendFeishu(configJSON string, req *NotificationRequest) error {
	var cfg WebhookConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid feishu config: %v", err)
	}

	text := fmt.Sprintf("🌐 域名: %s\n📂 项目: %s\n⏳ 剩余天数: %d 天\n📅 到期日期: %s\n🏢 注册商: %s",
		req.DomainName, req.GroupName, req.DaysRemaining, req.ExpirationStr, req.Registrar)

	payload := map[string]interface{}{
		"msg_type": "post",
		"content": map[string]interface{}{
			"post": map[string]interface{}{
				"zh_cn": map[string]interface{}{
					"title": "🚨 GoDNS 域名到期提醒",
					"content": [][]map[string]string{
						{{"tag": "text", "text": text}},
					},
				},
			},
		},
	}

	return postJSON(cfg.URL, payload)
}

func sendWeChat(configJSON string, req *NotificationRequest) error {
	var cfg WebhookConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid wechat config: %v", err)
	}

	text := fmt.Sprintf("🚨 **GoDNS 域名到期提醒**\n"+
		"> 域名: <font color=\"warning\">%s</font>\n"+
		"> 项目: %s\n"+
		"> 剩余天数: <font color=\"warning\">%d 天</font>\n"+
		"> 到期日期: %s\n"+
		"> 注册商: %s",
		req.DomainName, req.GroupName, req.DaysRemaining, req.ExpirationStr, req.Registrar)

	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": text,
		},
	}

	return postJSON(cfg.URL, payload)
}

func sendCustomWebhook(configJSON string, req *NotificationRequest) error {
	var cfg WebhookConfig
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid custom webhook config: %v", err)
	}

	payload := map[string]interface{}{
		"event":          "domain_expiring",
		"domain":         req.DomainName,
		"group_name":     req.GroupName,
		"days_remaining": req.DaysRemaining,
		"expiration_date": req.ExpirationStr,
		"registrar":      req.Registrar,
		"message":        req.Message,
		"timestamp":      time.Now().Unix(),
	}

	return postJSON(cfg.URL, payload)
}

func postJSON(url string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// TestNotification sends sample alert payload to test channel configuration
func TestNotification(channel *models.AlertChannel) error {
	sampleReq := &NotificationRequest{
		DomainName:    "example-test-domain.com",
		GroupName:     "测试盘/业务组A",
		DaysRemaining: 15,
		ExpirationStr: time.Now().AddDate(0, 0, 15).Format("2006-01-02 15:04:05"),
		Registrar:     "GoDNS Test Registrar",
		Message:       "此消息为 GoDNS 通道配置连通性测试样例。",
	}
	return SendNotification(channel, sampleReq)
}

func FormatNoticeMessage(domainName string, days int, expirationDate *time.Time) string {
	expStr := "未知"
	if expirationDate != nil {
		expStr = expirationDate.Format("2006-01-02")
	}

	if days < 0 {
		return fmt.Sprintf("域名 %s 已经过期 %d 天（到期日: %s），请确认是否弃用或已被删除！", domainName, -days, expStr)
	} else if days == 0 {
		return fmt.Sprintf("⚠️ 域名 %s 今日到期（到期日: %s）！请立即续费！", domainName, expStr)
	} else {
		return fmt.Sprintf("域名 %s 将在 %d 天后到期（到期日: %s），请及时关注并办理续费。", domainName, days, expStr)
	}
}

func StringToInt(s string, fallback int) int {
	if val, err := strconv.Atoi(s); err == nil {
		return val
	}
	return fallback
}
