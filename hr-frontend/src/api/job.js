import api from './index'

export function createJob(data) { return api.post('/hr/jobs', data) }
export function updateJob(id, data) { return api.put(`/hr/jobs/${id}`, data) }
export function offlineJob(id) { return api.delete(`/hr/jobs/${id}`) }
export function listHRJobs(params) { return api.get('/hr/jobs', { params }) }
export function listPublicJobs(params) { return api.get('/jobs', { params }) }
export function getJobDetail(id) { return api.get(`/jobs/${id}`) }
