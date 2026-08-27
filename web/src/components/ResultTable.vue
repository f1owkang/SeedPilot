<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { request, ApiError } from '../api.js'
import { t } from '../i18n/index.js'

const props = defineProps({
  counts: { type: Object, default: () => ({}) }
})

const FILTERS = ['', 'pushed', 'failed', 'skipped']
const filter = ref('')
const keyword = ref('')
const items = ref([])
const filteredTotal = ref(0)
const loadedOnce = ref(false)
const finished = ref(false)
const sentinel = ref(null)
let io = null
let busy = false
let seq = 0

function fmt(s) {
  return s ? new Date(s).toLocaleString() : '-'
}
function fmtSize(n) {
  if (!n || n <= 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i++ }
  const digits = i === 0 || v >= 100 ? 0 : v >= 10 ? 1 : 2
  return `${v.toFixed(digits)} ${units[i]}`
}
function badgeClass(s) {
  return s === 'pushed' ? 'b-ok' : s === 'failed' ? 'b-err' : s === 'matched' ? 'b-run' : 'b-warn'
}
function statusLabel(s) {
  return t(`dashboard.f_${s}`) || s
}
function allCount() {
  return (props.counts.pushed || 0) + (props.counts.failed || 0) + (props.counts.skipped || 0)
}
function badgeOf(key) {
  if (key === '') return allCount()
  return props.counts[key] ?? ''
}

async function load(reset) {
  if (!reset && (busy || finished.value)) return
  if (reset) seq++
  const mySeq = seq
  busy = true
  try {
    const params = new URLSearchParams({ limit: '50', offset: String(reset ? 0 : items.value.length) })
    if (filter.value) params.set('status', filter.value)
    const r = await request(`/results?${params}`)
    if (mySeq !== seq) return
    items.value = reset ? (r.results || []) : items.value.concat(r.results || [])
    filteredTotal.value = r.total || 0
    finished.value = !reset && items.value.length >= filteredTotal.value
    loadedOnce.value = true
  } catch (e) {
    if (!(e instanceof ApiError && e.kind === 'unauthorized')) loadedOnce.value = true
  } finally {
    busy = false
  }
}
function pick(key) {
  if (filter.value === key) return
  filter.value = key
  load(true)
}

const visible = () =>
  keyword.value.trim()
    ? items.value.filter(x => (x.title || '').toLowerCase().includes(keyword.value.trim().toLowerCase()))
    : items.value

onMounted(() => {
  io = new IntersectionObserver(es => {
    es.forEach(e => { if (e.isIntersecting && !finished.value && loadedOnce.value) load(false) })
  }, { rootMargin: '160px' })
  if (sentinel.value) io.observe(sentinel.value)
  load(true)
})
onUnmounted(() => io?.disconnect())
</script>

<template>
  <div>
    <div class="filters">
      <button v-for="key in FILTERS" :key="key" class="chip" :class="{ on: filter === key }" @click="pick(key)">
        {{ key === '' ? t('dashboard.fAll') : t(`dashboard.f_${key}`) }}
        <em v-if="badgeOf(key) !== ''">{{ badgeOf(key) }}</em>
      </button>
      <input v-model="keyword" class="kw" :placeholder="t('dashboard.kwPlaceholder')" />
    </div>
    <van-empty v-if="loadedOnce && visible().length === 0" :description="t('dashboard.emptyFiltered')" />

    <div class="sp-cards">
      <div v-for="(r, i) in visible()" :key="r.info_hash + r.created_at + i" class="sp-card mob-row">
        <div class="mob-head">
          <span class="cell-strong mob-title">{{ r.title }}</span>
          <span class="sp-badge" :class="badgeClass(r.status)">{{ statusLabel(r.status) }}</span>
        </div>
        <div class="mob-meta">{{ fmtSize(r.size_bytes) }} · {{ fmt(r.created_at) }}</div>
      </div>
    </div>

    <div class="sp-table" style="--cols: 1fr 90px 110px 170px 1fr">
      <div class="sp-table-head sp-grid">
        <span>{{ t('dashboard.colTitle') }}</span><span>{{ t('dashboard.colSize') }}</span>
        <span>{{ t('dashboard.colStatus') }}</span><span>{{ t('dashboard.colTime') }}</span>
        <span>{{ t('dashboard.colInfo') }}</span>
      </div>
      <div v-for="(r, i) in visible()" :key="'d' + r.info_hash + r.created_at + i" class="sp-row sp-grid">
        <span class="cell-strong">{{ r.title }}</span>
        <span>{{ fmtSize(r.size_bytes) }}</span>
        <span><span class="sp-badge" :class="badgeClass(r.status)">{{ statusLabel(r.status) }}</span></span>
        <span class="cell-sub">{{ fmt(r.created_at) }}</span>
        <span class="cell-sub msg">{{ r.message }}</span>
      </div>
    </div>
    <div ref="sentinel" class="sentinel"></div>
  </div>
</template>

<style scoped>
.filters { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; align-items: center; }
.chip {
  border: 1px solid var(--sp-border); background: var(--sp-card); color: var(--sp-text-sub);
  border-radius: 999px; padding: 4px 12px; font-size: 13px; cursor: pointer;
}
.chip.on { color: var(--sp-primary); border-color: var(--sp-primary); }
.chip em { font-style: normal; opacity: .7; margin-left: 2px; }
.kw {
  flex: 1; min-width: 140px; border: 1px solid var(--sp-border); border-radius: 8px;
  background: var(--sp-card); color: var(--sp-text); padding: 6px 10px; font-size: 13px; outline: none;
}
.msg { display: inline-block; max-width: 280px; }
.sentinel { height: 1px; }
.mob-row { margin: 0 12px 10px; }
.mob-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.mob-title { font-size: 14px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mob-meta { margin-top: 6px; font-size: 12px; color: var(--sp-text-3); }
.sp-grid { display: grid; grid-template-columns: var(--cols); gap: 12px; }
</style>
