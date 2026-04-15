package provider

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/XR-stb/kubevigil/internal/config"
)

// EmailNotifier sends notifications via SMTP email.
type EmailNotifier struct {
	cfg *config.EmailNotifierConfig
}

func NewEmailNotifier(cfg *config.EmailNotifierConfig) *EmailNotifier {
	return &EmailNotifier{cfg: cfg}
}

func (e *EmailNotifier) Name() string { return "email" }
func (e *EmailNotifier) IsEnabled() bool {
	return e.cfg.Enabled && e.cfg.Host != "" && len(e.cfg.To) > 0
}

func (e *EmailNotifier) Send(ctx context.Context, n *Notification) error {
	icon := levelIcon(n.Level)
	subject := fmt.Sprintf("%s [KubeVigil] %s", icon, n.Title)

	body := fmt.Sprintf("Subject: %s\r\nFrom: %s\r\nTo: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n",
		subject, e.cfg.From, strings.Join(e.cfg.To, ","))

	htmlBody := fmt.Sprintf(`
<html>
<body style="font-family: -apple-system, BlinkMacSystemFont, sans-serif; padding: 20px;">
  <div style="max-width: 600px; margin: 0 auto; border: 1px solid #e0e0e0; border-radius: 8px; overflow: hidden;">
    <div style="background: %s; color: white; padding: 16px 20px;">
      <h2 style="margin: 0;">%s [KubeVigil] %s</h2>
    </div>
    <div style="padding: 20px;">
      <p>%s</p>
      %s
      %s
      <hr style="border: none; border-top: 1px solid #eee; margin: 20px 0;">
      <p style="color: #888; font-size: 12px;">Sent by KubeVigil · %s</p>
    </div>
  </div>
</body>
</html>`,
		emailBgColor(n.Level), icon, n.Title, n.Content,
		optionalField("Resource", n.Resource),
		optionalField("Suggestion", n.Suggestion),
		n.Timestamp,
	)

	body += htmlBody

	addr := fmt.Sprintf("%s:%d", e.cfg.Host, e.cfg.Port)
	auth := smtp.PlainAuth("", e.cfg.Username, e.cfg.Password, e.cfg.Host)

	return smtp.SendMail(addr, auth, e.cfg.From, e.cfg.To, []byte(body))
}

func emailBgColor(l Level) string {
	switch l {
	case LevelCritical:
		return "#dc3545"
	case LevelWarning:
		return "#fd7e14"
	default:
		return "#0d6efd"
	}
}

func optionalField(label, value string) string {
	if value == "" {
		return ""
	}
	return fmt.Sprintf(`<p><strong>%s:</strong> %s</p>`, label, value)
}
