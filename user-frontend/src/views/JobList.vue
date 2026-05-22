<template>
  <div>
    <h2 style="margin-bottom:16px">招聘岗位</h2>
    <div v-if="jobs.length">
      <div class="card" v-for="j in jobs" :key="j.id" style="cursor:pointer" @click="$router.push(`/jobs/${j.id}`)">
        <div style="display:flex;justify-content:space-between;align-items:start">
          <div>
            <h3 style="margin-bottom:6px">{{ j.title }}</h3>
            <p style="color:#999;font-size:13px">{{ j.description?.slice(0, 120) || '暂无描述' }}</p>
          </div>
          <span :class="['tag', j.status===1?'tag-green':'tag-red']">{{ j.status===1?'招聘中':'已下架' }}</span>
        </div>
        <div style="margin-top:8px;font-size:12px;color:#bbb">发布于 {{ j.created_at }}</div>
      </div>
      <div class="pagination" v-if="total>pageSize">
        <button :disabled="page<=1" @click="page--">上一页</button>
        <span>{{ page }} / {{ Math.ceil(total/pageSize) }}</span>
        <button :disabled="page>=Math.ceil(total/pageSize)" @click="page++">下一页</button>
      </div>
    </div>
    <div v-else class="card empty">暂无岗位</div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { listPublicJobs } from '../api/job'

const jobs = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

async function fetch() {
  try {
    const res = await listPublicJobs({ page: page.value, page_size: pageSize.value })
    if (res.code === 0) { jobs.value = res.data.jobs || []; total.value = res.data.total || 0 }
  } catch {}
}
onMounted(fetch)
watch(page, fetch)
</script>
