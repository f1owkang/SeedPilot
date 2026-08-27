<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { request } from '../api.js'
import { t } from '../i18n/index.js'

const router = useRouter()
const step = ref(1)
const testing = ref(false)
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

async function testDownloader() {
  testing.value = true
  try {
    const r = await request('/wizard/test-downloader', { method: 'POST', body: { ...dl.value } })
    if (r.ok) showToast(t('wizard.okDownloader')(r.count))
    else showToast(r.detail || t('wizard.dlFail'))
  } catch (e) {
    showToast(e.message || t('common.refreshFailed'))
  } finally {
    testing.value = false
  }
}

async function testSite() {
  testing.value = true
  try {
    const r = await request('/wizard/test-site', { method: 'POST', body: { ...site.value } })
    if (r.ok) showToast(t('wizard.okSite')(r.count))
    else showToast(r.detail || t('wizard.siteFail'))
  } catch (e) {
    showToast(e.message || t('common.refreshFailed'))
  } finally {
    testing.value = false
  }
}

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
    showToast(t('wizard.done'))
    router.push('/dashboard')
  } catch (e) {
    showToast(e.message || t('common.refreshFailed'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="wizard">
    <van-steps :active="step - 1" class="steps">
      <van-step>{{ t('wizard.stepDownloader') }}</van-step>
      <van-step>{{ t('wizard.stepSite') }}</van-step>
      <van-step>{{ t('wizard.stepSched') }}</van-step>
    </van-steps>

    <van-cell-group v-if="step === 1" inset :title="t('wizard.dlTitle')">
      <van-field v-model="dl.type" readonly :label="t('wizard.dlType')">
        <template #input>
          <van-radio-group v-model="dl.type" direction="horizontal">
            <van-radio name="qbittorrent">qBittorrent</van-radio>
            <van-radio name="transmission">Transmission</van-radio>
          </van-radio-group>
        </template>
      </van-field>
      <van-field v-model="dl.url" :label="t('wizard.dlUrl')" placeholder="http://127.0.0.1:8080" />
      <van-field v-model="dl.username" :label="t('wizard.dlUser')" placeholder="admin" />
      <van-field v-model="dl.password" type="password" :label="t('wizard.dlPass')" :placeholder="t('wizard.dlPassPh')" />
      <van-cell :title="t('wizard.dlTest')">
        <template #default>
          <van-button size="small" :loading="testing" @click="testDownloader">{{ t('wizard.testBtn') }}</van-button>
        </template>
      </van-cell>
      <van-cell>
        <template #default>
          <van-button type="primary" block @click="step = 2">{{ t('wizard.next') }}</van-button>
        </template>
      </van-cell>
    </van-cell-group>

    <van-cell-group v-if="step === 2" inset :title="t('wizard.siteTitle')">
      <van-field v-model="site.name" :label="t('wizard.siteName')" :placeholder="t('wizard.siteNamePh')" />
      <van-field v-model="site.base_url" :label="t('wizard.siteUrl')" placeholder="https://xxx.org" />
      <van-field v-model="site.cookie" :label="t('wizard.cookie')" :placeholder="t('wizard.cookiePh')" />
      <van-field v-model="site.search_path" :label="t('wizard.searchPath')" placeholder="/torrents.php?search={title}" />
      <van-field v-model="site.download_path" :label="t('wizard.downloadPath')" placeholder="/download.php?id={id}" />
      <van-cell :title="t('wizard.siteTest')">
        <template #default>
          <van-button size="small" :loading="testing" @click="testSite">{{ t('wizard.testBtn') }}</van-button>
        </template>
      </van-cell>
      <van-cell>
        <template #default>
          <van-button block style="margin-bottom: 8px" @click="step = 1">{{ t('wizard.prev') }}</van-button>
          <van-button type="primary" block @click="step = 3">{{ t('wizard.next') }}</van-button>
        </template>
      </van-cell>
    </van-cell-group>

    <van-cell-group v-if="step === 3" inset :title="t('wizard.schedTitle')">
      <van-field v-model="cfg.interval_minutes" type="number" :label="t('settings.interval')" :placeholder="t('settings.intervalPh')" />
      <van-field v-model="cfg.data_root" :label="t('settings.dataRoot')" :placeholder="t('settings.dataRootPh')" />
      <van-cell>
        <template #default>
          <van-button block style="margin-bottom: 8px" @click="step = 2">{{ t('wizard.prev') }}</van-button>
          <van-button type="primary" block :loading="saving" @click="complete">{{ t('wizard.finish') }}</van-button>
        </template>
      </van-cell>
    </van-cell-group>
  </div>
</template>

<style scoped>
.wizard {
  max-width: 560px;
  margin: 0 auto;
}
.steps {
  margin-bottom: 16px;
}
</style>
