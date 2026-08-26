<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'

const status = ref({ pushed: 0, failed: 0, skipped: 0, net_new: 0, net_total: 0, last_run: '' })
const results = ref([])
const running = ref(false)

const stats = [
  { key: 'pushed', label: '辅种成功', color: '#07c160' },
  { key: 'failed', label: '失败', color: '#ee0a24' },
  { key: 'skipped', label: '跳过', color: '#ff976a' },
  { key: 'net_new', label: '新匹配', color: '#1989fa' },
  { key: 'net_total', label: '节点总数', color: '#646566' }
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
  if (s === 'failed') return 'danger'
  return 'warning'
}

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
    showToast('已触发新一轮辅种')
    setTimeout(refresh, 2000)
  } catch (e) {
    showToast(e.message)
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
        <div class="stat-label">{{ s.label }}</div>
      </div>
    </div>

    <van-cell-group inset title="辅种操作">
      <van-cell title="上次运行" :value="fmt(status.last_run)" />
      <van-cell title="立即辅种" is-link>
        <template #default>
          <van-button type="primary" size="small" :loading="running" @click="run">执行</van-button>
        </template>
      </van-cell>
    </van-cell-group>

    <van-cell-group inset title="最近结果">
      <van-empty v-if="results.length === 0" description="暂无结果" />
      <van-cell
        v-for="r in results"
        :key="r.info_hash + r.created_at"
        :title="r.title"
        :label="`${fmtSize(r.size_bytes)} · ${fmt(r.created_at)}`"
      >
        <template #default>
          <van-tag :type="tagType(r.status)" size="medium">{{ r.status }}</van-tag>
        </template>
        <template #extra>
          <span v-if="r.message" class="msg">{{ r.message }}</span>
        </template>
      </van-cell>
    </van-cell-group>
  </div>
</template>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 10px;
  margin-bottom: 12px;
}
.stat-card {
  background: #fff;
  border-radius: 10px;
  padding: 14px 8px;
  text-align: center;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.05);
}
.stat-value {
  font-size: 22px;
  font-weight: 700;
}
.stat-label {
  font-size: 12px;
  color: #969799;
  margin-top: 4px;
}
.msg {
  color: #c8c9cc;
  font-size: 12px;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}
@media (max-width: 640px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
