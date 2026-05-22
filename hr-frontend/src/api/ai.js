import api from './index'

export function aiChat(question) { return api.post('/hr/ai/chat', { question }) }
export function aiHistory() { return api.get('/hr/ai/history') }
