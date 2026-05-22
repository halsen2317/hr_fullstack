import api from './index'

export function login(username, password) {
  return api.post('/auth/login', { username, password, role: 1 })
}

export function register(username, password) {
  return api.post('/auth/register', { username, password, role: 1 })
}
