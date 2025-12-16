import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { Icon } from '@iconify/vue';

import '../src/gaya/_utils.scss'
const app = createApp(App)

app.use(router)

app.component('Icon',Icon)

app.mount('#app')
