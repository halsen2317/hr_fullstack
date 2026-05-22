<template>
  <div>
    <div class="page-header"><h2>候选人台账</h2></div>
    <div class="card" v-if="list.length">
      <table>
        <thead><tr><th>候选人</th><th>电话</th><th>学历</th><th>投递岗位</th><th>投递时间</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="a in list" :key="a.id" :class="{ expanded: selected?.id === a.id }">
            <td>{{ a.candidate_name || '-' }}</td>
            <td>{{ a.candidate_phone || '-' }}</td>
            <td>{{ a.education || '-' }}</td>
            <td>{{ a.job_title || a.job_id }}</td>
            <td>{{ a.created_at }}</td>
            <td><button class="btn btn-default btn-sm" @click="toggleDetail(a)">详情</button></td>
          </tr>
        </tbody>
      </table>
      <div class="pagination" v-if="total > pageSize">
        <button :disabled="page<=1" @click="page--">上一页</button>
        <span>{{ page }} / {{ Math.ceil(total/pageSize) }}</span>
        <button :disabled="page>=Math.ceil(total/pageSize)" @click="page++">下一页</button>
      </div>

      <div v-if="selected" class="detail-panel">
        <h3 style="margin-bottom:16px">候选人档案 - {{ selected.candidate_name }}</h3>
        <div class="detail-grid">
          <div><label>姓名</label><span>{{ selected.candidate_name || '-' }}</span></div>
          <div><label>电话</label><span>{{ selected.candidate_phone || '-' }}</span></div>
          <div><label>学历</label><span>{{ selected.education || '-' }}</span></div>
          <div><label>毕业院校</label><span>{{ selected.university || '-' }}</span></div>
          <div><label>技能标签</label><span>{{ selected.skills || '-' }}</span></div>
          <div><label>简历</label>
            <span v-if="selected.resume_file_name">
              {{ selected.resume_file_name }}
              <a v-if="selected.resume_download_url" :href="selected.resume_download_url" target="_blank" class="btn btn-primary btn-sm" style="margin-left:8px">下载简历</a>
            </span>
            <span v-else class="empty-text">未上传</span>
          </div>
        </div>
        <div class="detail-section" v-if="selected.experience">
          <label>工作经历</label>
          <pre>{{ selected.experience }}</pre>
        </div>
      </div>
    </div>
    <div v-else class="card empty">暂无投递记录</div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { listApplications } from '../api/application'

const list = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const selected = ref(null)

async function fetch() {
  try {
    const res = await listApplications({ page: page.value, page_size: pageSize.value })
    if (res.code === 0) { list.value = res.data.applications || []; total.value = res.data.total || 0 }
  } catch {}
}

function toggleDetail(a) {
  selected.value = selected.value?.id === a.id ? null : a
}

onMounted(fetch)
watch(page, fetch)
</script>

<style scoped>
.expanded { background: #fafafa; }
.detail-panel { margin-top: 20px; padding: 20px; background: #fafafa; border-radius: 6px; border: 1px solid #e8e8e8; }
.detail-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.detail-grid div { display: flex; align-items: center; }
.detail-grid label { width: 70px; color: #999; font-size: 13px; flex-shrink: 0; }
.detail-grid span { font-size: 14px; }
.detail-section { margin-top: 16px; }
.detail-section label { display: block; color: #999; font-size: 13px; margin-bottom: 6px; }
.detail-section pre { font-size: 14px; line-height: 1.6; white-space: pre-wrap; background: #fff; padding: 12px; border-radius: 4px; border: 1px solid #e8e8e8; }
.empty-text { color: #ccc; font-size: 13px; }
.btn-sm { padding: 4px 10px; font-size: 12px; }
</style>
