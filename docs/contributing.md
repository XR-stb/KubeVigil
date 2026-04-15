# Contributing to KubeVigil

Thank you for your interest in contributing to KubeVigil! 🎉

## How to Contribute

### Reporting Issues

- Use GitHub Issues to report bugs or request features
- Include steps to reproduce for bug reports
- Include your environment info (OS, K8s version, Go version)

### Pull Requests

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make your changes
4. Run tests: `make test`
5. Run linter: `make lint`
6. Commit with a clear message: `git commit -m "feat: add xxx analyzer"`
7. Push and create a Pull Request

### Commit Message Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add new analyzer for PVC issues
fix: correct OOMKilled detection logic
docs: update configuration guide
refactor: simplify AI provider interface
test: add tests for cost analyzer
chore: update dependencies
```

### Code Style

- Go code follows standard `gofmt` formatting
- Run `make fmt` before committing
- Add tests for new features
- Document exported functions

### Adding a New Analyzer

1. Create a new file in `internal/analyzer/` (e.g., `pvc.go`)
2. Implement the `Analyzer` interface
3. Register it in the analyzer registry
4. Add both English and Chinese messages
5. Add tests

### Adding a New Notifier

1. Create a new file in `internal/notifier/provider/` (e.g., `discord.go`)
2. Implement the `Notifier` interface
3. Add config fields in `internal/config/config.go`
4. Register it in the notifier manager
5. Update the default config template

### Adding a New AI Provider

1. If the API is OpenAI-compatible, just add config — the `OpenAICompatibleProvider` handles it
2. If the API has a unique format (like Gemini), create a new file in `internal/ai/provider/`
3. Implement the `Provider` interface
4. Register it in the provider registry

## Development Setup

```bash
# Clone
git clone https://github.com/XR-stb/kubevigil.git
cd kubevigil

# Install dependencies
go mod download

# Build
make build

# Run tests
make test

# Run linter (requires golangci-lint)
make lint
```

### Prerequisites

- Go 1.22+
- A Kubernetes cluster (Kind/Minikube for local dev)
- (Optional) Ollama for local AI testing

## Code of Conduct

Be respectful, be kind, be constructive. We're all here to build something useful.

## License

By contributing, you agree that your contributions will be licensed under the Apache License 2.0.
