<script setup>
import { ref, onMounted } from 'vue'
import { NCard, NGrid, NGridItem, NStatistic, NDataTable } from 'naive-ui'
import { request } from '../api.js'

const records = ref([])
const loading = ref(true)

function fmt(s) {
  return s ? new Date(s).toLocaleString() : '-'
}

function short(v) {
  return v ? v.slice(0, 12) + '…' : '-'
}

const columns = [
  { title: '标题', key: 'title', ellipsis: { tooltip: true } },
  { title: 'HashA', key: 'hash_a', width: 150, render: (row) => short(row.hash_a) },
  { title: 'HashB', key: 'hash_b', width: 150, render: (row) => short(row.hash_b) },
  { title: '时间', key: 'first_seen', width: 180, render: (row) => fmt(row.first_seen) }
]

onMounted(async () => {
  try {
    const r = await request('/records')
    records.value = r.records || []
  } catch {} finally {
    loading.value = false
  }
})
</script>

<template>
  <div>
    <n-card style="margin-bottom: 16px; max-width: 360px">
      <n-statistic label="映射记录总数" :value="records.length" />
    </n-card>
    <n-card title="节点记录">
      <n-data-table
        :columns="columns"
        :data="records"
        :loading="loading"
        :bordered="false"
        size="small"
      />
    </n-card>
  </div>
</template>
