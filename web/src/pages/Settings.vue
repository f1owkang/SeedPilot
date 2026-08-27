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
  <div class="settings">
    <van-cell-group inset :title="t('settings.schedTitle')">
      <van-field
        v-model="interval"
        type="number"
        :label="t('settings.interval')"
        :placeholder="t('settings.intervalPh')"
      />
      <van-field v-model="dataRoot" :label="t('settings.dataRoot')" :placeholder="t('settings.dataRootPh')" />
    </van-cell-group>

    <van-cell-group inset :title="t('settings.netTitle')">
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
    </van-cell-group>

    <van-cell-group inset>
      <van-cell>
        <template #default>
          <van-button type="primary" block :loading="saving" @click="save">{{ t('settings.save') }}</van-button>
        </template>
      </van-cell>
    </van-cell-group>
  </div>
</template>

<style scoped>
.settings {
  max-width: 560px;
  margin: 0 auto;
}
.bootstrap {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--sp-text-sub);
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
