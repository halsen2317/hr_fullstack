import api from './index'

export function listApplications(params) { return api.get('/hr/applications', { params }) }
