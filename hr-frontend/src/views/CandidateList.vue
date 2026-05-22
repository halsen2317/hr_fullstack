<template>
  <div>
    <div class="page-header"><h2>候选人台账</h2></div>
    <div class="card">
      <table v-if="list.length">
        <thead><tr><th>候选人</th><th>电话</th><th>岗位ID</th><th>投递时间</th></tr></thead>
        <tbody>
          <tr v-for="a in list" :key="a.id">
            <td>{{ a.candidate_name || '-' }}</td>
            <td>{{ a.candidate_phone || '-' }}</td>
            <td>{{ a.job_id }}</td>
            <td>{{ a.created_at }}</td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">暂无投递记录</div>
      <div class="pagination" v-if="total > pageSize">
        <button :disabled="page<=1" @click="page--">上一页</button>
        <span>{{ page }} / {{ Math.ceil(total/pageSize) }}</span>
        <button :disabled="page>=Math.ceil(total/pageSize)" @click="page++">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { listApplications } from '../api/application'

const list = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)

async function fetch() {
  try {
    const res = await listApplications({ page: page.value, page_size: pageSize.value })
    if (res.code === 0) { list.value = res.data.applications || []; total.value = res.data.total || 0 }
  } catch {}
}
onMounted(fetch)
watch(page, fetch)
</script>
