<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  NConfigProvider,
  NMessageProvider,
  NCard,
  NButton,
  NInput,
  NLayout,
  NLayoutSider,
  NLayoutContent,
  NMenu,
  zhCN,
  dateZhCN
} from 'naive-ui'
import { getToken, setToken, clearToken, request } from './api.js'
import { useIsMobile } from './composables/useIsMobile.js'
import Dashboard from './pages/Dashboard.vue'
import Wizard from './pages/Wizard.vue'
import Settings from './pages/Settings.vue'
import Nodes from './pages/Nodes.vue'

const isMobile = useIsMobile()
const manualCollapsed = ref(false)
const siderCollapsed = computed(() => isMobile.value || manualCollapsed.value)

const token = ref(getToken())
const input = ref('')
const checking = ref(false)
const active = ref('dashboard')

const options = [
  { label: '仪表盘', key: 'dashboard' },
  { label: '向导', key: 'wizard' },
  { label: '设置', key: 'settings' },
  { label: '节点', key: 'nodes' }
]
const pages = { dashboard: Dashboard, wizard: Wizard, settings: Settings, nodes: Nodes }

function onUnauthorized() {
  token.value = ''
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
  <n-config-provider :locale="zhCN" :date-locale="dateZhCN">
    <n-message-provider>
      <n-card v-if="!token" title="SeedPilot 管理控制台" class="login-card">
        <p style="color: #999">请输入启动日志中打印的访问令牌</p>
        <n-input v-model:value="input" placeholder="访问令牌" @keyup.enter="enter" />
        <n-button
          type="primary"
          block
          :loading="checking"
          style="margin-top: 16px"
          @click="enter"
        >进入</n-button>
      </n-card>
      <n-layout v-else has-sider style="height: 100vh">
        <n-layout-sider
          bordered
          collapse-mode="width"
          :width="180"
          :collapsed-width="64"
          :collapsed="siderCollapsed"
          show-trigger
          @update:collapsed="(v) => (manualCollapsed = v)"
        >
          <div class="brand">
            <strong v-if="!siderCollapsed">SeedPilot</strong>
            <strong v-else>SP</strong>
            <n-button quaternary size="tiny" @click="logout">退出</n-button>
          </div>
          <n-menu
            :value="active"
            :options="options"
            :collapsed-width="64"
            :collapsed-icon-size="20"
            @update:value="
              (k) => {
                active = k
                if (isMobile) manualCollapsed = true
              }
            "
          />
        </n-layout-sider>
        <n-layout-content :content-style="isMobile ? 'padding: 12px' : 'padding: 20px'">
          <component :is="pages[active]" />
        </n-layout-content>
      </n-layout>
    </n-message-provider>
  </n-config-provider>
</template>

<style>
body {
  margin: 0;
  background: #f5f7fa;
}
.login-card {
  max-width: 380px;
  margin: 15vh auto 0;
}
.brand {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 16px 8px;
}
</style>
