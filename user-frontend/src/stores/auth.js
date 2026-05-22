import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('user_token') || '')
  const role = ref(localStorage.getItem('user_role') || '')
  const userId = ref(localStorage.getItem('user_userId') || '')

  const isLoggedIn = computed(() => !!token.value)

  function setAuth(data) {
    token.value = data.token
    role.value = 'candidate'
    userId.value = String(data.user_id)
    localStorage.setItem('user_token', data.token)
    localStorage.setItem('user_role', 'candidate')
    localStorage.setItem('user_userId', String(data.user_id))
  }

  function logout() {
    token.value = ''
    role.value = ''
    userId.value = ''
    localStorage.removeItem('user_token')
    localStorage.removeItem('user_role')
    localStorage.removeItem('user_userId')
  }

  return { token, role, userId, isLoggedIn, setAuth, logout }
})
