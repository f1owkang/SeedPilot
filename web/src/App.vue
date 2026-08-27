<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { showToast } from 'vant'
import { getToken, clearToken } from './api.js'
import { useIsMobile } from './composables/useIsMobile.js'
import LoginPanel from './components/LoginPanel.vue'
import Dashboard from './pages/Dashboard.vue'
import Wizard from './pages/Wizard.vue'
import Settings from './pages/Settings.vue'
import Nodes from './pages/Nodes.vue'
import Torrents from './pages/Torrents.vue'

const isMobile = useIsMobile()
const token = ref(getToken())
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

function logout() {
  clearToken()
  token.value = ''
}
</script>

<template>
  <LoginPanel v-if="!token" @ok="token = getToken()" />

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
