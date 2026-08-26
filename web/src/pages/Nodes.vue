<script setup>
import { ref, onMounted } from 'vue'
import { NCard, NGrid, NGridItem, NStatistic, NDataTable, NSpin, NEmpty } from 'naive-ui'
import { request } from '../api.js'
import { useIsMobile } from '../composables/useIsMobile.js'

const isMobile = useIsMobile()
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
    <n-card style="margin-bottom: 16px" :style="isMobile ? {} : { maxWidth: '360px' }">
      <n-statistic label="映射记录总数" :value="records.length" />
    </n-card>
    <n-card title="节点记录">
      <n-data-table
        v-if="!isMobile"
        :columns="columns"
        :data="records"
        :loading="loading"
        :bordered="false"
        size="small"
      />
      <n-spin v-else :show="loading">
        <n-grid cols="1" :y-gap="10">
          <n-grid-item v-for="r in records" :key="r.hash_a + r.hash_b">
            <n-card size="small" hoverable>
              <template #header>
                <span class="record-title">{{ r.title || '(无标题)' }}</span>
              </template>
              <div class="record-line"><span class="record-label">HashA</span>{{ short(r.hash_a) }}</div>
              <div class="record-line"><span class="record-label">HashB</span>{{ short(r.hash_b) }}</div>
              <div class="record-line"><span class="record-label">时间</span>{{ fmt(r.first_seen) }}</div>
            </n-card>
          </n-grid-item>
        </n-grid>
        <n-empty v-if="!loading && records.length === 0" description="暂无映射记录" />
      </n-spin>
    </n-card>
  </div>
</template>

<style scoped>
.record-title {
  font-weight: 600;
}
.record-line {
  display: flex;
  gap: 8px;
  margin-bottom: 4px;
}
.record-label {
  color: #999;
  flex-shrink: 0;
}
</style>
