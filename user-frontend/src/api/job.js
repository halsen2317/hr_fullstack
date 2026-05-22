import api from './index'

export function listPublicJobs(params) { return api.get('/jobs', { params }) }
export function getJobDetail(id) { return api.get(`/jobs/${id}`) }
