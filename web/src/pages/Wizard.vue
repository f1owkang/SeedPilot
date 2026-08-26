<script setup>
import { ref } from 'vue'
import { showToast } from 'vant'
import { request } from '../api.js'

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
    if (r.ok) showToast(`连接成功，检测到 ${r.count} 个种子`)
    else showToast(r.detail || '连接失败')
  } catch (e) {
    showToast(e.message)
  } finally {
    testing.value = false
  }
}

async function testSite() {
  testing.value = true
  try {
    const r = await request('/wizard/test-site', { method: 'POST', body: { ...site.value } })
    if (r.ok) showToast(`站点可用，检索到 ${r.count} 条结果`)
    else showToast(r.detail || '站点不可用')
  } catch (e) {
    showToast(e.message)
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
    showToast('配置已保存')
  } catch (e) {
    showToast(e.message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="wizard">
    <van-steps :active="step - 1" class="steps">
      <van-step>下载器</van-step>
      <van-step>站点</van-step>
      <van-step>调度</van-step>
    </van-steps>

    <van-cell-group v-if="step === 1" inset title="连接下载器">
      <van-field v-model="dl.type" readonly label="类型">
        <template #input>
          <van-radio-group v-model="dl.type" direction="horizontal">
            <van-radio name="qbittorrent">qBittorrent</van-radio>
            <van-radio name="transmission">Transmission</van-radio>
          </van-radio-group>
        </template>
      </van-field>
      <van-field v-model="dl.url" label="地址" placeholder="http://127.0.0.1:8080" />
      <van-field v-model="dl.username" label="用户名" placeholder="admin" />
      <van-field v-model="dl.password" type="password" label="密码" placeholder="留空表示无密码" />
      <van-cell title="测试连接">
        <template #default>
          <van-button size="small" :loading="testing" @click="testDownloader">测试</van-button>
        </template>
      </van-cell>
      <van-cell>
        <template #default>
          <van-button type="primary" block @click="step = 2">下一步</van-button>
        </template>
      </van-cell>
    </van-cell-group>

    <van-cell-group v-if="step === 2" inset title="绑定站点">
      <van-field v-model="site.name" label="站点名" placeholder="如 mysite" />
      <van-field v-model="site.base_url" label="地址" placeholder="https://xxx.org" />
      <van-field v-model="site.cookie" label="Cookie" placeholder="粘贴站点 Cookie（可留空）" />
      <van-field v-model="site.search_path" label="搜索路径" placeholder="/torrents.php?search={title}" />
      <van-field v-model="site.download_path" label="下载路径" placeholder="/download.php?id={id}" />
      <van-cell title="测试站点">
        <template #default>
          <van-button size="small" :loading="testing" @click="testSite">测试</van-button>
        </template>
      </van-cell>
      <van-cell>
        <template #default>
          <van-button block style="margin-bottom: 8px" @click="step = 1">上一步</van-button>
          <van-button type="primary" block @click="step = 3">下一步</van-button>
        </template>
      </van-cell>
    </van-cell-group>

    <van-cell-group v-if="step === 3" inset title="调度设置">
      <van-field v-model="cfg.interval_minutes" type="number" label="辅种间隔(分钟)" placeholder="默认 360" />
      <van-field v-model="cfg.data_root" label="数据目录" placeholder="留空使用下载器默认" />
      <van-cell>
        <template #default>
          <van-button block style="margin-bottom: 8px" @click="step = 2">上一步</van-button>
          <van-button type="primary" block :loading="saving" @click="complete">完成</van-button>
        </template>
      </van-cell>
    </van-cell-group>
  </div>
</template>

<style scoped>
.wizard {
  max-width: 720px;
  margin: 0 auto;
}
.steps {
  margin-bottom: 16px;
}
</style>
