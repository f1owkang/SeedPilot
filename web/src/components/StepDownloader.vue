<script setup>
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NForm, NFormItem, NInput, NSelect, NButton, NAlert } from 'naive-ui'
import { request } from '../api.js'

const props = defineProps({ dl: { type: Object, required: true } })
const message = useMessage()
const testing = ref(false)
const result = ref(null)

const typeOptions = [
  { label: 'qBittorrent', value: 'qbittorrent' },
  { label: 'Transmission', value: 'transmission' }
]

async function test() {
  testing.value = true
  result.value = null
  try {
    result.value = await request('/wizard/test-downloader', {
      method: 'POST',
      body: { ...props.dl }
    })
  } catch (e) {
    message.error(e.message)
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <div>
    <n-form label-placement="left" label-width="110">
      <n-form-item label="类型">
        <n-select v-model:value="dl.type" :options="typeOptions" />
      </n-form-item>
      <n-form-item label="地址">
        <n-input v-model:value="dl.url" placeholder="http://127.0.0.1:8080" />
      </n-form-item>
      <n-form-item label="用户名">
        <n-input v-model:value="dl.username" placeholder="可选" />
      </n-form-item>
      <n-form-item label="密码">
        <n-input
          v-model:value="dl.password"
          type="password"
          show-password-on="click"
          placeholder="可选"
        />
      </n-form-item>
    </n-form>
    <n-alert v-if="result" :type="result.ok ? 'success' : 'error'" style="margin-bottom: 12px">
      {{ result.ok ? `连接成功，发现 ${result.count} 个种子` : `连接失败：${result.detail}` }}
    </n-alert>
    <n-button :loading="testing" @click="test">测试连接</n-button>
  </div>
</template>
