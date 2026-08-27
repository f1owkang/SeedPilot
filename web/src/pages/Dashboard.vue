<script setup>
import { ref, reactive, computed } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'
import { usePolling } from '../composables/usePolling.js'
import ResultTable from '../components/ResultTable.vue'
import TrendChart from '../components/TrendChart.vue'
import { t } from '../i18n/index.js'

const DAYS = 14
const status = ref({})
const running = ref(false)
const trend = reactive({ labels: [], pushed: [], failed: [] })

const stats = [
  { key: 'pushed', label: () => t('dashboard.st_pushed'), color: 'var(--sp-success)' },
  { key: 'failed', label: () => t('dashboard.st_failed'), color: 'var(--sp-danger)' },
  { key: 'skipped', label: () => t('dashboard.st_skipped'), color: 'var(--sp-warning)' },
  { key: 'net_new', label: () => t('dashboard.st_netNew'), color: 'var(--sp-primary)' },
  { key: 'net_total', label: () => t('dashboard.st_netTotal'), color: 'var(--sp-text-sub)' }
]

const countsForTable = computed(() => ({
  pushed: status.value.pushed,
  failed: status.value.failed,
  skipped: status.value.skipped
}))

function fmt(s) {
  return s ? new Date(s).toLocaleString() : '-'
}

async function buildTrend() {
  try {
    const r = await request('/results?limit=200&offset=0')
    const rows = r.results || []
    const buckets = new Map()
    for (let i = DAYS - 1; i >= 0; i--) {
      const d = new Date()
      d.setDate(d.getDate() - i)
      buckets.set(d.toISOString().slice(0, 10), { p: 0, f: 0 })
    }
    rows.forEach(row => {
      const b = buckets.get(String(row.created_at || '').slice(0, 10))
      if (!b) return
      if (row.status === 'pushed') b.p++
      else if (row.status === 'failed') b.f++
    })
    const labels = [...buckets.keys()].map(k => k.slice(5))
    const pushed = [...buckets.values()].map(b => b.p)
    const failed = [...buckets.values()].map(b => b.f)
    if (labels.join('|') !== trend.labels.join('|') ||
        pushed.join(',') !== trend.pushed.join(',') ||
        failed.join(',') !== trend.failed.join(',')) {
      trend.labels = labels
      trend.pushed = pushed
      trend.failed = failed
    }
  } catch {}
}

async function refresh() {
  try {
    status.value = await request('/status')
  } catch {}
  buildTrend()
}

usePolling(refresh, 10000)
refresh()

async function run() {
  running.value = true
  try {
    await request('/run', { method: 'POST' })
    showToast(t('dashboard.runQueued'))
    setTimeout(refresh, 2000)
  } catch (e) {
    showToast(e.message || t('common.refreshFailed'))
  } finally {
    running.value = false
  }
}
</script>

<template>
  <div>
    <div class="stat-grid">
      <div v-for="s in stats" :key="s.key" class="stat-card">
        <div class="stat-value" :style="{ color: s.color }">{{ status[s.key] }}</div>
        <div class="stat-label">{{ s.label() }}</div>
      </div>
    </div>

    <div class="sec-head">{{ t('dashboard.trendTitle') }}</div>
    <TrendChart :labels="trend.labels" :pushed="trend.pushed" :failed="trend.failed" />

    <van-cell-group inset :title="t('dashboard.opTitle')">
      <van-cell :title="t('dashboard.lastRun')" :value="fmt(status.last_run)" />
      <van-cell :title="t('dashboard.runNow')" is-link>
        <template #default>
          <van-button type="primary" size="small" :loading="running" @click="run">{{ t('dashboard.runBtn') }}</van-button>
        </template>
      </van-cell>
    </van-cell-group>

    <div class="sec-head">{{ t('dashboard.recentTitle') }}</div>
    <ResultTable :counts="countsForTable" />
  </div>
</template>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 10px;
  margin-bottom: 14px;
}
.stat-card {
  background: var(--sp-card);
  border-radius: 12px;
  padding: 14px 8px;
  text-align: center;
  box-shadow: var(--shadow-card);
}
.stat-value {
  font-size: 22px;
  font-weight: 700;
}
.stat-label {
  font-size: 12px;
  color: var(--sp-text-sub);
  margin-top: 4px;
}
.sec-head {
  font-size: 13px;
  color: var(--sp-text-sub);
  margin: 0 4px 8px;
}
@media (max-width: 767px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
