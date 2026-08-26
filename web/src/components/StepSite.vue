<script setup>
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NForm, NFormItem, NInput, NButton, NAlert } from 'naive-ui'
import { request } from '../api.js'

const props = defineProps({ site: { type: Object, required: true } })
const message = useMessage()
const testing = ref(false)
const result = ref(null)

async function test() {
  testing.value = true
  result.value = null
  try {
    result.value = await request('/wizard/test-site', {
      method: 'POST',
      body: { ...props.site }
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
      <n-form-item label="站点名称">
        <n-input v-model:value="site.name" placeholder="如 hdsky" />
      </n-form-item>
      <n-form-item label="Base URL">
        <n-input v-model:value="site.base_url" placeholder="https://example.org" />
      </n-form-item>
      <n-form-item label="Cookie">
        <n-input v-model:value="site.cookie" type="textarea" :rows="3" placeholder="粘贴登录 Cookie" />
      </n-form-item>
      <n-form-item label="搜索路径">
        <n-input v-model:value="site.search_path" />
      </n-form-item>
      <n-form-item label="下载路径">
        <n-input v-model:value="site.download_path" />
      </n-form-item>
    </n-form>
    <n-alert v-if="result" :type="result.ok ? 'success' : 'error'" style="margin-bottom: 12px">
      {{ result.ok ? `测试成功，命中 ${result.count} 条` : `测试失败：${result.detail}` }}
    </n-alert>
    <n-button :loading="testing" @click="test">测试站点</n-button>
  </div>
</template>
