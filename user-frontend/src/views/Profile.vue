<template>
  <div>
    <h2 style="margin-bottom:16px">个人中心</h2>

    <div class="card">
      <h3 style="margin-bottom:16px;color:#555">个人资料</h3>
      <div class="form-group"><label>姓名 *</label><input v-model="form.real_name" placeholder="请输入真实姓名" /></div>
      <div class="form-group"><label>联系电话 *</label><input v-model="form.phone" placeholder="请输入联系电话" /></div>
      <div class="form-group"><label>最高学历 *</label><select v-model="form.education"><option value="">请选择</option><option>博士</option><option>硕士</option><option>本科</option><option>其它</option></select></div>
      <div class="form-group"><label>毕业院校 *</label><input v-model="form.university" placeholder="请输入毕业院校" /></div>
      <div class="form-group"><label>工作经历 *</label><textarea v-model="form.experience" placeholder="请描述你的工作经历"></textarea></div>
      <div class="form-group"><label>项目经历 *</label><textarea v-model="form.project_experience" placeholder="请描述你的项目经历"></textarea></div>
      <div class="form-group"><label>核心技能标签 *</label><input v-model="form.skills" placeholder="如：Go, Vue, Python" /></div>
      <p v-if="profileError" class="error-msg">{{ profileError }}</p>
      <p v-if="profileSuccess" class="success-msg">{{ profileSuccess }}</p>
      <button class="btn btn-primary" :disabled="saving" @click="handleSave">{{ saving?'保存中...':'保存资料' }}</button>
    </div>

    <div class="card">
      <h3 style="margin-bottom:16px;color:#555">简历管理</h3>
      <div v-if="resume" style="margin-bottom:12px;font-size:14px">
        已上传: {{ resume.file_name }} ({{ (resume.file_size/1024).toFixed(1) }} KB)
        <button class="btn btn-default btn-sm" style="margin-left:8px" @click="downloadResume">下载</button>
      </div>
      <div class="form-group">
        <label>上传简历 (仅支持 PDF / DOC / DOCX)</label>
        <input type="file" accept=".pdf,.doc,.docx" @change="handleFileSelect" />
      </div>
      <p v-if="uploadStatus" :class="uploadStatus==='ok'?'success-msg':'error-msg'">{{ uploadMsg }}</p>
      <button v-if="selectedFile" class="btn btn-primary" :disabled="uploading" @click="doUpload(false)">{{ uploading?'上传中...':'上传简历' }}</button>
    </div>

    <div v-if="showParseDialog" class="modal-mask" @click.self="showParseDialog=false; selectedFile=null">
      <div class="modal-box" style="width:420px">
        <h3>{{ resume ? '覆盖简历' : '上传简历' }}</h3>
        <p style="margin-bottom:16px;color:#666;font-size:14px">
          {{ resume ? '您已有上传的简历，是否覆盖并解析？' : '是否同步解析简历内容，自动填入个人信息？' }}
        </p>
        <button class="btn btn-primary" @click="doUpload(true)">{{ resume ? '覆盖并解析' : '上传并解析' }}</button>
        <button class="btn btn-default" style="margin-left:8px" @click="doUpload(false)">{{ resume ? '仅覆盖（不解析）' : '仅上传（不解析）' }}</button>
        <button class="btn btn-default" style="margin-left:8px" @click="showParseDialog=false; selectedFile=null">取消</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getProfile, saveProfile } from '../api/profile'
import { getUploadURL, saveResumeRecord, getResumeInfo, getDownloadURL, parseResume } from '../api/resume'

const form = ref({ real_name:'', phone:'', education:'', university:'', experience:'', project_experience:'', skills:'' })
const saving = ref(false)
const profileError = ref('')
const profileSuccess = ref('')
const resume = ref(null)
const selectedFile = ref(null)
const uploading = ref(false)
const uploadStatus = ref('')
const uploadMsg = ref('')
const showParseDialog = ref(false)

onMounted(async () => {
  try {
    const [pRes, rRes] = await Promise.all([getProfile(), getResumeInfo()])
    if (pRes.code === 0 && pRes.data) {
      const d = pRes.data
      Object.assign(form.value, { real_name:d.real_name||'', phone:d.phone||'', education:d.education||'', university:d.university||'', experience:d.experience||'', project_experience:d.project_experience||'', skills:d.skills||'' })
    }
    if (rRes.code === 0 && rRes.data) resume.value = rRes.data
  } catch (e) {}
})

async function handleSave() {
  profileError.value = ''
  profileSuccess.value = ''
  const required = [
    ['real_name', '姓名'],
    ['phone', '联系电话'],
    ['education', '最高学历'],
    ['university', '毕业院校'],
    ['experience', '工作经历'],
    ['project_experience', '项目经历'],
    ['skills', '核心技能标签']
  ]
  for (const [key, label] of required) {
    if (!form.value[key]?.trim()) { profileError.value = label + '为必填项'; return }
  }
  saving.value = true
  try {
    const res = await saveProfile(form.value)
    if (res.code === 0) { profileSuccess.value = '保存成功' }
    else { profileError.value = res.message }
  } catch (e) { profileError.value = '网络错误' }
  finally { saving.value = false }
}

function handleFileSelect(e) { selectedFile.value = e.target.files[0]; uploadStatus.value = ''; uploadMsg.value = ''; showParseDialog.value = true }

async function doUpload(shouldParse) {
  if (!selectedFile.value) return
  showParseDialog.value = false
  uploadStatus.value = ''
  uploadMsg.value = ''
  uploading.value = true
  try {
    const file = selectedFile.value
    // 1. get upload URL
    const urlRes = await getUploadURL(file.name, file.size)
    if (urlRes.code !== 0) { uploadStatus.value = 'err'; uploadMsg.value = urlRes.message; return }
    // 2. upload to OSS
    const buffer = await file.arrayBuffer()
    const putResp = await fetch(urlRes.data.upload_url, { method: 'PUT', body: buffer })
    if (!putResp.ok) { const t = await putResp.text(); uploadStatus.value = 'err'; uploadMsg.value = '上传OSS失败: ' + (t || putResp.status); return }
    // 3. save record
    const saveRes = await saveResumeRecord(urlRes.data.oss_key, file.name, file.size)
    if (saveRes.code !== 0) { uploadStatus.value = 'err'; uploadMsg.value = saveRes.message; return }
    uploadStatus.value = 'ok'
    uploadMsg.value = '上传成功'
    const r = await getResumeInfo()
    if (r.code === 0) resume.value = r.data

    // 4. optional: parse resume
    if (shouldParse) {
      uploading.value = true
      const parseRes = await parseResume(urlRes.data.oss_key)
      uploading.value = false
      if (parseRes.code === 0) {
        const d = parseRes.data
        Object.assign(form.value, {
          real_name: d.real_name || form.value.real_name,
          phone: d.phone || form.value.phone,
          education: d.education || form.value.education,
          university: d.university || form.value.university,
          experience: d.experience || form.value.experience,
          project_experience: d.project_experience || form.value.project_experience,
          skills: d.skills || form.value.skills
        })
        uploadMsg.value = '上传并解析成功，信息已自动填入'
      } else {
        uploadMsg.value = '上传成功，但解析失败: ' + parseRes.message
      }
    }
  } catch (e) { uploadStatus.value = 'err'; uploadMsg.value = (e?.response?.data?.message || e?.message || '上传失败') }
  finally { uploading.value = false; selectedFile.value = null }
}

async function downloadResume() {
  if (!resume.value) return
  const res = await getDownloadURL(resume.value.id)
  if (res.code === 0) window.open(res.data.download_url, '_blank')
}
</script>

<style scoped>
.btn-sm { padding: 4px 10px; font-size: 12px; }
</style>
