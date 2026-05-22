<template>
  <div class="layout">
    <aside class="sidebar">
      <div class="logo">招聘管理系统</div>
      <nav>
        <router-link to="/">工作台</router-link>
        <router-link to="/jobs">岗位管理</router-link>
        <router-link to="/candidates">候选人台账</router-link>
        <router-link to="/ai">AI 助手</router-link>
      </nav>
      <div class="user-info">
        <span>HR 账号</span>
        <button @click="handleLogout">退出</button>
      </div>
    </aside>
    <main class="content"><router-view /></main>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
const router = useRouter()
const auth = useAuthStore()
function handleLogout() { auth.logout(); router.push('/login') }
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; background: #f0f2f5; }
.layout { display: flex; min-height: 100vh; }
.sidebar { width: 220px; background: #001529; color: #fff; display: flex; flex-direction: column; padding: 20px 0; }
.sidebar .logo { font-size: 18px; font-weight: 700; padding: 0 20px 24px; border-bottom: 1px solid #ffffff1a; margin-bottom: 8px; }
.sidebar nav { flex: 1; }
.sidebar a { display: block; padding: 12px 20px; color: #ffffffa6; text-decoration: none; font-size: 14px; transition: all .2s; }
.sidebar a:hover, .sidebar a.router-link-active { color: #fff; background: #1890ff; }
.sidebar .user-info { padding: 16px 20px; border-top: 1px solid #ffffff1a; font-size: 13px; color: #ffffffa6; display: flex; justify-content: space-between; align-items: center; }
.sidebar .user-info button { background: #ff4d4f; color: #fff; border: none; padding: 4px 12px; border-radius: 4px; cursor: pointer; font-size: 12px; }
.content { flex: 1; padding: 24px; overflow-y: auto; }
.page-header { margin-bottom: 16px; }
.page-header h2 { font-size: 20px; color: #1a1a1a; }
.card { background: #fff; border-radius: 8px; padding: 20px; margin-bottom: 16px; box-shadow: 0 1px 2px rgba(0,0,0,.06); }
.btn { display: inline-block; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-size: 14px; }
.btn-primary { background: #1890ff; color: #fff; }
.btn-danger { background: #ff4d4f; color: #fff; }
.btn-default { background: #fff; color: #333; border: 1px solid #d9d9d9; }
.btn-sm { padding: 4px 10px; font-size: 12px; }
.btn + .btn { margin-left: 8px; }
table { width: 100%; border-collapse: collapse; font-size: 14px; }
th, td { padding: 10px 12px; text-align: left; border-bottom: 1px solid #f0f0f0; }
th { background: #fafafa; font-weight: 600; color: #555; }
.form-group { margin-bottom: 14px; }
.form-group label { display: block; margin-bottom: 4px; font-size: 14px; color: #555; }
.form-group input, .form-group textarea, .form-group select { width: 100%; padding: 8px 10px; border: 1px solid #d9d9d9; border-radius: 4px; font-size: 14px; }
.form-group textarea { min-height: 80px; resize: vertical; }
.pagination { display: flex; justify-content: center; align-items: center; gap: 8px; margin-top: 16px; font-size: 14px; }
.pagination button { padding: 4px 12px; border: 1px solid #d9d9d9; background: #fff; border-radius: 4px; cursor: pointer; }
.pagination button:disabled { opacity: .5; cursor: not-allowed; }
.empty { text-align: center; padding: 40px; color: #999; font-size: 14px; }
.modal-mask { position: fixed; inset: 0; background: rgba(0,0,0,.45); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal-box { background: #fff; border-radius: 8px; padding: 24px; width: 500px; max-height: 80vh; overflow-y: auto; }
.modal-box h3 { margin-bottom: 16px; font-size: 18px; }
</style>
