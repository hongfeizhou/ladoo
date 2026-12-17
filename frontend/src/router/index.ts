import { createRouter, createWebHistory } from 'vue-router'
import { useSessionStore } from '@/stores/session'
import LoginView from '@/views/LoginView.vue'
import DynamicActionView from '@/views/DynamicActionView.vue'
import AppsView from '@/views/AppsView.vue'
import ModelStudioView from '@/views/ModelStudioView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView, meta: { public: true } },
    { path: '/', redirect: '/action/crm.action_pipeline' },
    { path: '/action/:actionXmlId', name: 'action', component: DynamicActionView },
    { path: '/apps', name: 'apps', component: AppsView },
    { path: '/studio', name: 'studio', component: ModelStudioView },
  ],
})

router.beforeEach(async (to) => {
  const store = useSessionStore()
  if (!store.session && localStorage.getItem('gooo_token')) {
    await store.loadSession()
  }
  if (!to.meta.public && !store.isAuthenticated) {
    return { name: 'login' }
  }
  if (to.name === 'login' && store.isAuthenticated) {
    return { name: 'action', params: { actionXmlId: 'crm.action_pipeline' } }
  }
})

export default router
