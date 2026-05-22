<template>
  <div class="login-page">
    <div class="login-card">
      <h2>HR 管理端登录</h2>
      <div class="form-group">
        <label>用户名</label>
        <input v-model="form.username" placeholder="请输入用户名" @keyup.enter="handleLogin" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input v-model="form.password" type="password" placeholder="请输入密码" @keyup.enter="handleLogin" />
      </div>
      <p v-if="error" class="error">{{ error }}</p>
      <button class="btn btn-primary" style="width:100%" :disabled="loading" @click="handleLogin">
        {{ loading ? '登录中...' : '登录' }}
      </button>
      <p class="switch">还没有账号？<a href="#" @click.prevent="showReg = true">注册 HR 账号</a></p>
    </div>

    <div v-if="showReg" class="modal-mask" @click.self="showReg = false">
      <div class="modal-box">
        <h3>注册 HR 账号</h3>
        <div class="form-group"><label>用户名</label><input v-model="regForm.username" /></div>
        <div class="form-group"><label>密码</label><input v-model="regForm.password" type="password" /></div>
        <p v-if="regError" class="error">{{ regError }}</p>
        <button class="btn btn-primary" :disabled="regLoading" @click="handleRegister">{{ regLoading ? '注册中...' : '注册' }}</button>
        <button class="btn btn-default" style="margin-left:8px" @click="showReg = false">取消</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { login, register } from '../api/auth'

const router = useRouter()
const auth = useAuthStore()
const form = ref({ username: '', password: '' })
const error = ref('')
const loading = ref(false)
const showReg = ref(false)
const regForm = ref({ username: '', password: '' })
const regError = ref('')
const regLoading = ref(false)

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

async function handleRegister() {
  regError.value = ''
  if (!regForm.value.username || !regForm.value.password) { regError.value = '请填写用户名和密码'; return }
  regLoading.value = true
  try {
    const res = await register(regForm.value.username, regForm.value.password)
    if (res.code === 0) { showReg.value = false; form.value.username = regForm.value.username; regForm.value = { username: '', password: '' } }
    else { regError.value = res.message }
  } catch { regError.value = '网络错误' }
  finally { regLoading.value = false }
}
</script>

<style scoped>
.login-page { display: flex; align-items: center; justify-content: center; min-height: 100vh; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
.login-card { background: #fff; border-radius: 12px; padding: 40px; width: 400px; box-shadow: 0 8px 32px rgba(0,0,0,.15); }
.login-card h2 { text-align: center; margin-bottom: 28px; color: #1a1a1a; }
.error { color: #ff4d4f; font-size: 13px; margin-bottom: 12px; }
.switch { text-align: center; margin-top: 16px; font-size: 13px; color: #999; }
.switch a { color: #1890ff; }
</style>
