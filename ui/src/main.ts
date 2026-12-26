import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

import './styles/tokens.css'
import './styles/window.css'
import './styles/sidebar.css'
import './styles/controls.css'
import './styles/cards.css'
import './styles/pages.css'
import './styles/vocab.css'
import './styles/date-picker.css'

createApp(App).use(router).mount('#app')
