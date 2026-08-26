<script setup>
import { ref } from 'vue'
import { useMessage } from 'naive-ui'
import { NCard, NSteps, NStep, NButton, NSpace } from 'naive-ui'
import StepDownloader from '../components/StepDownloader.vue'
import StepSite from '../components/StepSite.vue'
import StepSchedule from '../components/StepSchedule.vue'
import { request } from '../api.js'

const message = useMessage()
const step = ref(1)
const saving = ref(false)

const dl = ref({ type: 'qbittorrent', url: '', username: '', password: '' })
const site = ref({
  name: '',
  base_url: '',
  cookie: '',
  search_path: '/torrents.php?search={title}',
  download_path: '/download.php?id={id}'
})
const cfg = ref({ interval_minutes: 30, data_root: '' })

async function complete() {
  saving.value = true
  try {
    await request('/wizard/complete', {
      method: 'POST',
      body: {
        downloader: { ...dl.value },
        sites: [{ ...site.value }],
        interval_minutes: cfg.value.interval_minutes,
        data_root: cfg.value.data_root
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
  <n-card title="初始化向导" style="max-width: 720px">
    <n-steps :current="step" size="small" style="margin-bottom: 24px">
      <n-step title="下载器" />
      <n-step title="站点" />
      <n-step title="调度" />
    </n-steps>

    <div v-show="step === 1">
      <step-downloader :dl="dl" />
      <n-space style="margin-top: 16px">
        <n-button type="primary" @click="step = 2">下一步</n-button>
      </n-space>
    </div>

    <div v-show="step === 2">
      <step-site :site="site" />
      <n-space style="margin-top: 16px">
        <n-button @click="step = 1">上一步</n-button>
        <n-button type="primary" @click="step = 3">下一步</n-button>
      </n-space>
    </div>

    <div v-show="step === 3">
      <step-schedule :cfg="cfg" />
      <n-space style="margin-top: 16px">
        <n-button @click="step = 2">上一步</n-button>
        <n-button type="primary" :loading="saving" @click="complete">完成</n-button>
      </n-space>
    </div>
  </n-card>
</template>
