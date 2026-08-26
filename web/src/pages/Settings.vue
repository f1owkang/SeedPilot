<script setup>
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NCard, NForm, NFormItem, NInput, NInputNumber, NSwitch, NButton } from 'naive-ui'
import { request } from '../api.js'

const message = useMessage()
const interval = ref(30)
const dataRoot = ref('')
const networkEnabled = ref(true)
const bootstrap = ref('')
const saving = ref(false)

async function save() {
  saving.value = true
  try {
    await request('/wizard/complete', {
      method: 'POST',
      body: {
        downloader: {},
        sites: [],
        interval_minutes: interval.value,
        data_root: dataRoot.value,
        network: { enabled: networkEnabled.value }
      }
    })
    message.success('配置已保存')
  } catch (e) {
    message.error(e.message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <n-card title="设置" style="max-width: 640px">
    <n-form label-placement="left" label-width="130">
      <n-form-item label="辅种间隔(分)">
        <n-input-number v-model:value="interval" :min="1" style="width: 180px" />
      </n-form-item>
      <n-form-item label="数据目录">
        <n-input v-model:value="dataRoot" placeholder="/data 或 D:\seedpilot" />
      </n-form-item>
      <n-form-item label="网络探测">
        <n-switch v-model:value="networkEnabled" />
      </n-form-item>
      <n-form-item label="引导地址">
        <n-input
          :value="bootstrap"
          type="textarea"
          disabled
          placeholder="节点引导地址（只读展示）"
        />
      </n-form-item>
    </n-form>
    <n-button type="primary" :loading="saving" @click="save">保存</n-button>
  </n-card>
</template>
