<div align="center">

# 🛡️ KubeVigil

### AI 驱动的 Kubernetes 智能运维平台

**预测 · 预防 · 守护**

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue?style=flat-square)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/XR-stb/kubevigil/ci.yaml?style=flat-square&label=CI)](https://github.com/XR-stb/kubevigil/actions)

[English](README.md) · [中文](README_zh.md) · [文档](docs/) · [贡献指南](docs/contributing.md)

</div>

---

## 🤔 KubeVigil 是什么？

KubeVigil 是一个开源的 AI 驱动 Kubernetes 智能运维平台，**在故障发生前预警**。

和传统监控工具不同——它们在出事*之后*告警，而 KubeVigil 分析趋势和模式，在问题*发生之前*就提醒你。

```
传统监控：问题发生 → 告警响起 → 你手忙脚乱修复
KubeVigil：AI 检测趋势 → 提前预警 → 你从容预防
```

## ✨ 核心功能

| 功能 | 说明 | 状态 |
|------|------|------|
| 🩺 **智能诊断** | 20+ 内置分析器，检测常见 K8s 问题（CrashLoopBackOff、OOMKilled、配置错误、安全风险） | ✅ 就绪 |
| 🤖 **AI 增强分析** | 大模型提供根因分析、详细解释和修复建议，用大白话告诉你怎么修 | ✅ 就绪 |
| 🔮 **预测性预警** | 时序预测 CPU/内存耗尽、磁盘满、SLA 违规——在它发生*之前* | ✅ 就绪 |
| 💰 **资源成本优化** | 识别资源浪费、过量分配，给出精准的调整建议 | ✅ 就绪 |
| 🏥 **健康评分** | 每个 Namespace/Workload 一个 0-100 健康分，趋势可视化 | ✅ 就绪 |
| 📊 **可视化面板** | 直观美观的 Web Dashboard，AI 生成洞察摘要 | ✅ 就绪 |
| 🔔 **全渠道通知** | 企业微信、钉钉、飞书、Slack、Telegram、邮件、Webhook | ✅ 就绪 |
| 🇨🇳 **中文原生** | 诊断结果和建议默认中文输出 | ✅ 就绪 |

## 🤖 支持的 AI 模型

KubeVigil 支持**任何** LLM——本地或云端，用户自由配置：

| 供应商 | 类型 | 数据隐私 | 成本 |
|--------|------|---------|------|
| **Ollama** | 本地部署（推荐） | ✅ 数据不出集群 | 免费 |
| **DeepSeek** | 云端 API | ⚠️ 数据传输到 API | 极低 |
| **通义千问** | 云端 API | ⚠️ 数据传输到 API | 低 |
| **OpenAI** | 云端 API | ⚠️ 数据传输到 API | 中等 |
| **Google Gemini** | 云端 API | ⚠️ 数据传输到 API | 低 |
| **自定义** | 任何 OpenAI 兼容 API | 取决于提供商 | 取决于提供商 |

## 🚀 快速开始

### 安装

```bash
# 下载最新版本
curl -sSL https://github.com/XR-stb/kubevigil/releases/latest/download/kubevigil-linux-amd64 -o kubevigil
chmod +x kubevigil
sudo mv kubevigil /usr/local/bin/

# 或从源码构建
git clone https://github.com/XR-stb/kubevigil.git
cd kubevigil
make build
```

### 基本使用

```bash
# 生成默认配置文件
kubevigil init

# 扫描集群
kubevigil scan

# 扫描指定命名空间
kubevigil scan -n production

# 启动 Web 面板
kubevigil serve

# 查看版本
kubevigil version
```

### Docker 部署

```bash
docker run -v ~/.kube/config:/home/kubevigil/.kube/config:ro \
  ghcr.io/xr-stb/kubevigil:latest scan
```

### Helm 部署（推荐）

```bash
helm repo add kubevigil https://xr-stb.github.io/kubevigil
helm install kubevigil kubevigil/kubevigil
```

## ⚙️ 配置示例

运行 `kubevigil init` 生成配置文件，然后按需修改：

```yaml
# 语言设置
language: zh

# AI 模型配置（选一个即可）
ai:
  provider: ollama          # ollama / openai / deepseek / qianwen / gemini / custom
  ollama:
    endpoint: "http://localhost:11434"
    model: "qwen2.5:7b"

# 通知渠道（可同时启用多个）
notifiers:
  wecom:
    enabled: true
    webhook_url: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
  feishu:
    enabled: true
    webhook_url: "https://open.feishu.cn/open-apis/bot/v2/hook/..."
  dingtalk:
    enabled: true
    webhook_url: "https://oapi.dingtalk.com/robot/send?access_token=..."
```

## 🏗️ 架构

```
┌──────────────────────────────────────────────────┐
│                    KubeVigil                      │
│                                                   │
│  ┌─────────┐  ┌────────────┐  ┌───────────────┐ │
│  │ 数据采集  │──▶  分析引擎   │──▶│  展示 & 通知   │ │
│  │ K8s API  │  │  内置规则   │  │  Web Dashboard│ │
│  │ Prom API │  │  AI 大模型  │  │  多渠道推送    │ │
│  │          │  │  时序预测   │  │  REST API     │ │
│  └─────────┘  └────────────┘  └───────────────┘ │
│                                                   │
│  部署方式：Helm Chart / Docker / 单二进制文件       │
└──────────────────────────────────────────────────┘
```

## 🗺️ 开发路线

- [x] **Phase 0**: 项目骨架、CLI 框架、Provider 接口
- [x] **Phase 1**: K8s 集群扫描 + AI 诊断（12 条规则，5 个分析器）
- [x] **Phase 2**: Web Dashboard + 健康评分 + REST API
- [x] **Phase 3**: Prometheus 集成 + 预测性预警（线性回归 + 异常检测）
- [x] **Phase 4**: 资源成本分析 + 优化建议
- [ ] **Phase 5**: K8s Operator、多集群管理、ChatOps

## 🤝 参与贡献

欢迎任何形式的贡献！提 Issue、Feature Request 或 Pull Request 都行。

详见[贡献指南](docs/contributing.md)。

## 📄 开源协议

[Apache License 2.0](LICENSE)

---

<div align="center">

**⭐ 如果 KubeVigil 对你有帮助，请点个 Star 支持一下！**

Made with ❤️ by [XR-stb](https://github.com/XR-stb)

</div>
