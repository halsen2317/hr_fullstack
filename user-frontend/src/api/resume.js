import api from './index'

export function getUploadURL(fileName, fileSize) {
  return api.post('/candidate/resume/upload-url', { file_name: fileName, file_size: fileSize })
}

export function saveResumeRecord(ossKey, fileName, fileSize) {
  return api.post('/candidate/resume', { oss_key: ossKey, file_name: fileName, file_size: fileSize })
}

export function getResumeInfo() { return api.get('/candidate/resume') }
export function getDownloadURL(id) { return api.get(`/candidate/resume/${id}/download`) }
export function parseResume(ossKey) { return api.post('/candidate/resume/parse', { oss_key: ossKey }) }
