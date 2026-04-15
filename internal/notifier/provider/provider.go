// Package provider defines the notification provider interface and message types.
// Supported channels: Webhook, WeCom (企业微信), DingTalk (钉钉), Feishu (飞书),
// Slack, Telegram, Email.
package provider

import "context"

// Level represents the notification urgency level.
type Level string

const (
	LevelCritical Level = "critical" // 🔴 Red alert
	LevelWarning  Level = "warning"  // 🟡 Warning
	LevelInfo     Level = "info"     // 🔵 Informational
)

// Notification is the message to be sent through notification channels.
type Notification struct {
	// Title of the notification
	Title string `json:"title"`

	// Main content / body
	Content string `json:"content"`

	// Urgency level
	Level Level `json:"level"`

	// Source analyzer or module
	Source string `json:"source"`

	// Affected resource (optional)
	Resource string `json:"resource,omitempty"`

	// Suggested action (optional)
	Suggestion string `json:"suggestion,omitempty"`

	// Timestamp in ISO 8601 format
	Timestamp string `json:"timestamp"`

	// Extra fields
	Extra map[string]string `json:"extra,omitempty"`
}

// Notifier is the interface that all notification providers must implement.
type Notifier interface {
	// Name returns the notifier's identifier.
	Name() string

	// Send pushes a notification to the channel.
	Send(ctx context.Context, notification *Notification) error

	// IsEnabled returns whether this notifier is configured and active.
	IsEnabled() bool
}

// Manager manages all notification providers and dispatches messages.
type Manager struct {
	notifiers []Notifier
}

// NewManager creates a new notification manager.
func NewManager() *Manager {
	return &Manager{}
}

// Register adds a notifier to the manager.
func (m *Manager) Register(n Notifier) {
	m.notifiers = append(m.notifiers, n)
}

// SendAll dispatches a notification to all enabled notifiers.
// Returns errors from failed sends but does not stop on failure.
func (m *Manager) SendAll(ctx context.Context, notification *Notification) []error {
	var errs []error
	for _, n := range m.notifiers {
		if !n.IsEnabled() {
			continue
		}
		if err := n.Send(ctx, notification); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// EnabledNotifiers returns the names of all enabled notifiers.
func (m *Manager) EnabledNotifiers() []string {
	var names []string
	for _, n := range m.notifiers {
		if n.IsEnabled() {
			names = append(names, n.Name())
		}
	}
	return names
}
