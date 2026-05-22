<template>
  <div>
    <div class="card" v-if="job">
      <h2 style="margin-bottom:12px">{{ job.title }}</h2>
      <p style="color:#999;font-size:13px;margin-bottom:16px">发布于 {{ job.created_at }}</p>
      <div style="line-height:1.8;white-space:pre-wrap">{{ job.description || '暂无详细描述' }}</div>
      <div style="margin-top:24px;padding-top:16px;border-top:1px solid #f0f0f0">
        <template v-if="auth.isLoggedIn && auth.role==='candidate'">
          <button v-if="!applied" class="btn btn-primary" @click="handleApply" :disabled="applying">
            {{ applying ? '投递中...' : '一键投递' }}
          </button>
          <span v-else class="tag tag-green" style="font-size:14px;padding:4px 12px">已投递</span>
        </template>
        <p v-else style="color:#999;font-size:13px">
          <router-link to="/login">登录</router-link> 后可投递岗位
        </p>
        <p v-if="applyError" class="error-msg" style="margin-top:8px">{{ applyError }}</p>
        <p v-if="applySuccess" class="success-msg" style="margin-top:8px">{{ applySuccess }}</p>
      </div>
    </div>
    <div class="card empty" v-else>加载中...</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { getJobDetail } from '../api/job'
import { apply, checkApplied } from '../api/application'

const route = useRoute()
const auth = useAuthStore()
const job = ref(null)
const applied = ref(false)
const applying = ref(false)
const applyError = ref('')
const applySuccess = ref('')

onMounted(async () => {
  const res = await getJobDetail(route.params.id)
  if (res.code === 0) job.value = res.data
  if (auth.isLoggedIn) {
    const r = await checkApplied(route.params.id)
    if (r.code === 0) applied.value = r.data.applied
  }
})

async function handleApply() {
  applyError.value = ''
  applySuccess.value = ''
  applying.value = true
  try {
    const res = await apply(route.params.id)
    if (res.code === 0) { applied.value = true; applySuccess.value = '投递成功！' }
    else { applyError.value = res.message }
  } catch { applyError.value = '网络错误' }
  finally { applying.value = false }
}
</script>
