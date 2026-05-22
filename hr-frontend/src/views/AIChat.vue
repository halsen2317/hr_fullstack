<template>
  <div class="chat-container">
    <div class="page-header"><h2>AI 智能助手</h2></div>
    <div class="card chat-box">
      <div class="messages" ref="msgBox">
        <div v-for="(m, i) in messages" :key="i" :class="['msg', m.role]">
          <div class="bubble">{{ m.content }}</div>
        </div>
        <div v-if="loading" class="msg assistant"><div class="bubble">思考中...</div></div>
      </div>
      <div class="input-area">
        <input v-model="question" placeholder="输入问题，如：我的岗位投递情况如何？" @keyup.enter="send" :disabled="loading" />
        <button class="btn btn-primary" :disabled="loading || !question.trim()" @click="send">发送</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { aiChat, aiHistory } from '../api/ai'

const messages = ref([])
const question = ref('')
const loading = ref(false)
const msgBox = ref(null)

onMounted(async () => {
  try {
    const res = await aiHistory()
    if (res.code === 0 && res.data) {
      messages.value = (res.data || []).map(r => ({ role: r.role, content: r.content }))
    }
  } catch {}
})

async function send() {
  const q = question.value.trim()
  if (!q || loading.value) return
  messages.value.push({ role: 'user', content: q })
  question.value = ''
  loading.value = true
  await nextTick(); scrollBottom()

  let fullText = ''
  try {
    const res = await aiChat(q)
    if (res.code === 0) fullText = res.data.answer
    else fullText = '出错了: ' + res.message
  } catch { fullText = '网络错误' }

  loading.value = false
  // add placeholder & start typewriter
  const idx = messages.value.length
  messages.value.push({ role: 'assistant', content: '' })
  await typeText(idx, fullText)
}

async function typeText(index, text) {
  let pos = 0
  const speed = 25
  return new Promise(resolve => {
    const timer = setInterval(() => {
      if (pos < text.length) {
        messages.value[index].content = text.slice(0, pos + 1)
        pos++
        scrollBottom()
      } else {
        clearInterval(timer)
        resolve()
      }
    }, speed)
  })
}

function scrollBottom() {
  if (msgBox.value) msgBox.value.scrollTop = msgBox.value.scrollHeight
}
</script>

<style scoped>
.chat-container { display: flex; flex-direction: column; height: calc(100vh - 120px); }
.chat-box { flex: 1; display: flex; flex-direction: column; }
.messages { flex: 1; overflow-y: auto; padding: 8px 0; }
.msg { margin-bottom: 12px; display: flex; }
.msg.user { justify-content: flex-end; }
.msg.user .bubble { background: #1890ff; color: #fff; border-radius: 12px 12px 4px 12px; }
.msg.assistant .bubble { background: #f0f0f0; color: #333; border-radius: 12px 12px 12px 4px; }
.bubble { max-width: 70%; padding: 10px 14px; font-size: 14px; line-height: 1.6; white-space: pre-wrap; word-break: break-word; }
.input-area { display: flex; gap: 8px; padding-top: 12px; border-top: 1px solid #f0f0f0; }
.input-area input { flex: 1; padding: 10px; border: 1px solid #d9d9d9; border-radius: 4px; font-size: 14px; }
</style>
