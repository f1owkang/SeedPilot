<script setup>
import { ref, h, onMounted, onUnmounted } from 'vue'
import { useMessage } from 'naive-ui'
import {
  NGrid,
  NGridItem,
  NCard,
  NStatistic,
  NButton,
  NDataTable,
  NTag,
  NDescriptions,
  NDescriptionsItem
} from 'naive-ui'
import { request } from '../api.js'
import { useIsMobile } from '../composables/useIsMobile.js'

const isMobile = useIsMobile()

const message = useMessage()
const status = ref({ pushed: 0, failed: 0, skipped: 0, net_new: 0, net_total: 0, last_run: '' })
const results = ref([])
const running = ref(false)

const stats = [
  { key: 'pushed', label: '推送成功' },
  { key: 'failed', label: '失败' },
  { key: 'skipped', label: '跳过' },
  { key: 'net_new', label: '新增节点' },
  { key: 'net_total', label: '节点总数' }
]

function fmt(s) {
  return s ? new Date(s).toLocaleString() : '-'
}

function fmtSize(n) {
  if (!n || n <= 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  const digits = i === 0 || v >= 100 ? 0 : v >= 10 ? 1 : 2
  return `${v.toFixed(digits)} ${units[i]}`
}

function tagType(s) {
  if (s === 'pushed') return 'success'
  if (s === 'failed') return 'error'
  return 'warning'
}

function renderExpand(row) {
  const items = [
    { label: 'InfoHash', value: row.info_hash || '-' },
    { label: '匹配哈希', value: row.matched_hash || '-' },
    { label: '大小', value: fmtSize(row.size_bytes) },
    { label: '时间', value: fmt(row.created_at) },
    { label: '消息', value: row.message || '-' }
  ]
  return h(
    NDescriptions,
    { size: 'small', column: 1, bordered: true, style: 'margin: 8px 0' },
    {
      default: () =>
        items.map((it) =>
          h(NDescriptionsItem, { label: it.label }, { default: () => it.value })
        )
    }
  )
}

const columns = [
  { type: 'expand', renderExpand },
  { title: '标题', key: 'title', ellipsis: { tooltip: true } },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) =>
      h(NTag, { type: tagType(row.status), size: 'small', bordered: false }, { default: () => row.status })
  },
  { title: '消息', key: 'message', ellipsis: { tooltip: true } },
  { title: '时间', key: 'created_at', width: 180, render: (row) => fmt(row.created_at) }
]

async function refresh() {
  try {
    status.value = await request('/status')
    const r = await request('/results?limit=50')
    results.value = r.results || []
  } catch {}
}

let timer = null
onMounted(() => {
  refresh()
  timer = setInterval(refresh, 10000)
})
onUnmounted(() => clearInterval(timer))

async function run() {
  running.value = true
  try {
    await request('/run', { method: 'POST' })
    message.success('已触发新一轮辅种')
    setTimeout(refresh, 2000)
  } catch (e) {
    message.error(e.message)
  } finally {
    running.value = false
  }
}
</script>

<template>
  <div>
    <n-card title="最近概览" style="margin-bottom: 16px">
      <template #header-extra>
        <n-button type="primary" :loading="running" @click="run">立即辅种</n-button>
      </template>
      <n-grid cols="2 s:3 m:5" responsive="screen" :x-gap="12">
        <n-grid-item v-for="s in stats" :key="s.key">
          <n-statistic :label="s.label" :value="status[s.key]" />
        </n-grid-item>
      </n-grid>
      <p class="last-run">上次运行：{{ fmt(status.last_run) }}</p>
    </n-card>
    <n-card title="最近结果">
      <n-data-table
        v-if="!isMobile"
        :columns="columns"
        :data="results"
        :bordered="false"
        size="small"
      />
      <n-grid v-else cols="1" :y-gap="10">
        <n-grid-item v-for="r in results" :key="r.info_hash + r.created_at">
          <n-card size="small" hoverable>
            <template #header>
              <span class="result-title">{{ r.title }}</span>
            </template>
            <template #header-extra>
              <n-tag :type="tagType(r.status)" size="small" bordered="false">{{ r.status }}</n-tag>
            </template>
            <div class="result-line"><span class="result-label">大小</span>{{ fmtSize(r.size_bytes) }}</div>
            <div class="result-line"><span class="result-label">时间</span>{{ fmt(r.created_at) }}</div>
            <div v-if="r.message" class="result-message">{{ r.message }}</div>
          </n-card>
        </n-grid-item>
      </n-grid>
      <n-empty v-if="isMobile && results.length === 0" description="暂无结果" />
    </n-card>
  </div>
</template>

<style scoped>
.last-run {
  color: #999;
  margin: 12px 0 0;
}
.result-title {
  font-weight: 600;
}
.result-line {
  display: flex;
  gap: 8px;
  margin-bottom: 4px;
}
.result-label {
  color: #999;
  flex-shrink: 0;
}
.result-message {
  color: #666;
  word-break: break-all;
  margin-top: 4px;
}
</style>
