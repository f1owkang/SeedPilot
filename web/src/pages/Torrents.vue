<script setup>
import { ref, onMounted } from 'vue'
import { request } from '../api.js'

const torrents = ref([])
const loading = ref(true)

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

function stateType(s) {
  if (s === 'seeding') return 'success'
  if (s === 'downloading') return 'primary'
  if (s === 'paused') return 'warning'
  return 'default'
}

async function refresh() {
  try {
    const r = await request('/torrents')
    torrents.value = r.torrents || []
  } catch {
  } finally {
    loading.value = false
  }
}

onMounted(refresh)
</script>

<template>
  <div>
    <van-cell-group inset title="已绑定下载（实时）">
      <van-empty v-if="!loading && torrents.length === 0" description="未获取到种子" />
      <van-skeleton v-if="loading" title :row="5" style="padding: 12px" />
      <van-cell
        v-for="t in torrents"
        :key="t.info_hash"
        :title="t.name"
        :label="`${t.downloader} · ${fmtSize(t.size)}`"
      >
        <template #default>
          <van-tag :type="stateType(t.state)" size="medium">{{ t.state }}</van-tag>
        </template>
      </van-cell>
    </van-cell-group>
    <p class="tip">数据来自各下载器的实时状态，无法连接时对应下载器条目会被跳过。</p>
  </div>
</template>

<style scoped>
.tip {
  color: #c8c9cc;
  font-size: 12px;
  text-align: center;
  margin-top: 12px;
}
</style>
