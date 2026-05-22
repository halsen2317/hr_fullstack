import { createRouter, createWebHashHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { guest: true }
  },
  {
    path: '/',
    component: () => import('../layouts/MainLayout.vue'),
    meta: { requiresAuth: true, role: 'hr' },
    children: [
      { path: '', name: 'Dashboard', component: () => import('../views/Dashboard.vue') },
      { path: 'jobs', name: 'JobManage', component: () => import('../views/JobManage.vue') },
      { path: 'candidates', name: 'CandidateList', component: () => import('../views/CandidateList.vue') },
      { path: 'ai', name: 'AIChat', component: () => import('../views/AIChat.vue') }
    ]
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.token) {
    return next('/login')
  }
  if (to.meta.role && auth.role !== to.meta.role) {
    return next('/login')
  }
  if (to.path === '/login' && auth.token && auth.role === 'hr') {
    return next('/')
  }
  next()
})

export default router
