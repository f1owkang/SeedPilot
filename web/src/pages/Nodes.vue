<script setup>
import { ref, onMounted } from 'vue'
import { request } from '../api.js'
import { t } from '../i18n/index.js'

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
    <van-cell-group inset>
      <van-cell :title="t('nodes.total')" :value="records.length" />
    </van-cell-group>

    <van-empty v-if="!loading && records.length === 0" :description="t('nodes.empty')" />
    <van-skeleton v-if="loading" title :row="5" style="padding:12px" />
    <div class="sp-cards">
      <van-cell-group inset>
        <van-cell v-for="r in records" :key="r.hash_a + r.hash_b" :title="r.title || t('nodes.noTitle')"
                  :label="`${short(r.hash_a)} ↔ ${short(r.hash_b)}`">
          <template #value><span class="time">{{ fmt(r.first_seen) }}</span></template>
        </van-cell>
      </van-cell-group>
    </div>
    <div class="sp-table" style="--cols: 1fr 150px 150px 170px">
      <div class="sp-table-head sp-grid">
        <span>{{ t('nodes.colTitle') }}</span><span>{{ t('nodes.colHashA') }}</span>
        <span>{{ t('nodes.colHashB') }}</span><span>{{ t('nodes.colFirstSeen') }}</span>
      </div>
      <div v-for="r in records" :key="'d'+r.hash_a+r.hash_b" class="sp-row sp-grid">
        <span class="cell-strong">{{ r.title || t('nodes.noTitle') }}</span>
        <span class="cell-sub mono">{{ short(r.hash_a) }}</span>
        <span class="cell-sub mono">{{ short(r.hash_b) }}</span>
        <span class="cell-sub">{{ fmt(r.first_seen) }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.time { color: var(--sp-text-sub); font-size: 12px; }
.mono { font-family: ui-monospace, monospace; }
.sp-grid { display: grid; grid-template-columns: var(--cols); gap: 12px; }
</style>
