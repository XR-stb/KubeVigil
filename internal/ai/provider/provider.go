// Package provider defines a unified interface for LLM backends.
// Users can freely switch between Ollama, OpenAI, DeepSeek, QianWen, Gemini,
// or any OpenAI-compatible API endpoint.
package provider

import (
	"context"
	"fmt"

	"github.com/XR-stb/kubevigil/internal/config"
)

// Message represents a chat message sent to the LLM.
type Message struct {
	Role    string `json:"role"`    // "system", "user", "assistant"
	Content string `json:"content"`
}

// Response represents the LLM's response.
type Response struct {
	Content      string `json:"content"`
	Model        string `json:"model"`
	PromptTokens int    `json:"prompt_tokens"`
	TotalTokens  int    `json:"total_tokens"`
}

// Provider is the interface that all LLM backends must implement.
type Provider interface {
	// Name returns the provider's identifier (e.g., "ollama", "openai").
	Name() string

	// Chat sends messages to the LLM and returns the response.
	Chat(ctx context.Context, messages []Message) (*Response, error)

	// IsAvailable checks if the provider is reachable and properly configured.
	IsAvailable(ctx context.Context) (bool, error)
}

// Registry holds all registered providers and manages the active one.
type Registry struct {
	providers map[string]Provider
	active    string
}

// NewRegistry creates a provider registry based on the config.
func NewRegistry(cfg *config.AIConfig) (*Registry, error) {
	r := &Registry{
		providers: make(map[string]Provider),
		active:    cfg.Provider,
	}

	// Register all configured providers
	r.providers["ollama"] = NewOllamaProvider(&cfg.Ollama)
	r.providers["openai"] = NewOpenAICompatibleProvider("openai", cfg.OpenAI.BaseURL, cfg.OpenAI.APIKey, cfg.OpenAI.Model)
	r.providers["deepseek"] = NewOpenAICompatibleProvider("deepseek", cfg.DeepSeek.BaseURL, cfg.DeepSeek.APIKey, cfg.DeepSeek.Model)
	r.providers["qianwen"] = NewOpenAICompatibleProvider("qianwen", cfg.QianWen.BaseURL, cfg.QianWen.APIKey, cfg.QianWen.Model)
	r.providers["gemini"] = NewGeminiProvider(&cfg.Gemini)
	if cfg.Custom.BaseURL != "" {
		r.providers["custom"] = NewOpenAICompatibleProvider("custom", cfg.Custom.BaseURL, cfg.Custom.APIKey, cfg.Custom.Model)
	}

	if _, ok := r.providers[cfg.Provider]; !ok {
		return nil, fmt.Errorf("unknown AI provider: %s", cfg.Provider)
	}

	return r, nil
}

// Active returns the currently active provider.
func (r *Registry) Active() Provider {
	return r.providers[r.active]
}

// SetActive switches the active provider at runtime.
func (r *Registry) SetActive(name string) error {
	if _, ok := r.providers[name]; !ok {
		return fmt.Errorf("unknown provider: %s (available: %v)", name, r.ListProviders())
	}
	r.active = name
	return nil
}

// Get returns a specific provider by name.
func (r *Registry) Get(name string) (Provider, bool) {
	p, ok := r.providers[name]
	return p, ok
}

// ListProviders returns all registered provider names.
func (r *Registry) ListProviders() []string {
	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}
