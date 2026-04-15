// Package ai provides AI-enhanced analysis for diagnostic findings.
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/XR-stb/kubevigil/internal/ai/provider"
	"github.com/XR-stb/kubevigil/internal/analyzer"
)

// Engine provides AI-enhanced analysis capabilities.
type Engine struct {
	provider provider.Provider
	lang     string // "zh" or "en"
	cache    *analysisCache
}

// analysisCache caches AI analysis results to avoid redundant LLM calls.
type analysisCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	ttl     time.Duration
}

type cacheEntry struct {
	result    string
	timestamp time.Time
}

// NewEngine creates a new AI analysis engine.
func NewEngine(p provider.Provider, language string, cacheTTLMinutes int) *Engine {
	return &Engine{
		provider: p,
		lang:     language,
		cache: &analysisCache{
			entries: make(map[string]cacheEntry),
			ttl:     time.Duration(cacheTTLMinutes) * time.Minute,
		},
	}
}

// EnhanceFindings takes diagnostic findings and enhances them with AI analysis.
func (e *Engine) EnhanceFindings(ctx context.Context, findings []analyzer.Finding) ([]analyzer.Finding, error) {
	for i := range findings {
		analysis, err := e.analyzeFindings(ctx, findings[i])
		if err != nil {
			// If AI fails, keep the original finding without AI analysis
			findings[i].AIAnalysis = fmt.Sprintf("[AI analysis unavailable: %s]", err.Error())
			continue
		}
		findings[i].AIAnalysis = analysis
	}
	return findings, nil
}

// analyzeFindings sends a single finding to the LLM for deep analysis.
func (e *Engine) analyzeFindings(ctx context.Context, finding analyzer.Finding) (string, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("%s:%s:%s", finding.ID, finding.Resource.Namespace, finding.Resource.Name)
	if cached, ok := e.cache.get(cacheKey); ok {
		return cached, nil
	}

	// Build the prompt
	messages := e.buildPrompt(finding)

	// Call LLM
	resp, err := e.provider.Chat(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM call failed: %w", err)
	}

	// Cache the result
	e.cache.set(cacheKey, resp.Content)

	return resp.Content, nil
}

// buildPrompt constructs the LLM messages for analyzing a finding.
func (e *Engine) buildPrompt(finding analyzer.Finding) []provider.Message {
	systemPrompt := systemPromptEN
	if e.lang == "zh" {
		systemPrompt = systemPromptZH
	}

	// Serialize finding details for context
	detailsJSON, _ := json.MarshalIndent(finding.Details, "", "  ")

	userPrompt := fmt.Sprintf(`Analyze this Kubernetes issue:

**Issue**: %s
**Severity**: %s
**Resource**: %s/%s (namespace: %s)
**Description**: %s
**Details**:
%s

Provide:
1. Root cause analysis
2. Impact assessment
3. Step-by-step fix instructions
4. Prevention tips`,
		finding.Title,
		finding.Severity,
		finding.Resource.Kind, finding.Resource.Name, finding.Resource.Namespace,
		finding.Message,
		string(detailsJSON),
	)

	if e.lang == "zh" {
		userPrompt = fmt.Sprintf(`分析以下 Kubernetes 问题:

**问题**: %s
**严重程度**: %s
**资源**: %s/%s (命名空间: %s)
**描述**: %s
**详情**:
%s

请提供:
1. 根因分析
2. 影响评估
3. 修复步骤（给出具体的 kubectl 命令）
4. 预防建议`,
			finding.TitleZh,
			finding.Severity,
			finding.Resource.Kind, finding.Resource.Name, finding.Resource.Namespace,
			finding.MessageZh,
			string(detailsJSON),
		)
	}

	return []provider.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}
}

// AnalyzeClusterHealth generates an overall cluster health summary.
func (e *Engine) AnalyzeClusterHealth(ctx context.Context, findings []analyzer.Finding) (string, error) {
	if len(findings) == 0 {
		if e.lang == "zh" {
			return "✅ 集群健康状况良好，未发现任何问题。", nil
		}
		return "✅ Cluster is healthy, no issues found.", nil
	}

	// Summarize findings for LLM
	summary := summarizeFindings(findings)

	systemPrompt := systemPromptEN
	userPrompt := fmt.Sprintf("Summarize the overall health of this Kubernetes cluster based on %d findings:\n\n%s\n\nProvide a brief executive summary (3-5 sentences) and prioritized action items.", len(findings), summary)

	if e.lang == "zh" {
		systemPrompt = systemPromptZH
		userPrompt = fmt.Sprintf("根据以下 %d 个发现，总结这个 Kubernetes 集群的整体健康状况:\n\n%s\n\n请提供简要的总结（3-5句话）和按优先级排序的行动建议。", len(findings), summary)
	}

	messages := []provider.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	resp, err := e.provider.Chat(ctx, messages)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

func summarizeFindings(findings []analyzer.Finding) string {
	critical, warning, info := 0, 0, 0
	var items []string

	for _, f := range findings {
		switch f.Severity {
		case analyzer.SeverityCritical:
			critical++
		case analyzer.SeverityWarning:
			warning++
		case analyzer.SeverityInfo:
			info++
		}
		items = append(items, fmt.Sprintf("- [%s] %s: %s", f.Severity, f.Resource.Kind+"/"+f.Resource.Name, f.Title))
	}

	header := fmt.Sprintf("Total: %d findings (%d critical, %d warning, %d info)\n\n",
		len(findings), critical, warning, info)

	result := header
	for _, item := range items {
		result += item + "\n"
	}
	return result
}

// --- Cache methods ---

func (c *analysisCache) get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[key]
	if !ok {
		return "", false
	}
	if time.Since(entry.timestamp) > c.ttl {
		return "", false
	}
	return entry.result, true
}

func (c *analysisCache) set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = cacheEntry{
		result:    value,
		timestamp: time.Now(),
	}
}
