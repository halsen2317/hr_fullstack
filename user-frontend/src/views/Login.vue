<template>
  <div style="max-width:400px;margin:40px auto">
    <div class="card">
      <h2 style="text-align:center;margin-bottom:24px">候选人登录</h2>
      <div class="form-group"><label>用户名</label><input v-model="form.username" @keyup.enter="handleLogin" /></div>
      <div class="form-group"><label>密码</label><input v-model="form.password" type="password" @keyup.enter="handleLogin" /></div>
      <p v-if="error" class="error-msg">{{ error }}</p>
      <button class="btn btn-primary" style="width:100%" :disabled="loading" @click="handleLogin">{{ loading?'登录中...':'登录' }}</button>
      <p style="text-align:center;margin-top:16px;font-size:13px;color:#999">还没有账号？<router-link to="/register">立即注册</router-link></p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { login } from '../api/auth'

const router = useRouter()
const auth = useAuthStore()
const form = ref({ username: '', password: '' })
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  if (!form.value.username || !form.value.password) { error.value = '请填写用户名和密码'; return }
  loading.value = true
  try {
    const res = await login(form.value.username, form.value.password)
    if (res.code === 0) { auth.setAuth(res.data); router.push('/') }
    else { error.value = res.message }
  } catch { error.value = '网络错误' }
  finally { loading.value = false }
}
</script>
