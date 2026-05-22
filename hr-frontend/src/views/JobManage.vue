<template>
  <div>
    <div class="page-header" style="display:flex;justify-content:space-between;align-items:center">
      <h2>岗位管理</h2>
      <button class="btn btn-primary" @click="openCreate">新增岗位</button>
    </div>

    <div class="card">
      <table v-if="jobs.length">
        <thead><tr><th>ID</th><th>标题</th><th>描述</th><th>状态</th><th>创建时间</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="j in jobs" :key="j.id">
            <td>{{ j.id }}</td>
            <td>{{ j.title }}</td>
            <td style="max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ j.description || '-' }}</td>
            <td><span :style="{color: j.status===1?'#52c41a':'#999'}">{{ j.status === 1 ? '上架' : '下架' }}</span></td>
            <td>{{ j.created_at }}</td>
            <td>
              <button class="btn btn-default btn-sm" @click="openEdit(j)">编辑</button>
              <button v-if="j.status===1" class="btn btn-danger btn-sm" @click="handleOffline(j.id)">下架</button>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">暂无岗位，点击右上角新增</div>
      <div class="pagination" v-if="total > pageSize">
        <button :disabled="page<=1" @click="page--">上一页</button>
        <span>{{ page }} / {{ Math.ceil(total/pageSize) }}</span>
        <button :disabled="page>=Math.ceil(total/pageSize)" @click="page++">下一页</button>
      </div>
    </div>

    <div v-if="showModal" class="modal-mask" @click.self="showModal=false">
      <div class="modal-box">
        <h3>{{ editing ? '编辑岗位' : '新增岗位' }}</h3>
        <div class="form-group"><label>岗位标题</label><input v-model="form.title" /></div>
        <div class="form-group"><label>岗位描述</label><textarea v-model="form.description"></textarea></div>
        <div class="form-group" v-if="editing">
          <label style="display:flex;align-items:center;gap:8px;cursor:pointer">
            <input type="checkbox" v-model="form.publish" style="width:auto" />
            重新上架（当前状态：{{ editing.status === 1 ? '上架中' : '已下架' }}）
          </label>
        </div>
        <p v-if="err" class="error">{{ err }}</p>
        <button class="btn btn-primary" :disabled="saving" @click="handleSave">{{ saving?'保存中...':'保存' }}</button>
        <button class="btn btn-default" style="margin-left:8px" @click="showModal=false">取消</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { createJob, updateJob, offlineJob, listHRJobs } from '../api/job'

const jobs = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const showModal = ref(false)
const editing = ref(null)
const form = ref({ title: '', description: '', publish: false })
const err = ref('')
const saving = ref(false)

async function fetch() {
  try {
    const res = await listHRJobs({ page: page.value, page_size: pageSize.value })
    if (res.code === 0) { jobs.value = res.data.jobs || []; total.value = res.data.total || 0 }
  } catch {}
}
function openCreate() { editing.value = null; form.value = { title: '', description: '', publish: false }; err.value = ''; showModal.value = true }
function openEdit(j) { editing.value = j; form.value = { title: j.title, description: j.description, publish: j.status === 2 }; err.value = ''; showModal.value = true }
async function handleSave() {
  err.value = ''
  if (!form.value.title) { err.value = '请输入岗位标题'; return }
  saving.value = true
  try {
    let res
    if (editing.value) {
      const data = { title: form.value.title, description: form.value.description }
      if (form.value.publish && editing.value.status === 2) data.status = 1
      res = await updateJob(editing.value.id, data)
    } else {
      res = await createJob(form.value)
    }
    if (res.code === 0) { showModal.value = false; fetch() }
    else { err.value = res.message }
  } catch { err.value = '网络错误' }
  finally { saving.value = false }
}
async function handleOffline(id) {
  if (!confirm('确定下架该岗位？')) return
  const res = await offlineJob(id)
  if (res.code === 0) fetch()
}
onMounted(fetch)
watch(page, fetch)
</script>

<style scoped>
.error { color: #ff4d4f; font-size: 13px; margin-bottom: 12px; }
</style>
