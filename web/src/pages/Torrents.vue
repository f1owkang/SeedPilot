<script setup>
import { ref, computed } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'
import { usePolling } from '../composables/usePolling.js'
import { t } from '../i18n/index.js'

const torrents = ref([])
const loading = ref(true)
const failed = ref(false)
const lastRefreshed = ref(null)
const keyword = ref('')
const expanded = ref('')

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return torrents.value
  return torrents.value.filter(x =>
    x.name?.toLowerCase().includes(kw) || x.info_hash?.toLowerCase().includes(kw))
})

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
  if (s === 'seeding') return 'b-ok'
  if (s === 'downloading') return 'b-run'
  if (s === 'paused') return 'b-warn'
  return 'b-mute'
}

function stateLabel(s) {
  const key = `torrents.st_${s}`
  const v = t(key)
  return v === key ? s : v
}

function toggle(hash) {
  expanded.value = expanded.value === hash ? '' : hash
}

async function copyHash(hash) {
  try {
    await navigator.clipboard.writeText(hash)
    showToast({ message: t('common.copied'), position: 'bottom' })
  } catch {}
}

async function refresh() {
  try {
    const r = await request('/torrents')
    torrents.value = r.torrents || []
    failed.value = false
    lastRefreshed.value = new Date().toLocaleTimeString()
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

usePolling(refresh, 10000)
refresh()
</script>

<template>
  <div>
    <div class="toolbar">
      <span class="toolbar-note">
        {{ lastRefreshed ? `${t('torrents.updated')} ${lastRefreshed}` : '' }}
      </span>
      <div class="toolbar-ops">
        <input v-model="keyword" class="kw" :placeholder="t('torrents.searchPh')" />
        <van-button size="small" plain @click="refresh">{{ t('common.refreshNow') }}</van-button>
      </div>
    </div>
    <transition name="fade">
      <div v-if="failed" class="fail-tip">{{ t('common.refreshFailed') }}</div>
    </transition>
    <van-empty v-if="!loading && torrents.length === 0" :description="t('torrents.empty')" />
    <van-skeleton v-if="loading" title :row="5" style="padding:12px" />

    <!-- mobile cards -->
    <div class="sp-cards">
      <van-cell-group inset>
        <van-cell v-for="x in filtered" :key="x.info_hash" :title="x.name"
                  :label="`${x.downloader} · ${fmtSize(x.size)}`">
          <template #value><span class="sp-badge" :class="badgeClass(x.state)">{{ stateLabel(x.state) }}</span></template>
        </van-cell>
      </van-cell-group>
    </div>

    <!-- desktop table -->
    <div class="sp-table" style="--cols: minmax(0,1fr) 240px 140px 100px 110px 80px">
      <div class="sp-table-head sp-grid">
        <span>{{ t('torrents.colName') }}</span><span>{{ t('torrents.colHash') }}</span>
        <span>{{ t('torrents.colDownloader') }}</span><span>{{ t('torrents.colSize') }}</span>
        <span>{{ t('torrents.colState') }}</span><span></span>
      </div>
      <template v-for="x in filtered" :key="'d'+x.info_hash">
        <div class="sp-row sp-grid">
          <span class="cell-strong" :title="x.name">{{ x.name }}</span>
          <span class="hash-cell">
            <span class="cell-sub mono hash-text">{{ x.info_hash }}</span>
            <span class="row-ops"><van-icon name="copy-o" class="op-icon" @click.stop="copyHash(x.info_hash)" /></span>
          </span>
          <span class="cell-sub">{{ x.downloader }}</span>
          <span>{{ fmtSize(x.size) }}</span>
          <span><span class="sp-badge" :class="badgeClass(x.state)">{{ stateLabel(x.state) }}</span></span>
          <span class="row-ops expand-cell">
            <van-icon :name="expanded === x.info_hash ? 'arrow-up' : 'arrow-down'"
                      class="op-icon" @click.stop="toggle(x.info_hash)" />
          </span>
        </div>
        <div v-if="expanded === x.info_hash" class="sp-detail">
          <div class="detail-line"><span class="detail-k">Hash</span><span class="mono detail-v">{{ x.info_hash }}</span></div>
          <div class="detail-line"><span class="detail-k">{{ t('torrents.colDownloader') }}</span><span class="detail-v">{{ x.downloader }}</span></div>
          <div class="detail-line"><span class="detail-k">{{ t('torrents.colSize') }}</span><span class="detail-v">{{ fmtSize(x.size) }} ({{ x.size }} B)</span></div>
        </div>
      </template>
    </div>

    <p class="tip">{{ t('torrents.tip') }}</p>
  </div>
</template>

<style scoped>
.toolbar { display:flex; justify-content:space-between; align-items:center; margin-bottom:10px; gap: 10px; }
.toolbar-note { font-size:12px; color:var(--sp-text-sub); }
.toolbar-ops { display:flex; align-items:center; gap:8px; }
.kw {
  width: 200px; border: 1px solid var(--sp-border); border-radius: var(--radius-btn);
  background: var(--sp-card); color: var(--sp-text); padding: 6px 10px; font-size: 13px; outline: none;
}
.kw:focus { border-color: var(--sp-primary); }
.fail-tip { text-align:center; font-size:12px; color:#dc2626; background:#fef2f2;
            border-radius:6px; padding:6px; margin-bottom:10px; }
.fade-enter-active,.fade-leave-active { transition:opacity .2s; }
.fade-enter-from,.fade-leave-to { opacity:0; }
.sp-grid { display:grid; grid-template-columns:var(--cols); gap:12px; }
.hash-cell { display:flex; align-items:center; gap:4px; min-width:0; }
.hash-text { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.op-icon { cursor:pointer; color:var(--sp-text-3); }
.op-icon:hover { color:var(--sp-primary); }
.expand-cell { text-align:right; }
.sp-detail {
  background: var(--sp-inset);
  border-top: 1px dashed var(--sp-border);
  padding: 10px 16px 12px;
}
.detail-line { display:flex; gap:12px; padding:3px 0; font-size:12px; }
.detail-k { flex:none; width:70px; color:var(--sp-text-3); }
.detail-v { color:var(--sp-text-sub); word-break:break-all; }
.tip { color:var(--sp-text-sub); font-size:12px; text-align:center; margin-top:12px; }
@media (max-width: 767px) {
  .kw { display: none; }
}
</style>
