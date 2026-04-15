package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/XR-stb/kubevigil/internal/config"
)

// TelegramNotifier sends notifications via Telegram Bot API.
type TelegramNotifier struct {
	cfg    *config.TelegramNotifierConfig
	client *http.Client
}

func NewTelegramNotifier(cfg *config.TelegramNotifierConfig) *TelegramNotifier {
	return &TelegramNotifier{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (t *TelegramNotifier) Name() string   { return "telegram" }
func (t *TelegramNotifier) IsEnabled() bool { return t.cfg.Enabled && t.cfg.Token != "" && t.cfg.ChatID != "" }

func (t *TelegramNotifier) Send(ctx context.Context, n *Notification) error {
	icon := levelIcon(n.Level)
	text := fmt.Sprintf("%s *\\[KubeVigil\\] %s*\n\n%s", icon, escapeMarkdown(n.Title), escapeMarkdown(n.Content))
	if n.Resource != "" {
		text += fmt.Sprintf("\n\n*Resource:* %s", escapeMarkdown(n.Resource))
	}
	if n.Suggestion != "" {
		text += fmt.Sprintf("\n\n*Suggestion:* %s", escapeMarkdown(n.Suggestion))
	}

	payload := map[string]interface{}{
		"chat_id":    t.cfg.ChatID,
		"text":       text,
		"parse_mode": "MarkdownV2",
	}

	body, _ := json.Marshal(payload)
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.cfg.Token)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("telegram request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram returned status %d", resp.StatusCode)
	}
	return nil
}

// escapeMarkdown escapes special characters for Telegram MarkdownV2.
func escapeMarkdown(s string) string {
	special := []byte{'_', '*', '[', ']', '(', ')', '~', '`', '>', '#', '+', '-', '=', '|', '{', '}', '.', '!'}
	result := make([]byte, 0, len(s)*2)
	for i := 0; i < len(s); i++ {
		for _, c := range special {
			if s[i] == c {
				result = append(result, '\\')
				break
			}
		}
		result = append(result, s[i])
	}
	return string(result)
}
