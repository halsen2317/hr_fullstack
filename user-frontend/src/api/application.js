import api from './index'

export function apply(jobId) { return api.post('/candidate/applications', { job_id: Number(jobId) }) }
export function checkApplied(jobId) { return api.get(`/candidate/applications/check/${Number(jobId)}`) }
