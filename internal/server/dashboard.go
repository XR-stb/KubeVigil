package server

// dashboardHTML is the embedded single-page dashboard.
// Using Vue3 + TailwindCSS via CDN for zero-build deployment.
const dashboardHTML = `<!DOCTYPE html>
<html lang="zh" class="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>KubeVigil - AI-Powered K8s Watchdog</title>
  <script src="https://unpkg.com/vue@3/dist/vue.global.prod.js"></script>
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = {
      darkMode: 'class',
      theme: {
        extend: {
          colors: {
            vigil: { 50:'#f0f9ff',100:'#e0f2fe',200:'#bae6fd',300:'#7dd3fc',400:'#38bdf8',500:'#0ea5e9',600:'#0284c7',700:'#0369a1',800:'#075985',900:'#0c4a6e' }
          }
        }
      }
    }
  </script>
  <style>
    [v-cloak] { display: none; }
    .fade-enter-active, .fade-leave-active { transition: opacity 0.3s; }
    .fade-enter-from, .fade-leave-to { opacity: 0; }
    .glass { background: rgba(15,23,42,0.8); backdrop-filter: blur(20px); border: 1px solid rgba(255,255,255,0.1); }
    .score-ring { transition: stroke-dashoffset 1s ease-in-out; }
    @keyframes pulse-glow { 0%,100%{box-shadow:0 0 5px rgba(14,165,233,0.3)} 50%{box-shadow:0 0 20px rgba(14,165,233,0.6)} }
    .glow { animation: pulse-glow 2s infinite; }
  </style>
</head>
<body class="bg-slate-950 text-white min-h-screen">
<div id="app" v-cloak>
  <!-- Header -->
  <header class="glass sticky top-0 z-50 px-6 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <span class="text-2xl">🛡️</span>
      <h1 class="text-xl font-bold bg-gradient-to-r from-vigil-400 to-cyan-400 bg-clip-text text-transparent">KubeVigil</h1>
      <span class="text-xs text-slate-500 ml-2">AI-Powered K8s Watchdog</span>
    </div>
    <div class="flex items-center gap-4">
      <span class="text-xs text-slate-400">Last scan: {{ lastScanAgo }}</span>
      <button @click="triggerScan" class="px-3 py-1.5 bg-vigil-600 hover:bg-vigil-500 rounded-lg text-sm transition-all" :class="{'opacity-50':scanning}">
        {{ scanning ? '⏳ Scanning...' : '🔍 Scan Now' }}
      </button>
      <button @click="toggleTheme" class="p-2 rounded-lg hover:bg-slate-800 transition-all">
        {{ isDark ? '☀️' : '🌙' }}
      </button>
    </div>
  </header>

  <!-- Navigation -->
  <nav class="px-6 py-3 flex gap-2 border-b border-slate-800">
    <button v-for="tab in tabs" :key="tab.id" @click="activeTab=tab.id"
      :class="activeTab===tab.id ? 'bg-vigil-600 text-white' : 'text-slate-400 hover:text-white hover:bg-slate-800'"
      class="px-4 py-2 rounded-lg text-sm transition-all">
      {{ tab.icon }} {{ tab.label }}
    </button>
  </nav>

  <!-- Main Content -->
  <main class="p-6 max-w-7xl mx-auto">

    <!-- Dashboard Tab -->
    <div v-if="activeTab==='dashboard'">
      <!-- Score + Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <!-- Health Score -->
        <div class="glass rounded-2xl p-6 flex flex-col items-center" :class="healthScore>=70?'glow':''">
          <svg width="120" height="120" viewBox="0 0 120 120">
            <circle cx="60" cy="60" r="52" fill="none" stroke="#1e293b" stroke-width="8"/>
            <circle cx="60" cy="60" r="52" fill="none" :stroke="scoreColor" stroke-width="8" stroke-linecap="round"
              :stroke-dasharray="326.7" :stroke-dashoffset="326.7*(1-healthScore/100)" transform="rotate(-90 60 60)" class="score-ring"/>
            <text x="60" y="55" text-anchor="middle" fill="white" font-size="28" font-weight="bold">{{ healthScore }}</text>
            <text x="60" y="75" text-anchor="middle" :fill="scoreColor" font-size="14">{{ healthGrade }}</text>
          </svg>
          <span class="text-sm text-slate-400 mt-2">集群健康分</span>
        </div>

        <!-- Stats Cards -->
        <div class="glass rounded-2xl p-6">
          <div class="text-3xl font-bold">{{ clusterInfo.nodes || 0 }}</div>
          <div class="text-slate-400 text-sm mt-1">节点</div>
          <div class="text-3xl font-bold mt-4">{{ clusterInfo.pods || 0 }}</div>
          <div class="text-slate-400 text-sm mt-1">Pod</div>
        </div>

        <div class="glass rounded-2xl p-6">
          <div class="text-3xl font-bold text-red-400">{{ criticalCount }}</div>
          <div class="text-slate-400 text-sm mt-1">🔴 严重问题</div>
          <div class="text-3xl font-bold mt-4 text-yellow-400">{{ warningCount }}</div>
          <div class="text-slate-400 text-sm mt-1">🟡 警告</div>
        </div>

        <div class="glass rounded-2xl p-6">
          <div class="text-2xl font-bold text-green-400">${{ monthlyCost }}</div>
          <div class="text-slate-400 text-sm mt-1">💰 预估月费</div>
          <div class="text-lg font-bold mt-4 text-vigil-400">{{ costSuggestions }} 条</div>
          <div class="text-slate-400 text-sm mt-1">优化建议</div>
        </div>
      </div>

      <!-- Namespace Scores -->
      <div class="glass rounded-2xl p-6 mb-8" v-if="nsScores.length">
        <h2 class="text-lg font-bold mb-4">📊 命名空间健康排行</h2>
        <div class="space-y-3">
          <div v-for="ns in nsScores" :key="ns.name" class="flex items-center gap-4">
            <span class="w-32 text-sm truncate">{{ ns.name }}</span>
            <div class="flex-1 bg-slate-800 rounded-full h-4 overflow-hidden">
              <div class="h-full rounded-full transition-all duration-1000"
                :style="{width: ns.score+'%'}"
                :class="ns.score>=70?'bg-green-500':ns.score>=50?'bg-yellow-500':'bg-red-500'">
              </div>
            </div>
            <span class="w-12 text-right text-sm font-mono" :class="ns.score>=70?'text-green-400':ns.score>=50?'text-yellow-400':'text-red-400'">
              {{ ns.score }}
            </span>
            <span class="w-8 text-center font-bold" :class="ns.score>=70?'text-green-400':ns.score>=50?'text-yellow-400':'text-red-400'">
              {{ ns.grade }}
            </span>
          </div>
        </div>
      </div>

      <!-- Recent Findings Preview -->
      <div class="glass rounded-2xl p-6" v-if="findings.length">
        <h2 class="text-lg font-bold mb-4">🩺 最近发现的问题</h2>
        <div class="space-y-3">
          <div v-for="(f,i) in findings.slice(0,5)" :key="i"
            class="p-4 rounded-xl bg-slate-800/50 hover:bg-slate-800 transition-all cursor-pointer"
            @click="activeTab='diagnosis'">
            <div class="flex items-center gap-2">
              <span>{{ severityIcon(f.severity) }}</span>
              <span class="font-medium">{{ f.title_zh || f.title }}</span>
            </div>
            <div class="text-sm text-slate-400 mt-1">{{ f.resource.kind }}/{{ f.resource.name }} · {{ f.resource.namespace }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Diagnosis Tab -->
    <div v-if="activeTab==='diagnosis'">
      <div class="flex items-center justify-between mb-6">
        <h2 class="text-xl font-bold">🩺 诊断结果</h2>
        <div class="flex gap-2">
          <button v-for="sev in ['all','critical','warning','info']" :key="sev"
            @click="filterSeverity=sev"
            :class="filterSeverity===sev?'bg-vigil-600':'bg-slate-800 hover:bg-slate-700'"
            class="px-3 py-1 rounded-lg text-sm transition-all capitalize">
            {{ sev === 'all' ? '全部 ('+findings.length+')' : severityIcon(sev)+' '+sev }}
          </button>
        </div>
      </div>

      <div class="space-y-4">
        <div v-for="(f,i) in filteredFindings" :key="i"
          class="glass rounded-2xl p-6 hover:border-vigil-500/30 transition-all">
          <div class="flex items-start justify-between">
            <div>
              <div class="flex items-center gap-2 mb-2">
                <span class="text-lg">{{ severityIcon(f.severity) }}</span>
                <h3 class="font-bold">{{ f.title_zh || f.title }}</h3>
              </div>
              <div class="text-sm text-slate-400 mb-3">
                📦 {{ f.resource.kind }}/{{ f.resource.name }}
                <span v-if="f.resource.namespace">· 📁 {{ f.resource.namespace }}</span>
              </div>
            </div>
            <span class="px-2 py-1 rounded text-xs uppercase"
              :class="f.severity==='critical'?'bg-red-500/20 text-red-400':f.severity==='warning'?'bg-yellow-500/20 text-yellow-400':'bg-blue-500/20 text-blue-400'">
              {{ f.severity }}
            </span>
          </div>

          <p class="text-slate-300 mb-3">{{ f.message_zh || f.message }}</p>

          <div v-if="f.suggestion_zh || f.suggestion" class="p-3 rounded-lg bg-green-500/10 border border-green-500/20 mb-3">
            <span class="text-green-400 text-sm font-medium">💡 建议:</span>
            <pre class="text-green-300 text-sm mt-1 whitespace-pre-wrap font-mono">{{ f.suggestion_zh || f.suggestion }}</pre>
          </div>

          <div v-if="f.ai_analysis" class="p-3 rounded-lg bg-vigil-500/10 border border-vigil-500/20">
            <span class="text-vigil-400 text-sm font-medium">🤖 AI 分析:</span>
            <div class="text-slate-300 text-sm mt-1 whitespace-pre-wrap">{{ f.ai_analysis }}</div>
          </div>
        </div>

        <div v-if="filteredFindings.length===0" class="text-center py-12 text-slate-500">
          ✅ 无匹配的问题
        </div>
      </div>
    </div>

    <!-- Cost Tab -->
    <div v-if="activeTab==='cost'">
      <h2 class="text-xl font-bold mb-6">💰 资源成本分析</h2>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="glass rounded-2xl p-6 text-center">
          <div class="text-3xl font-bold text-green-400">${{ monthlyCost }}</div>
          <div class="text-slate-400 text-sm mt-2">预估月费 ({{ costData.currency || 'USD' }})</div>
        </div>
        <div class="glass rounded-2xl p-6 text-center">
          <div class="text-3xl font-bold text-vigil-400">{{ (costData.cpu_utilization_pct||0).toFixed(0) }}%</div>
          <div class="text-slate-400 text-sm mt-2">CPU 利用率</div>
        </div>
        <div class="glass rounded-2xl p-6 text-center">
          <div class="text-3xl font-bold text-purple-400">{{ (costData.mem_utilization_pct||0).toFixed(0) }}%</div>
          <div class="text-slate-400 text-sm mt-2">内存利用率</div>
        </div>
      </div>

      <!-- Namespace cost breakdown -->
      <div class="glass rounded-2xl p-6 mb-8" v-if="costData.namespaces && costData.namespaces.length">
        <h3 class="font-bold mb-4">📊 命名空间成本分布</h3>
        <div class="space-y-3">
          <div v-for="ns in costData.namespaces" :key="ns.namespace" class="flex items-center gap-4">
            <span class="w-32 text-sm truncate">{{ ns.namespace }}</span>
            <div class="flex-1 bg-slate-800 rounded-full h-4 overflow-hidden">
              <div class="h-full bg-vigil-500 rounded-full" :style="{width: ns.cost_pct+'%'}"></div>
            </div>
            <span class="w-20 text-right text-sm">${{ ns.monthly_cost.toFixed(1) }}</span>
            <span class="w-16 text-right text-xs text-slate-400">{{ ns.cost_pct.toFixed(1) }}%</span>
          </div>
        </div>
      </div>

      <!-- Suggestions -->
      <div class="glass rounded-2xl p-6" v-if="costData.suggestions && costData.suggestions.length">
        <h3 class="font-bold mb-4">💡 优化建议</h3>
        <div class="space-y-3">
          <div v-for="(s,i) in costData.suggestions" :key="i" class="p-4 rounded-xl bg-slate-800/50">
            <div class="flex items-center justify-between mb-2">
              <span class="font-medium">{{ s.title_zh || s.title }}</span>
              <span class="text-green-400 text-sm">可节省 ~{{ s.save_pct }}%</span>
            </div>
            <p class="text-sm text-slate-400">{{ s.description_zh || s.description }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Settings Tab -->
    <div v-if="activeTab==='settings'">
      <h2 class="text-xl font-bold mb-6">⚙️ 设置</h2>
      <div class="glass rounded-2xl p-6">
        <h3 class="font-bold mb-4">🤖 AI 模型配置</h3>
        <div class="space-y-3 text-sm">
          <div class="flex justify-between py-2 border-b border-slate-800">
            <span class="text-slate-400">当前 Provider</span>
            <span>{{ configData.ai_provider }}</span>
          </div>
          <div class="flex justify-between py-2 border-b border-slate-800">
            <span class="text-slate-400">语言</span>
            <span>{{ configData.language === 'zh' ? '中文' : 'English' }}</span>
          </div>
          <div class="flex justify-between py-2 border-b border-slate-800">
            <span class="text-slate-400">扫描间隔</span>
            <span>{{ configData.scan_interval_seconds }}s</span>
          </div>
          <div class="flex justify-between py-2">
            <span class="text-slate-400">AI 增强</span>
            <span>{{ configData.ai_enhanced ? '✅ 开启' : '❌ 关闭' }}</span>
          </div>
        </div>
        <p class="text-xs text-slate-500 mt-4">修改配置请编辑 kubevigil.yaml 文件并重启服务。</p>
      </div>
    </div>

  </main>

  <!-- Footer -->
  <footer class="text-center py-6 text-xs text-slate-600">
    KubeVigil · Predict · Prevent · Protect · <a href="https://github.com/XR-stb/kubevigil" target="_blank" class="text-vigil-500 hover:underline">GitHub</a>
  </footer>
</div>

<script>
const { createApp, ref, computed, onMounted } = Vue

createApp({
  setup() {
    const isDark = ref(true)
    const activeTab = ref('dashboard')
    const scanning = ref(false)
    const filterSeverity = ref('all')

    const clusterInfo = ref({})
    const findings = ref([])
    const healthData = ref({})
    const nsScores = ref([])
    const costData = ref({})
    const configData = ref({})
    const lastScanTime = ref(null)

    const tabs = [
      { id: 'dashboard', icon: '📊', label: '概览' },
      { id: 'diagnosis', icon: '🩺', label: '诊断' },
      { id: 'cost', icon: '💰', label: '成本' },
      { id: 'settings', icon: '⚙️', label: '设置' },
    ]

    const healthScore = computed(() => healthData.value?.score || 0)
    const healthGrade = computed(() => healthData.value?.grade || '-')
    const scoreColor = computed(() => {
      const s = healthScore.value
      if (s >= 70) return '#22c55e'
      if (s >= 50) return '#eab308'
      return '#ef4444'
    })
    const criticalCount = computed(() => findings.value.filter(f => f.severity === 'critical').length)
    const warningCount = computed(() => findings.value.filter(f => f.severity === 'warning').length)
    const monthlyCost = computed(() => (costData.value?.total_monthly_cost || 0).toFixed(1))
    const costSuggestions = computed(() => (costData.value?.suggestions || []).length)

    const filteredFindings = computed(() => {
      if (filterSeverity.value === 'all') return findings.value
      return findings.value.filter(f => f.severity === filterSeverity.value)
    })

    const lastScanAgo = computed(() => {
      if (!lastScanTime.value) return 'Never'
      const sec = Math.floor((Date.now() - new Date(lastScanTime.value).getTime()) / 1000)
      if (sec < 60) return sec + 's ago'
      if (sec < 3600) return Math.floor(sec/60) + 'm ago'
      return Math.floor(sec/3600) + 'h ago'
    })

    function severityIcon(s) {
      return s === 'critical' ? '🔴' : s === 'warning' ? '🟡' : '🔵'
    }

    function toggleTheme() {
      isDark.value = !isDark.value
      document.documentElement.classList.toggle('dark')
    }

    async function fetchData() {
      try {
        const [cluster, findingsRes, scores, nsScoresRes, costRes, configRes] = await Promise.all([
          fetch('/api/cluster').then(r => r.json()),
          fetch('/api/findings').then(r => r.json()),
          fetch('/api/scores').then(r => r.json()),
          fetch('/api/scores/namespaces').then(r => r.json()),
          fetch('/api/cost').then(r => r.json()),
          fetch('/api/config').then(r => r.json()),
        ])
        clusterInfo.value = cluster
        findings.value = findingsRes.findings || []
        lastScanTime.value = findingsRes.scanned_at
        healthData.value = scores || {}
        nsScores.value = nsScoresRes || []
        costData.value = costRes || {}
        configData.value = configRes || {}
      } catch (e) {
        console.error('Failed to fetch data:', e)
      }
    }

    async function triggerScan() {
      scanning.value = true
      try {
        await fetch('/api/scan', { method: 'POST' })
        setTimeout(() => { fetchData(); scanning.value = false }, 3000)
      } catch (e) { scanning.value = false }
    }

    onMounted(() => {
      fetchData()
      setInterval(fetchData, 30000) // refresh every 30s
    })

    return {
      isDark, activeTab, scanning, filterSeverity,
      tabs, clusterInfo, findings, healthData, nsScores, costData, configData,
      healthScore, healthGrade, scoreColor, criticalCount, warningCount,
      monthlyCost, costSuggestions, filteredFindings, lastScanAgo, lastScanTime,
      severityIcon, toggleTheme, fetchData, triggerScan
    }
  }
}).mount('#app')
</script>
</html>`
