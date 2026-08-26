<script setup>
import { ref, onMounted } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'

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
    showToast(e.message)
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
    showToast('设置已保存')
  } catch (e) {
    showToast(e.message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="settings">
    <van-cell-group inset title="调度与存储">
      <van-field
        v-model="interval"
        type="number"
        label="辅种间隔(分钟)"
        placeholder="默认 360"
      />
      <van-field v-model="dataRoot" label="数据目录" placeholder="留空使用下载器默认" />
    </van-cell-group>

    <van-cell-group inset title="网络">
      <van-cell title="启用去中心化匹配" center>
        <template #default>
          <van-switch v-model="networkEnabled" size="24px" />
        </template>
      </van-cell>
      <van-cell title="引导节点（只读）">
        <template #label>
          <pre class="bootstrap">{{ bootstrap || '（未配置）' }}</pre>
        </template>
      </van-cell>
    </van-cell-group>

    <van-cell-group inset>
      <van-cell>
        <template #default>
          <van-button type="primary" block :loading="saving" @click="save">保存设置</van-button>
        </template>
      </van-cell>
    </van-cell-group>
  </div>
</template>

<style scoped>
.settings {
  max-width: 720px;
  margin: 0 auto;
}
.bootstrap {
  margin: 4px 0 0;
  font-size: 12px;
  color: #969799;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
