import 'vant/lib/index.css'
import './styles/theme.css'
import Vant from 'vant'
import { createApp } from 'vue'
import { router } from './router.js'
import App from './App.vue'

createApp(App)
  .use(router)
  .use(Vant)
  .mount('#app')
