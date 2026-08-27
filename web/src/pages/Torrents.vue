<script setup>
import { ref, computed } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'
import { usePolling } from '../composables/usePolling.js'
import { t } from '../i18n/index.js'
import { fmtSize, copyText } from '../utils/format.js'
import { torrentTagType, torrentStatusLabel } from '../utils/status.js'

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

function toggle(hash) {
  expanded.value = expanded.value === hash ? '' : hash
}

async function copyHash(hash) {
  await copyText(hash)
  showToast({ message: t('common.copied'), position: 'bottom' })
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
        <van-search v-model="keyword" :placeholder="t('torrents.searchPh')" style="width: min(220px, 100%)" />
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
          <template #value><van-tag round :type="torrentTagType(x.state)" size="medium">{{ torrentStatusLabel(x.state, t) }}</van-tag></template>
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
          <span><van-tag round :type="torrentTagType(x.state)" size="medium">{{ torrentStatusLabel(x.state, t) }}</van-tag></span>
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
.fade-enter-active,.fade-leave-active { transition:opacity .2s; }
.fade-enter-from,.fade-leave-to { opacity:0; }
.expand-cell { text-align:right; }
.sp-detail {
  background: var(--sp-inset);
  border-top: 1px dashed var(--sp-border);
  padding: 10px 16px 12px;
}
.detail-line { display:flex; gap:12px; padding:3px 0; font-size:12px; }
.detail-k { flex:none; width:70px; color:var(--sp-text-3); }
.detail-v { color:var(--sp-text-sub); word-break:break-all; }
</style>
