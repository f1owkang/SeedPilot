<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { showToast } from 'vant'
import { getToken, clearToken } from './api.js'
import { t } from './i18n/index.js'
import LoginPanel from './components/LoginPanel.vue'
import ThemeToggle from './components/ThemeToggle.vue'

const route = useRoute()
const token = ref(getToken())
const appVersion = __APP_VERSION__

const navGroups = [
  {
    title: () => t('nav.groupOverview'),
    items: [
      { name: 'dashboard', vanIcon: 'wap-home-o', label: () => t('nav.dashboard') },
      { name: 'wizard', vanIcon: 'guide-o', label: () => t('nav.wizard') }
    ]
  },
  {
    title: () => t('nav.groupManage'),
    items: [
      { name: 'torrents', vanIcon: 'down', label: () => t('nav.torrents') },
      { name: 'settings', vanIcon: 'setting-o', label: () => t('nav.settings') },
      { name: 'nodes', vanIcon: 'cluster-o', label: () => t('nav.nodes') }
    ]
  }
]

const tabs = navGroups.flatMap(g => g.items)

const pageTitle = () => tabs.find(x => x.name === route.name)?.label() || ''

function onUnauthorized() {
  token.value = ''
  showToast(t('login.errUnauthorized'))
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

  <div v-else class="app-shell">
    <aside class="sidebar">
      <div class="brand">
        <span class="logo-tile" style="width:26px;height:26px;font-size:15px;border-radius:7px">🌱</span>
        <span>SeedPilot</span>
      </div>
      <nav class="nav-list">
        <template v-for="group in navGroups" :key="group.title()">
          <div class="nav-group-title">{{ group.title() }}</div>
          <RouterLink v-for="tab in group.items" :key="tab.name" :to="{ name: tab.name }"
                      class="nav-item" :class="{ actived: route.name === tab.name }">
            <van-icon class="nav-icon" :name="tab.vanIcon" />
            <span>{{ tab.label() }}</span>
          </RouterLink>
        </template>
      </nav>
      <div class="side-foot">
        <ThemeToggle />
        <span style="flex:1"></span>
        <span class="logout-btn" @click="logout">{{ t('common.logout') }}</span>
      </div>
      <div class="side-version">v{{ appVersion }}</div>
    </aside>

    <header class="mob-topbar">
      <span class="brand-sm">SeedPilot</span>
      <span style="flex:1"></span>
      <ThemeToggle />
      <span class="logout-btn" @click="logout">{{ t('common.logout') }}</span>
    </header>

    <div class="content">
      <h1 class="page-head">{{ pageTitle() }}</h1>
      <RouterView />
    </div>

    <van-tabbar route class="tabbar-mob">
      <van-tabbar-item v-for="tab in tabs" :key="tab.name" :to="{ name: tab.name }" :icon="tab.vanIcon">
        {{ tab.label() }}
      </van-tabbar-item>
    </van-tabbar>
  </div>
</template>

<style>
.app-shell { display: flex; min-height: 100vh; }
.sidebar {
  width: 220px;
  flex-shrink: 0;
  background: var(--sp-sidebar);
  display: flex;
  flex-direction: column;
  position: sticky;
  top: 0;
  height: 100vh;
  border-right: 1px solid var(--sp-border);
}
.brand { display: flex; align-items: center; gap: 8px; font-weight: 700; font-size: 18px; padding: 20px 22px 16px; color: var(--sp-text); }
.nav-list { flex: 1; padding: 6px 12px; display: flex; flex-direction: column; gap: 2px; }
.nav-group-title {
  font-size: 11px;
  font-weight: 600;
  color: var(--sp-text-3);
  text-transform: uppercase;
  letter-spacing: .05em;
  padding: 14px 12px 6px;
}
.nav-group-title:first-child { padding-top: 8px; }
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 8px;
  color: var(--sp-text-sub);
  text-decoration: none;
  font-size: 14px;
  border-left: 3px solid transparent;
}
.nav-item:hover { background: var(--sp-thead); color: var(--sp-text); }
.nav-item.actived { background: var(--sp-thead); color: var(--sp-primary); border-left-color: var(--sp-primary); }
.nav-icon { font-size: 18px; }
.side-foot { padding: 14px 18px; display: flex; align-items: center; gap: 12px; border-top: 1px solid var(--sp-border); }
.side-version { font-size: 12px; color: var(--sp-text-3); padding: 0 20px 12px; user-select: none; }
.mob-topbar { display: none; }
.tabbar-mob { display: none; }
.content { flex: 1; padding: 20px 24px 60px; max-width: 1200px; margin: 0 auto; width: 100%; box-sizing: border-box; min-width: 0; }
.logout-btn { color: var(--sp-text-sub); font-size: 14px; cursor: pointer; }

@media (max-width: 767px) {
  .app-shell { display: block; }
  .sidebar { display: none; }
  .mob-topbar {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 14px;
    position: sticky;
    top: 0;
    z-index: 10;
    background: var(--sp-sidebar);
    border-bottom: 1px solid var(--sp-border);
  }
  .brand-sm { font-weight: 700; font-size: 16px; color: var(--sp-text); }
  .tabbar-mob { display: flex; }
  .content { padding: 14px 12px 72px; max-width: none; }
}
</style>
