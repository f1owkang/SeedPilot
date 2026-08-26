<script setup>
import { ref, onMounted } from 'vue'
import { request } from '../api.js'

const records = ref([])
const loading = ref(true)

function fmt(s) {
  return s ? new Date(s).toLocaleString() : '-'
}

function short(v) {
  return v ? v.slice(0, 12) + '…' : '-'
}

async function refresh() {
  try {
    const r = await request('/records')
    records.value = r.records || []
  } catch {
  } finally {
    loading.value = false
  }
}

onMounted(refresh)
</script>

<template>
  <div>
    <van-cell-group inset title="映射记录">
      <van-cell title="映射记录总数" :value="records.length" />
    </van-cell-group>

    <van-cell-group inset title="节点记录">
      <van-empty v-if="!loading && records.length === 0" description="暂无映射记录" />
      <van-skeleton v-if="loading" title :row="5" style="padding: 12px" />
      <van-cell
        v-for="r in records"
        :key="r.hash_a + r.hash_b"
        :title="r.title || '(无标题)'"
        :label="`${short(r.hash_a)} ↔ ${short(r.hash_b)}`"
      >
        <template #default>
          <span class="time">{{ fmt(r.first_seen) }}</span>
        </template>
      </van-cell>
    </van-cell-group>
  </div>
</template>

<style scoped>
.time {
  color: #c8c9cc;
  font-size: 12px;
}
</style>
