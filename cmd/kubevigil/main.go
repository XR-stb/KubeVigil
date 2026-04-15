package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/XR-stb/kubevigil/internal/ai"
	"github.com/XR-stb/kubevigil/internal/ai/provider"
	"github.com/XR-stb/kubevigil/internal/analyzer"
	"github.com/XR-stb/kubevigil/internal/collector"
	"github.com/XR-stb/kubevigil/internal/config"
	"github.com/XR-stb/kubevigil/internal/server"
)

// Build-time variables (set by -ldflags)
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "kubevigil",
		Short: "KubeVigil - AI-Powered K8s Watchdog",
		Long: `KubeVigil is an AI-powered Kubernetes intelligent operations platform.
It predicts issues before they happen, diagnoses problems with AI,
and helps you maintain healthy clusters.

  Predict · Prevent · Protect
  预测 · 预防 · 守护`,
	}

	// Global flags
	var configPath string
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "Path to config file")

	// kubevigil version
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print the version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("KubeVigil %s\n", version)
			fmt.Printf("  Commit:     %s\n", commit)
			fmt.Printf("  Build Date: %s\n", date)
		},
	}

	// kubevigil scan
	var namespace string
	var outputFormat string
	var noAI bool

	scanCmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan the cluster for issues and get AI-powered diagnostics",
		Long: `Scan your Kubernetes cluster for common issues, misconfigurations,
and potential risks. Results are enhanced with AI analysis.

Examples:
  kubevigil scan                    # Scan all namespaces
  kubevigil scan -n default         # Scan specific namespace
  kubevigil scan -o json            # Output as JSON
  kubevigil scan --no-ai            # Skip AI enhancement`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runScan(configPath, namespace, outputFormat, noAI)
		},
	}
	scanCmd.Flags().StringVarP(&namespace, "namespace", "n", "", "Namespace to scan (empty = all)")
	scanCmd.Flags().StringVarP(&outputFormat, "output", "o", "text", "Output format: text, json")
	scanCmd.Flags().BoolVar(&noAI, "no-ai", false, "Skip AI enhancement")

	// kubevigil serve
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the KubeVigil web dashboard and API server",
		Long: `Start the KubeVigil web server with dashboard UI, REST API,
and continuous monitoring with periodic scanning.

Examples:
  kubevigil serve                    # Start with default config
  kubevigil serve --config my.yaml   # Custom config file`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			srv, err := server.NewServer(cfg)
			if err != nil {
				return fmt.Errorf("init server: %w", err)
			}
			return srv.Start()
		},
	}

	// kubevigil init
	var initOutputDir string
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Generate a default configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			outputPath := "kubevigil.yaml"
			if initOutputDir != "" {
				outputPath = initOutputDir + "/kubevigil.yaml"
			}
			if err := config.GenerateDefault(outputPath); err != nil {
				return fmt.Errorf("failed to generate config: %w", err)
			}
			fmt.Printf("📝 Generated %s with default configuration.\n", outputPath)
			fmt.Println("   Edit the file to configure AI provider, notifications, etc.")
			return nil
		},
	}
	initCmd.Flags().StringVarP(&initOutputDir, "output", "o", "", "Output directory")

	// kubevigil providers
	providersCmd := &cobra.Command{
		Use:   "providers",
		Short: "List available AI providers and their status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return listProviders(configPath)
		},
	}

	rootCmd.AddCommand(versionCmd, scanCmd, serveCmd, initCmd, providersCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// runScan executes the full scan pipeline.
func runScan(configPath, namespace, outputFormat string, noAI bool) error {
	// 1. Load config
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Override namespace if specified via flag
	namespaces := cfg.Kubernetes.Namespaces
	if namespace != "" {
		namespaces = []string{namespace}
	}

	fmt.Println("🔍 KubeVigil scanning cluster...")
	fmt.Println()

	// 2. Collect cluster data
	k8sCollector, err := collector.NewKubernetesCollector(
		cfg.Kubernetes.Kubeconfig,
		namespaces,
		cfg.Kubernetes.ExcludeNamespaces,
	)
	if err != nil {
		return fmt.Errorf("connect to cluster: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	snapshot, err := k8sCollector.Collect(ctx)
	if err != nil {
		return fmt.Errorf("collect cluster data: %w", err)
	}

	fmt.Printf("📊 Collected: %d nodes, %d pods, %d events, %d services\n",
		len(snapshot.Nodes), len(snapshot.Pods), len(snapshot.Events), len(snapshot.Services))
	fmt.Println()

	// 3. Run analyzers
	registry := analyzer.NewDefaultRegistry(snapshot)
	findings, err := registry.RunAll(ctx)
	if err != nil {
		return fmt.Errorf("analyze: %w", err)
	}

	// 4. AI enhancement (optional)
	if !noAI && cfg.Scanner.AIEnhanced && len(findings) > 0 {
		fmt.Println("🤖 Enhancing results with AI analysis...")

		providerRegistry, err := provider.NewRegistry(&cfg.AI)
		if err != nil {
			fmt.Printf("⚠️  AI provider not available: %s (continuing without AI)\n", err)
		} else {
			activeProvider := providerRegistry.Active()
			available, _ := activeProvider.IsAvailable(ctx)
			if available {
				engine := ai.NewEngine(activeProvider, cfg.Language, cfg.AI.CacheTTL)
				findings, _ = engine.EnhanceFindings(ctx, findings)
				fmt.Printf("   Using AI provider: %s\n", activeProvider.Name())
			} else {
				fmt.Printf("⚠️  AI provider '%s' is not reachable (continuing without AI)\n", activeProvider.Name())
			}
		}
		fmt.Println()
	}

	// 5. Output results
	if outputFormat == "json" {
		return outputJSON(findings)
	}
	outputText(findings, cfg.Language)
	return nil
}

// outputText renders findings in a human-readable format.
func outputText(findings []analyzer.Finding, lang string) {
	if len(findings) == 0 {
		if lang == "zh" {
			fmt.Println("✅ 未发现问题，集群状态良好！")
		} else {
			fmt.Println("✅ No issues found. Cluster looks healthy!")
		}
		return
	}

	// Count by severity
	critical, warning, info := 0, 0, 0
	for _, f := range findings {
		switch f.Severity {
		case analyzer.SeverityCritical:
			critical++
		case analyzer.SeverityWarning:
			warning++
		case analyzer.SeverityInfo:
			info++
		}
	}

	fmt.Printf("Found %d issues: ", len(findings))
	if critical > 0 {
		fmt.Printf("🔴 %d critical  ", critical)
	}
	if warning > 0 {
		fmt.Printf("🟡 %d warning  ", warning)
	}
	if info > 0 {
		fmt.Printf("🔵 %d info  ", info)
	}
	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))

	for i, f := range findings {
		icon := severityIcon(f.Severity)
		title := f.Title
		message := f.Message
		suggestion := f.Suggestion
		if lang == "zh" {
			title = f.TitleZh
			message = f.MessageZh
			suggestion = f.SuggestionZh
		}
		if title == "" {
			title = f.Title
		}
		if message == "" {
			message = f.Message
		}
		if suggestion == "" {
			suggestion = f.Suggestion
		}

		fmt.Printf("\n%s #%d %s\n", icon, i+1, title)
		fmt.Printf("   %s: %s/%s", f.Resource.Kind, f.Resource.Namespace, f.Resource.Name)
		fmt.Println()
		fmt.Printf("   %s\n", message)

		if suggestion != "" {
			if lang == "zh" {
				fmt.Printf("   💡 建议: %s\n", suggestion)
			} else {
				fmt.Printf("   💡 Suggestion: %s\n", suggestion)
			}
		}

		if f.AIAnalysis != "" {
			fmt.Println()
			if lang == "zh" {
				fmt.Println("   🤖 AI 分析:")
			} else {
				fmt.Println("   🤖 AI Analysis:")
			}
			// Indent AI analysis
			for _, line := range strings.Split(f.AIAnalysis, "\n") {
				fmt.Printf("   %s\n", line)
			}
		}

		if i < len(findings)-1 {
			fmt.Println(strings.Repeat("─", 60))
		}
	}

	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))
	if lang == "zh" {
		fmt.Println("💡 运行 'kubevigil scan -o json' 获取 JSON 格式输出")
		fmt.Println("📖 文档: https://github.com/XR-stb/kubevigil")
	} else {
		fmt.Println("💡 Run 'kubevigil scan -o json' for JSON output")
		fmt.Println("📖 Docs: https://github.com/XR-stb/kubevigil")
	}
}

// outputJSON renders findings as JSON.
func outputJSON(findings []analyzer.Finding) error {
	data, err := json.MarshalIndent(findings, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func severityIcon(s analyzer.Severity) string {
	switch s {
	case analyzer.SeverityCritical:
		return "🔴"
	case analyzer.SeverityWarning:
		return "🟡"
	default:
		return "🔵"
	}
}

// listProviders shows available AI providers and their connection status.
func listProviders(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		// Use defaults if no config
		cfg = config.DefaultConfig()
	}

	fmt.Println("🤖 AI Providers:")
	fmt.Println()
	fmt.Printf("  %-12s %-22s %-10s %s\n", "Provider", "Type", "Status", "Model")
	fmt.Println("  " + strings.Repeat("─", 65))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	providers := []struct {
		name    string
		typeName string
		check   func() (bool, string)
	}{
		{"ollama", "Local", func() (bool, string) {
			p := provider.NewOllamaProvider(&cfg.AI.Ollama)
			ok, _ := p.IsAvailable(ctx)
			return ok, cfg.AI.Ollama.Model
		}},
		{"openai", "OpenAI API", func() (bool, string) {
			return cfg.AI.OpenAI.APIKey != "", cfg.AI.OpenAI.Model
		}},
		{"deepseek", "DeepSeek API", func() (bool, string) {
			return cfg.AI.DeepSeek.APIKey != "", cfg.AI.DeepSeek.Model
		}},
		{"qianwen", "通义千问 API", func() (bool, string) {
			return cfg.AI.QianWen.APIKey != "", cfg.AI.QianWen.Model
		}},
		{"gemini", "Google Gemini", func() (bool, string) {
			return cfg.AI.Gemini.APIKey != "", cfg.AI.Gemini.Model
		}},
		{"custom", "OpenAI Compatible", func() (bool, string) {
			return cfg.AI.Custom.BaseURL != "", cfg.AI.Custom.Model
		}},
	}

	for _, p := range providers {
		ok, model := p.check()
		status := "⬜ Not configured"
		if ok {
			status = "✅ Available"
		}
		active := ""
		if p.name == cfg.AI.Provider {
			active = " ← active"
		}

		fmt.Printf("  %-12s %-22s %-18s %s%s\n", p.name, p.typeName, status, model, active)
	}

	fmt.Println()
	fmt.Println("  Configure in kubevigil.yaml or via environment variables.")
	fmt.Println("  Run 'kubevigil init' to generate a config file.")
	return nil
}
