import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import PreviewApp from './PreviewApp.vue'
import './preview.css'

const app = createApp(PreviewApp)
app.use(createI18n({
  legacy: false,
  locale: 'zh-CN',
  fallbackLocale: 'zh-CN',
  missingWarn: false,
  fallbackWarn: false,
  messages: {
    'zh-CN': {
      common: { selectAll: '全选', selectOption: '选择' },
      empty: { noData: '暂无数据' }
    }
  }
}))
app.mount('#lab')
