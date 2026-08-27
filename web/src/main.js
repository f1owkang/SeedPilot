import { createApp } from 'vue'
import App from './App.vue'
import 'vant/lib/index.css'
import './styles/theme.css'
import { router } from './router.js'

createApp(App)
  .use(router)
  .mount('#app')
