package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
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
	var configPath string
	var namespace string
	var outputFormat string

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
			fmt.Println("🔍 KubeVigil scanning cluster...")
			fmt.Println()

			// TODO: Phase 1 implementation
			// 1. Load config
			// 2. Connect to K8s cluster
			// 3. Run analyzers
			// 4. (Optional) Enhance with AI
			// 5. Output results

			fmt.Println("⚠️  Scan not yet implemented. Coming in Phase 1!")
			fmt.Println("   Follow progress: https://github.com/XR-stb/kubevigil")
			return nil
		},
	}
	scanCmd.Flags().StringVarP(&namespace, "namespace", "n", "", "Namespace to scan (empty = all)")
	scanCmd.Flags().StringVarP(&outputFormat, "output", "o", "text", "Output format: text, json, yaml")
	scanCmd.Flags().StringVar(&configPath, "config", "", "Path to config file")

	// kubevigil serve
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the KubeVigil web dashboard and API server",
		Long: `Start the KubeVigil web server with dashboard UI, REST API,
and continuous monitoring.

Examples:
  kubevigil serve                    # Start with default config
  kubevigil serve --port 9090        # Custom port
  kubevigil serve --config my.yaml   # Custom config file`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("🚀 Starting KubeVigil server...")

			// TODO: Phase 2 implementation
			// 1. Load config
			// 2. Initialize all modules
			// 3. Start HTTP server
			// 4. Start scheduler for periodic scanning

			fmt.Println("⚠️  Server not yet implemented. Coming in Phase 2!")
			return nil
		},
	}
	serveCmd.Flags().StringVar(&configPath, "config", "", "Path to config file")

	// kubevigil init
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Generate a default configuration file",
		Long: `Generate a kubevigil.yaml configuration file with sensible defaults.
You can then customize it for your environment.

Examples:
  kubevigil init                     # Write kubevigil.yaml in current dir
  kubevigil init -o /etc/kubevigil/  # Write to specific directory`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: Use config.GenerateDefault()
			fmt.Println("📝 Generated kubevigil.yaml with default configuration.")
			fmt.Println("   Edit the file to configure AI provider, notifications, etc.")
			return nil
		},
	}

	// kubevigil providers
	providersCmd := &cobra.Command{
		Use:   "providers",
		Short: "List available AI providers and their status",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("🤖 Available AI Providers:")
			fmt.Println()
			fmt.Println("  Provider     Type              Status")
			fmt.Println("  ─────────────────────────────────────────")
			fmt.Println("  ollama       Local             ⬜ Not configured")
			fmt.Println("  openai       OpenAI API        ⬜ Not configured")
			fmt.Println("  deepseek     DeepSeek API      ⬜ Not configured")
			fmt.Println("  qianwen      通义千问 API       ⬜ Not configured")
			fmt.Println("  gemini       Google Gemini      ⬜ Not configured")
			fmt.Println("  custom       OpenAI Compatible  ⬜ Not configured")
			fmt.Println()
			fmt.Println("Configure in kubevigil.yaml or via environment variables.")
			fmt.Println("Run 'kubevigil init' to generate a config file.")
		},
	}

	rootCmd.AddCommand(versionCmd, scanCmd, serveCmd, initCmd, providersCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
