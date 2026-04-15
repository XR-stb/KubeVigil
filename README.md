<div align="center">

# 🛡️ KubeVigil

### AI-Powered Kubernetes Watchdog

**Predict · Prevent · Protect**

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue?style=flat-square)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/XR-stb/kubevigil/ci.yaml?style=flat-square&label=CI)](https://github.com/XR-stb/kubevigil/actions)

[English](README.md) · [中文](README_zh.md) · [Documentation](docs/) · [Contributing](docs/contributing.md)

</div>

---

## 🤔 What is KubeVigil?

KubeVigil is an open-source, AI-powered Kubernetes intelligent operations platform that **predicts issues before they happen**.

Unlike traditional monitoring tools that alert you _after_ something breaks, KubeVigil analyzes trends and patterns to warn you _before_ failures occur.

```
Traditional Monitoring:  Problem happens → Alert fires → You scramble to fix
KubeVigil:               AI detects trend → Warns you early → You prevent the issue
```

## ✨ Key Features

| Feature | Description | Status |
|---------|-------------|--------|
| 🩺 **Smart Diagnostics** | 20+ built-in analyzers detect common K8s issues (CrashLoopBackOff, OOMKilled, misconfigured resources, security risks) | ✅ Ready |
| 🤖 **AI-Enhanced Analysis** | LLM provides root cause analysis, detailed explanations, and fix suggestions in plain language | ✅ Ready |
| 🔮 **Predictive Alerts** | Time-series forecasting predicts CPU/memory exhaustion, disk full, SLA violations _before_ they happen | ✅ Ready |
| 💰 **Cost Optimization** | Identifies wasted resources, over-provisioned workloads, and gives right-sizing recommendations | ✅ Ready |
| 🏥 **Health Scoring** | 0-100 health score per namespace/workload with trend visualization | ✅ Ready |
| 📊 **Web Dashboard** | Beautiful, intuitive dashboard with AI-generated insights | ✅ Ready |
| 🔔 **Multi-Channel Alerts** | WeCom, DingTalk, Feishu, Slack, Telegram, Email, Webhook | ✅ Ready |
| 🇨🇳 **Chinese Native** | First-class Chinese language support for diagnostics and suggestions | ✅ Ready |

## 🤖 Supported AI Providers

KubeVigil works with **any** LLM — local or cloud. Users can freely configure their preferred provider:

| Provider | Type | Privacy | Cost |
|----------|------|---------|------|
| **Ollama** | Local (recommended) | ✅ Data stays local | Free |
| **DeepSeek** | Cloud API | ⚠️ Data sent to API | Very Low |
| **OpenAI** | Cloud API | ⚠️ Data sent to API | Medium |
| **通义千问 (QianWen)** | Cloud API | ⚠️ Data sent to API | Low |
| **Google Gemini** | Cloud API | ⚠️ Data sent to API | Low |
| **Custom** | Any OpenAI-compatible API | Depends | Depends |

## 🚀 Quick Start

### Install

```bash
# Download the latest release
curl -sSL https://github.com/XR-stb/kubevigil/releases/latest/download/kubevigil-linux-amd64 -o kubevigil
chmod +x kubevigil
sudo mv kubevigil /usr/local/bin/

# Or build from source
git clone https://github.com/XR-stb/kubevigil.git
cd kubevigil
make build
```

### Basic Usage

```bash
# Generate a config file
kubevigil init

# Scan your cluster
kubevigil scan

# Scan a specific namespace
kubevigil scan -n production

# Start the web dashboard
kubevigil serve

# Check version
kubevigil version
```

### Docker

```bash
docker run -v ~/.kube/config:/home/kubevigil/.kube/config:ro \
  ghcr.io/xr-stb/kubevigil:latest scan
```

### Helm (Kubernetes)

```bash
helm repo add kubevigil https://xr-stb.github.io/kubevigil
helm install kubevigil kubevigil/kubevigil
```

## ⚙️ Configuration

KubeVigil uses a YAML configuration file. Generate one with `kubevigil init`:

```yaml
# AI Provider (choose one)
ai:
  provider: ollama          # ollama / openai / deepseek / qianwen / gemini / custom
  ollama:
    endpoint: "http://localhost:11434"
    model: "qwen2.5:7b"

# Notifications (enable any combination)
notifiers:
  wecom:
    enabled: true
    webhook_url: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
  feishu:
    enabled: true
    webhook_url: "https://open.feishu.cn/open-apis/bot/v2/hook/..."
```

See [full configuration reference](docs/configuration.md) for all options.

## 🏗️ Architecture

```
┌──────────────────────────────────────────────────┐
│                    KubeVigil                      │
│                                                   │
│  ┌─────────┐  ┌────────────┐  ┌───────────────┐ │
│  │Collector │──▶  Analyzers  │──▶│  Dashboard    │ │
│  │ K8s API  │  │  + AI LLM  │  │  + Notifiers  │ │
│  │ Prom API │  │  + Forecast │  │  + REST API   │ │
│  └─────────┘  └────────────┘  └───────────────┘ │
│                                                   │
│  Deploy: Helm Chart / Docker / Binary             │
└──────────────────────────────────────────────────┘
```

## 🗺️ Roadmap

- [x] **Phase 0**: Project skeleton, CLI framework, provider interfaces
- [x] **Phase 1**: K8s scanning + AI diagnostics (12 rules, 5 analyzers)
- [x] **Phase 2**: Web dashboard + health scoring + REST API
- [x] **Phase 3**: Prometheus integration + predictive alerting (linear regression + anomaly detection)
- [x] **Phase 4**: Cost analysis + optimization recommendations
- [ ] **Phase 5**: K8s Operator, multi-cluster, ChatOps

## 🤝 Contributing

Contributions are welcome! Whether it's a bug report, feature request, or pull request.

See [CONTRIBUTING.md](docs/contributing.md) for guidelines.

## 📄 License

[Apache License 2.0](LICENSE)

---

<div align="center">

**⭐ If KubeVigil helps you, please star this repo — it means a lot!**

Made with ❤️ by [XR-stb](https://github.com/XR-stb)

</div>
