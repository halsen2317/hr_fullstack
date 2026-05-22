import api from './index'

export function getProfile() { return api.get('/candidate/profile') }
export function saveProfile(data) { return api.put('/candidate/profile', data) }
