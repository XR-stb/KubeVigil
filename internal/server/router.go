// Package server provides the HTTP API and web dashboard server.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/XR-stb/kubevigil/internal/ai"
	"github.com/XR-stb/kubevigil/internal/ai/provider"
	"github.com/XR-stb/kubevigil/internal/analyzer"
	"github.com/XR-stb/kubevigil/internal/collector"
	"github.com/XR-stb/kubevigil/internal/config"
	"github.com/XR-stb/kubevigil/internal/cost"
	"github.com/XR-stb/kubevigil/internal/scorer"
)

// Server holds the API server state and dependencies.
type Server struct {
	cfg       *config.Config
	collector *collector.KubernetesCollector
	aiEngine  *ai.Engine
	scorer    *scorer.Scorer
	costAna   *cost.Analyzer

	// Cached state (updated periodically)
	mu            sync.RWMutex
	lastSnapshot  *collector.ClusterSnapshot
	lastFindings  []analyzer.Finding
	lastHealth    *scorer.HealthScore
	lastNsScores  []*scorer.HealthScore
	lastCost      *cost.CostReport
	lastScanTime  time.Time
}

// NewServer creates and initializes the API server.
func NewServer(cfg *config.Config) (*Server, error) {
	k8sCollector, err := collector.NewKubernetesCollector(
		cfg.Kubernetes.Kubeconfig,
		cfg.Kubernetes.Namespaces,
		cfg.Kubernetes.ExcludeNamespaces,
	)
	if err != nil {
		return nil, fmt.Errorf("init collector: %w", err)
	}

	s := &Server{
		cfg:       cfg,
		collector: k8sCollector,
		scorer:    scorer.NewScorer(),
		costAna:   cost.NewAnalyzer(nil),
	}

	// Try to init AI engine
	providerRegistry, err := provider.NewRegistry(&cfg.AI)
	if err == nil {
		activeProvider := providerRegistry.Active()
		s.aiEngine = ai.NewEngine(activeProvider, cfg.Language, cfg.AI.CacheTTL)
	}

	return s, nil
}

// Start begins serving HTTP requests and periodic scanning.
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/scan", s.handleScan)
	mux.HandleFunc("/api/findings", s.handleFindings)
	mux.HandleFunc("/api/scores", s.handleScores)
	mux.HandleFunc("/api/scores/namespaces", s.handleNamespaceScores)
	mux.HandleFunc("/api/cost", s.handleCost)
	mux.HandleFunc("/api/cluster", s.handleClusterInfo)
	mux.HandleFunc("/api/providers", s.handleProviders)
	mux.HandleFunc("/api/config", s.handleConfig)

	// Dashboard - serve embedded or static files
	mux.HandleFunc("/", s.handleDashboard)

	// CORS middleware
	handler := corsMiddleware(mux)

	// Start periodic scanning in background
	go s.periodicScan()

	// Do an initial scan
	go func() {
		_ = s.runScan()
	}()

	addr := fmt.Sprintf("%s:%d", s.cfg.Server.Host, s.cfg.Server.Port)
	fmt.Printf("🚀 KubeVigil server started at http://%s\n", addr)
	fmt.Printf("📊 Dashboard: http://localhost:%d\n", s.cfg.Server.Port)
	fmt.Printf("📡 API: http://localhost:%d/api/\n", s.cfg.Server.Port)

	return http.ListenAndServe(addr, handler)
}

// periodicScan runs cluster scanning at configured intervals.
func (s *Server) periodicScan() {
	interval := time.Duration(s.cfg.Scanner.IntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		if err := s.runScan(); err != nil {
			fmt.Printf("⚠️  Scan error: %v\n", err)
		}
	}
}

// runScan performs a full cluster scan and updates cached state.
func (s *Server) runScan() error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Collect
	snapshot, err := s.collector.Collect(ctx)
	if err != nil {
		return err
	}

	// Analyze
	registry := analyzer.NewDefaultRegistry(snapshot)
	findings, err := registry.RunAll(ctx)
	if err != nil {
		return err
	}

	// AI enhance (if available)
	if s.aiEngine != nil && s.cfg.Scanner.AIEnhanced && len(findings) > 0 {
		findings, _ = s.aiEngine.EnhanceFindings(ctx, findings)
	}

	// Score
	healthScore := s.scorer.ScoreCluster(snapshot, findings)
	nsScores := s.scorer.ScoreNamespaces(snapshot, findings)

	// Cost
	costReport := s.costAna.Analyze(snapshot)

	// Update cache
	s.mu.Lock()
	s.lastSnapshot = snapshot
	s.lastFindings = findings
	s.lastHealth = healthScore
	s.lastNsScores = nsScores
	s.lastCost = costReport
	s.lastScanTime = time.Now()
	s.mu.Unlock()

	return nil
}

// --- API Handlers ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{
		"status":  "ok",
		"version": "dev",
	})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		// Trigger manual scan
		go func() { _ = s.runScan() }()
		writeJSON(w, map[string]string{"status": "scan triggered"})
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	writeJSON(w, map[string]interface{}{
		"last_scan": s.lastScanTime,
		"findings":  len(s.lastFindings),
		"health":    s.lastHealth,
	})
}

func (s *Server) handleFindings(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	findings := s.lastFindings
	if findings == nil {
		findings = []analyzer.Finding{}
	}

	writeJSON(w, map[string]interface{}{
		"total":    len(findings),
		"findings": findings,
		"scanned_at": s.lastScanTime,
	})
}

func (s *Server) handleScores(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	writeJSON(w, s.lastHealth)
}

func (s *Server) handleNamespaceScores(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	writeJSON(w, s.lastNsScores)
}

func (s *Server) handleCost(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	writeJSON(w, s.lastCost)
}

func (s *Server) handleClusterInfo(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.lastSnapshot == nil {
		writeJSON(w, map[string]string{"status": "no data yet"})
		return
	}

	writeJSON(w, map[string]interface{}{
		"nodes":    len(s.lastSnapshot.Nodes),
		"pods":     len(s.lastSnapshot.Pods),
		"services": len(s.lastSnapshot.Services),
		"events":   len(s.lastSnapshot.Events),
		"scanned_at": s.lastScanTime,
	})
}

func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	type providerStatus struct {
		Name   string `json:"name"`
		Type   string `json:"type"`
		Active bool   `json:"active"`
		Model  string `json:"model"`
	}

	providers := []providerStatus{
		{Name: "ollama", Type: "Local", Active: s.cfg.AI.Provider == "ollama", Model: s.cfg.AI.Ollama.Model},
		{Name: "openai", Type: "OpenAI API", Active: s.cfg.AI.Provider == "openai", Model: s.cfg.AI.OpenAI.Model},
		{Name: "deepseek", Type: "DeepSeek API", Active: s.cfg.AI.Provider == "deepseek", Model: s.cfg.AI.DeepSeek.Model},
		{Name: "qianwen", Type: "通义千问", Active: s.cfg.AI.Provider == "qianwen", Model: s.cfg.AI.QianWen.Model},
		{Name: "gemini", Type: "Google Gemini", Active: s.cfg.AI.Provider == "gemini", Model: s.cfg.AI.Gemini.Model},
	}

	writeJSON(w, providers)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	// Return safe config info (no secrets)
	writeJSON(w, map[string]interface{}{
		"language":    s.cfg.Language,
		"ai_provider": s.cfg.AI.Provider,
		"scan_interval_seconds": s.cfg.Scanner.IntervalSeconds,
		"ai_enhanced": s.cfg.Scanner.AIEnhanced,
	})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(dashboardHTML))
}

// --- Helpers ---

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
