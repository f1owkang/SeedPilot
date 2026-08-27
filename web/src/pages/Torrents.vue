<script setup>
import { ref } from 'vue'
import { request } from '../api.js'
import { usePolling } from '../composables/usePolling.js'
import { t } from '../i18n/index.js'

const torrents = ref([])
const loading = ref(true)
const failed = ref(false)
const lastRefreshed = ref(null)

function fmtSize(n) {
  if (!n || n <= 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i++ }
  const digits = i === 0 || v >= 100 ? 0 : v >= 10 ? 1 : 2
  return `${v.toFixed(digits)} ${units[i]}`
}

function stateTag(s) {
  if (s === 'seeding') return 'success'
  if (s === 'downloading') return 'primary'
  if (s === 'paused') return 'warning'
  return 'default'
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
      <van-button size="small" plain @click="refresh">{{ t('common.refreshNow') }}</van-button>
    </div>
    <transition name="fade">
      <div v-if="failed" class="fail-tip">{{ t('common.refreshFailed') }}</div>
    </transition>
    <van-empty v-if="!loading && torrents.length === 0" :description="t('torrents.empty')" />
    <van-skeleton v-if="loading" title :row="5" style="padding:12px" />

    <!-- mobile cards -->
    <div class="sp-cards">
      <van-cell-group inset>
        <van-cell v-for="x in torrents" :key="x.info_hash" :title="x.name"
                  :label="`${x.downloader} · ${fmtSize(x.size)}`">
          <template #value><van-tag :type="stateTag(x.state)" size="medium">{{ x.state }}</van-tag></template>
        </van-cell>
      </van-cell-group>
    </div>

    <!-- desktop table -->
    <div class="sp-table" style="--cols: 1fr 220px 110px 100px">
      <div class="sp-table-head sp-grid">
        <span>{{ t('torrents.colName') }}</span><span>{{ t('torrents.colDownloader') }}</span>
        <span>{{ t('torrents.colSize') }}</span><span>{{ t('torrents.colState') }}</span>
      </div>
      <div v-for="x in torrents" :key="'d'+x.info_hash" class="sp-row sp-grid">
        <span class="cell-strong">{{ x.name }}</span>
        <span class="cell-sub">{{ x.downloader }}</span>
        <span>{{ fmtSize(x.size) }}</span>
        <span><van-tag :type="stateTag(x.state)" size="medium">{{ x.state }}</van-tag></span>
      </div>
    </div>

    <p class="tip">{{ t('torrents.tip') }}</p>
  </div>
</template>

<style scoped>
.toolbar { display:flex; justify-content:space-between; align-items:center; margin-bottom:10px; }
.toolbar-note { font-size:12px; color:var(--sp-text-sub); }
.fail-tip { text-align:center; font-size:12px; color:#ee0a24; background:#fdeced;
            border-radius:6px; padding:6px; margin-bottom:10px; }
.fade-enter-active,.fade-leave-active { transition:opacity .2s; }
.fade-enter-from,.fade-leave-to { opacity:0; }
.sp-grid { display:grid; grid-template-columns:var(--cols); gap:12px; }
.tip { color:var(--sp-text-sub); font-size:12px; text-align:center; margin-top:12px; }
</style>
