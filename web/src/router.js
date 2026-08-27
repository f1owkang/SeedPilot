import { createRouter, createWebHashHistory } from 'vue-router'
import Dashboard from './pages/Dashboard.vue'
import Wizard from './pages/Wizard.vue'
import Settings from './pages/Settings.vue'
import Nodes from './pages/Nodes.vue'
import Torrents from './pages/Torrents.vue'

export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/dashboard', name: 'dashboard', component: Dashboard },
    { path: '/wizard', name: 'wizard', component: Wizard },
    { path: '/torrents', name: 'torrents', component: Torrents },
    { path: '/settings', name: 'settings', component: Settings },
    { path: '/nodes', name: 'nodes', component: Nodes }
  ]
})
