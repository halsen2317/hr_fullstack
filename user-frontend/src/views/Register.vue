<template>
  <div style="max-width:400px;margin:40px auto">
    <div class="card">
      <h2 style="text-align:center;margin-bottom:24px">候选人注册</h2>
      <div class="form-group"><label>用户名</label><input v-model="form.username" /></div>
      <div class="form-group"><label>密码</label><input v-model="form.password" type="password" /></div>
      <p v-if="error" class="error-msg">{{ error }}</p>
      <p v-if="success" class="success-msg">{{ success }}</p>
      <button class="btn btn-primary" style="width:100%" :disabled="loading" @click="handleRegister">{{ loading?'注册中...':'注册' }}</button>
      <p style="text-align:center;margin-top:16px;font-size:13px;color:#999">已有账号？<router-link to="/login">立即登录</router-link></p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { register } from '../api/auth'

const router = useRouter()
const form = ref({ username: '', password: '' })
const error = ref('')
const success = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  success.value = ''
  if (!form.value.username || !form.value.password) { error.value = '请填写用户名和密码'; return }
  loading.value = true
  try {
    const res = await register(form.value.username, form.value.password)
    if (res.code === 0) {
      success.value = '注册成功，请前往登录'
      setTimeout(() => router.push('/login'), 1500)
    } else { error.value = res.message }
  } catch { error.value = '网络错误' }
  finally { loading.value = false }
}
</script>
