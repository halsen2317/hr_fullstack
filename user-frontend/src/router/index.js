import { createRouter, createWebHashHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes = [
  {
    path: '/',
    component: () => import('../layouts/MainLayout.vue'),
    children: [
      { path: '', name: 'Home', component: () => import('../views/Home.vue') },
      { path: 'jobs', name: 'JobList', component: () => import('../views/JobList.vue') },
      { path: 'jobs/:id', name: 'JobDetail', component: () => import('../views/JobDetail.vue') },
      { path: 'login', name: 'Login', component: () => import('../views/Login.vue'), meta: { guest: true } },
      { path: 'register', name: 'Register', component: () => import('../views/Register.vue'), meta: { guest: true } },
      { path: 'profile', name: 'Profile', component: () => import('../views/Profile.vue'), meta: { requiresAuth: true } }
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
  next()
})

export default router
