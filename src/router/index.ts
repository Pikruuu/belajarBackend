// src/router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

import Home from '../page/home.vue'
import About from '../page/about.vue'
import Feature from '../page/feature.vue'
import Login from '../page/login.vue'
import Contact from '../page/contact.vue'
import HelpCenter from '../page/helpcenter.vue'
import tos from '../page/tos.vue'
import signup from '../page/signup.vue'

const routes: Array<RouteRecordRaw> = [
  { path: '/', name: 'Home', component: Home },
  { path: '/about', name: 'About', component: About },
  { path: '/feature', name: 'Feature', component: Feature },
  { path: '/login', name: 'Login', component: Login },
  { path: '/contact', name: 'Contact', component: Contact },
  { path: '/helpcenter', name: 'HelpCenter', component: HelpCenter },
  { path: '/tos', name:'tos', component: tos},
  { path: '/signup', name:'signup', component: signup}
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

export default router
