<script setup>
import { ref, onMounted } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'
import { t } from '../i18n/index.js'

const interval = ref(30)
const dataRoot = ref('')
const networkEnabled = ref(true)
const bootstrap = ref('')
const saving = ref(false)

onMounted(async () => {
  try {
    const cfg = await request('/config')
    if (cfg.interval_minutes > 0) interval.value = cfg.interval_minutes
    dataRoot.value = cfg.data_root || ''
    networkEnabled.value = !!cfg.network_enabled
    bootstrap.value = (cfg.bootstrap || []).join('\n')
  } catch (e) {
    showToast(e.message || t('common.refreshFailed'))
  }
})

async function save() {
  saving.value = true
  try {
    await request('/settings', {
      method: 'POST',
      body: {
        interval_minutes: interval.value,
        data_root: dataRoot.value,
        network_enabled: networkEnabled.value
      }
    })
    showToast(t('settings.saved'))
  } catch (e) {
    showToast(e.message || t('common.refreshFailed'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="form-wrap">
    <div class="form-card">
      <div class="card-title">{{ t('settings.schedTitle') }}</div>
      <van-field
        v-model="interval"
        type="number"
        :label="t('settings.interval')"
        :placeholder="t('settings.intervalPh')"
      />
      <van-field v-model="dataRoot" :label="t('settings.dataRoot')" :placeholder="t('settings.dataRootPh')" />
    </div>

    <div class="form-card">
      <div class="card-title">{{ t('settings.netTitle') }}</div>
      <van-cell :title="t('settings.netEnable')" center>
        <template #default>
          <van-switch v-model="networkEnabled" size="24px" />
        </template>
      </van-cell>
      <van-cell :title="t('settings.bootstrap')">
        <template #label>
          <pre class="bootstrap">{{ bootstrap || t('settings.bootstrapEmpty') }}</pre>
        </template>
      </van-cell>
    </div>

    <div class="form-card">
      <van-button type="primary" block :loading="saving" @click="save">{{ t('settings.save') }}</van-button>
    </div>
  </div>
</template>

<style scoped>
.form-wrap { width: 100%; }
.form-card { margin-left: auto; margin-right: auto; }
.bootstrap {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-text-sub);
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
