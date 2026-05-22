import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('hr_token') || '')
  const role = ref(localStorage.getItem('hr_role') || '')
  const userId = ref(localStorage.getItem('hr_userId') || '')

  const isLoggedIn = computed(() => !!token.value)

  function setAuth(data) {
    token.value = data.token
    role.value = 'hr'
    userId.value = String(data.user_id)
    localStorage.setItem('hr_token', data.token)
    localStorage.setItem('hr_role', 'hr')
    localStorage.setItem('hr_userId', String(data.user_id))
  }

  function logout() {
    token.value = ''
    role.value = ''
    userId.value = ''
    localStorage.removeItem('hr_token')
    localStorage.removeItem('hr_role')
    localStorage.removeItem('hr_userId')
  }

  return { token, role, userId, isLoggedIn, setAuth, logout }
})
