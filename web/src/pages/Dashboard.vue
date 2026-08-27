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
const recent = ref([])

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
    recent.value = rows.slice(0, 5)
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

function badgeClass(s) {
  return s === 'pushed' ? 'b-ok' : s === 'failed' ? 'b-err' : s === 'matched' ? 'b-run' : 'b-warn'
}
function statusLabel(s) {
  return t(`dashboard.f_${s}`) || s
}
</script>

<template>
  <div>
    <div class="dash">
      <div class="dash-main">
        <div class="stat-grid">
          <div v-for="s in stats" :key="s.key" class="stat-card">
            <div class="stat-value" :style="{ color: s.color }">{{ status[s.key] }}</div>
            <div class="stat-label">{{ s.label() }}</div>
          </div>
        </div>

        <div class="sec-head">{{ t('dashboard.trendTitle') }}</div>
        <TrendChart :labels="trend.labels" :pushed="trend.pushed" :failed="trend.failed" />
      </div>

      <aside class="dash-side">
        <div class="sp-card op-card">
          <van-button type="primary" block :loading="running" @click="run">{{ t('dashboard.runBtn') }}</van-button>
          <div class="op-line">
            <span>{{ t('dashboard.lastRun') }}</span>
            <b>{{ fmt(status.last_run) }}</b>
          </div>
        </div>

        <div class="sp-card mini-card">
          <div class="mini-head">
            <span>{{ t('dashboard.recentMini') }}</span>
            <RouterLink :to="{ name: 'torrents' }" class="see-all">{{ t('common.viewAll') }}</RouterLink>
          </div>
          <div v-for="(r, i) in recent" :key="r.info_hash + r.created_at + i" class="mini-item">
            <div class="mini-row">
              <span class="mini-title">{{ r.title }}</span>
              <span class="sp-badge" :class="badgeClass(r.status)">{{ statusLabel(r.status) }}</span>
            </div>
            <div class="mini-time">{{ fmt(r.created_at) }}</div>
          </div>
        </div>
      </aside>
    </div>

    <div class="sec-head">{{ t('dashboard.recentTitle') }}</div>
    <ResultTable :counts="countsForTable" />
  </div>
</template>

<style scoped>
.dash { display: block; }
.stat-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 12px;
  margin-bottom: 16px;
}
.stat-card {
  background: var(--sp-card);
  border: 1px solid var(--sp-border);
  border-radius: var(--radius-card);
  padding: 14px 8px;
  text-align: center;
  box-shadow: var(--shadow-card);
}
.stat-value {
  font-size: 26px;
  font-weight: 700;
}
.stat-label {
  font-size: 12px;
  color: var(--sp-text-3);
  margin-top: 4px;
}
.sec-head {
  font-size: 13px;
  color: var(--sp-text-sub);
  margin: 0 4px 8px;
}
.op-card .op-line {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-top: 14px;
  font-size: 12px;
  color: var(--sp-text-3);
}
.op-line b { font-weight: 500; color: var(--sp-text-sub); }
.mini-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-text);
  margin-bottom: 10px;
}
.see-all { font-size: 12px; font-weight: 400; color: var(--sp-primary); text-decoration: none; }
.mini-item { padding: 7px 0; border-top: 1px solid var(--sp-border); }
.mini-row { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.mini-title { flex: 1; min-width: 0; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mini-time { margin-top: 3px; font-size: 11px; color: var(--sp-text-3); }
@media (max-width: 767px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
@media (min-width: 1024px) {
  .dash {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 320px;
    gap: 16px;
    align-items: start;
  }
}
</style>
