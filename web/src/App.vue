<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { showToast } from 'vant'
import { getToken, setToken, clearToken, request } from './api.js'
import { useIsMobile } from './composables/useIsMobile.js'
import Dashboard from './pages/Dashboard.vue'
import Wizard from './pages/Wizard.vue'
import Settings from './pages/Settings.vue'
import Nodes from './pages/Nodes.vue'
import Torrents from './pages/Torrents.vue'

const isMobile = useIsMobile()
const token = ref(getToken())
const input = ref('')
const checking = ref(false)
const active = ref('dashboard')

const pages = { dashboard: Dashboard, wizard: Wizard, torrents: Torrents, settings: Settings, nodes: Nodes }
const tabs = [
  { label: '仪表盘', key: 'dashboard', icon: 'wap-home-o' },
  { label: '向导', key: 'wizard', icon: 'guide-o' },
  { label: '下载器', key: 'torrents', icon: 'down' },
  { label: '设置', key: 'settings', icon: 'setting-o' },
  { label: '节点', key: 'nodes', icon: 'cluster-o' }
]

function onUnauthorized() {
  token.value = ''
  showToast('令牌失效，请重新登录')
}
onMounted(() => window.addEventListener('sp-unauthorized', onUnauthorized))
onUnmounted(() => window.removeEventListener('sp-unauthorized', onUnauthorized))

async function enter() {
  const t = input.value.trim()
  if (!t || checking.value) return
  checking.value = true
  setToken(t)
  try {
    await request('/status')
    token.value = t
    input.value = ''
  } catch {
    clearToken()
    showToast('令牌无效')
  } finally {
    checking.value = false
  }
}

function logout() {
  clearToken()
  token.value = ''
}
</script>

<template>
  <div v-if="!token" class="login-wrap">
    <div class="login-card">
      <h1 class="login-title">SeedPilot</h1>
      <p class="login-hint">请输入启动日志中打印的访问令牌</p>
      <van-field v-model="input" placeholder="访问令牌" @keyup.enter="enter" />
      <van-button type="primary" block :loading="checking" style="margin-top: 16px" @click="enter">
        登录
      </van-button>
    </div>
  </div>

  <div v-else class="app">
    <van-nav-bar :title="isMobile ? '' : 'SeedPilot'" fixed placeholder>
      <template #right>
        <span class="logout-btn" @click="logout">退出</span>
      </template>
    </van-nav-bar>

    <div class="page-body">
      <component :is="pages[active]" />
    </div>

    <van-tabbar v-model="active" fixed>
      <van-tabbar-item v-for="t in tabs" :key="t.key" :name="t.key" :icon="t.icon">
        {{ t.label }}
      </van-tabbar-item>
    </van-tabbar>
  </div>
</template>

<style>
body {
  margin: 0;
  background: #f7f8fa;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif;
}
.login-wrap {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(160deg, #1989fa 0%, #07c160 100%);
}
.login-card {
  width: 320px;
  max-width: 88vw;
  background: #fff;
  border-radius: 12px;
  padding: 28px 20px 24px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.15);
}
.login-title {
  margin: 0 0 4px;
  text-align: center;
  color: #323233;
}
.login-hint {
  margin: 0 0 16px;
  text-align: center;
  color: #969799;
  font-size: 13px;
}
.page-body {
  padding: 12px;
  max-width: 1100px;
  margin: 0 auto;
  width: 100%;
  box-sizing: border-box;
  padding-bottom: 60px;
}
.logout-btn {
  color: #969799;
  font-size: 14px;
}
</style>
