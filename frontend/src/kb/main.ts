// SimpleOps Knowledge（知识库平台）网页的入口。原件预览页是另一个入口 viewer.html（src/viewer）。
import { createApp } from 'vue'
import { initLocale } from '../shared/i18n'
import { initTheme } from '../shared/theme'
import '../styles/main.css'
import KbApp from './KbApp.vue'

initTheme()
initLocale()
createApp(KbApp).mount('#app')
