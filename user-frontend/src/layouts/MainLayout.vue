<template>
  <div>
    <header class="header">
      <div class="header-inner">
        <router-link to="/" class="logo">招聘平台</router-link>
        <nav>
          <router-link to="/jobs">浏览岗位</router-link>
          <template v-if="auth.isLoggedIn">
            <router-link to="/profile">个人中心</router-link>
            <a href="#" @click.prevent="handleLogout">退出</a>
          </template>
          <template v-else>
            <router-link to="/login">登录</router-link>
            <router-link to="/register">注册</router-link>
          </template>
        </nav>
      </div>
    </header>
    <main class="main"><router-view /></main>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
const router = useRouter()
const auth = useAuthStore()
function handleLogout() { auth.logout(); router.push('/') }
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; background: #f5f5f5; color: #333; }
.header { background: #fff; box-shadow: 0 1px 4px rgba(0,0,0,.08); position: sticky; top: 0; z-index: 100; }
.header-inner { max-width: 1100px; margin: 0 auto; display: flex; align-items: center; justify-content: space-between; padding: 0 20px; height: 56px; }
.logo { font-size: 18px; font-weight: 700; color: #1890ff; text-decoration: none; }
nav { display: flex; gap: 20px; }
nav a { color: #555; text-decoration: none; font-size: 14px; padding: 4px 0; }
nav a:hover, nav a.router-link-active { color: #1890ff; }
.main { max-width: 1100px; margin: 24px auto; padding: 0 20px; }
.card { background: #fff; border-radius: 8px; padding: 24px; margin-bottom: 16px; box-shadow: 0 1px 2px rgba(0,0,0,.06); }
.btn { display: inline-block; padding: 8px 20px; border: none; border-radius: 4px; cursor: pointer; font-size: 14px; }
.btn-primary { background: #1890ff; color: #fff; }
.btn-danger { background: #ff4d4f; color: #fff; }
.btn-default { background: #fff; color: #333; border: 1px solid #d9d9d9; }
.btn + .btn { margin-left: 8px; }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; margin-bottom: 4px; font-size: 14px; color: #555; }
.form-group input, .form-group textarea, .form-group select { width: 100%; padding: 8px 10px; border: 1px solid #d9d9d9; border-radius: 4px; font-size: 14px; }
.form-group textarea { min-height: 80px; resize: vertical; }
table { width: 100%; border-collapse: collapse; font-size: 14px; }
th, td { padding: 10px 12px; text-align: left; border-bottom: 1px solid #f0f0f0; }
th { background: #fafafa; font-weight: 600; color: #555; }
.pagination { display: flex; justify-content: center; align-items: center; gap: 8px; margin-top: 16px; font-size: 14px; }
.pagination button { padding: 4px 12px; border: 1px solid #d9d9d9; background: #fff; border-radius: 4px; cursor: pointer; }
.pagination button:disabled { opacity: .5; cursor: not-allowed; }
.empty { text-align: center; padding: 40px; color: #999; font-size: 14px; }
.error-msg { color: #ff4d4f; font-size: 13px; margin-bottom: 12px; }
.success-msg { color: #52c41a; font-size: 13px; margin-bottom: 12px; }
.tag { display: inline-block; padding: 2px 8px; border-radius: 3px; font-size: 12px; }
.tag-green { background: #f6ffed; color: #52c41a; border: 1px solid #b7eb8f; }
.tag-red { background: #fff2f0; color: #ff4d4f; border: 1px solid #ffccc7; }
</style>
