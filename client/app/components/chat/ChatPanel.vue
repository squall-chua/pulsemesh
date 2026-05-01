<template>
  <div class="chat-container">
    <header class="chat-header">
      <div class="header-info">
        <h3>P2P Mesh Chat</h3>
        <div class="status">
          <span class="dot"></span>
          Direct Secure
        </div>
      </div>
      <button @click="$emit('close')" class="retract-btn btn-icon" title="Hide Chat">
        <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
      </button>
    </header>
    
    <div ref="scrollRef" class="messages-area">
      <div v-for="(msg, idx) in messages" :key="idx" class="msg-group" :class="{ 'is-me': msg.from === 'me' }">
        <div class="msg-meta">
          <span class="msg-user">{{ msg.username }}</span>
          <span class="msg-time">{{ formatTime(msg.timestamp) }}</span>
        </div>
        <div class="msg-bubble">
          {{ msg.text }}
        </div>
      </div>
    </div>
    
    <form @submit.prevent="handleSend" class="chat-input-area">
      <div class="input-wrapper glass-card">
        <input 
          v-model="input" 
          type="text" 
          placeholder="Type a message..."
          class="msg-input"
        />
        <button type="submit" class="send-btn" :disabled="!input.trim()">
          <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
const chatStore = useChatStore()
const { messages } = storeToRefs(chatStore)
const input = ref('')
const scrollRef = ref<HTMLElement | null>(null)

const emit = defineEmits(['send', 'close'])

const handleSend = () => {
  if (input.value.trim()) {
    emit('send', input.value)
    input.value = ''
  }
}

const formatTime = (ts: number) => {
  return new Date(ts).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

watch(messages, () => {
  nextTick(() => {
    if (scrollRef.value) {
      scrollRef.value.scrollTop = scrollRef.value.scrollHeight
    }
  })
}, { deep: true })
</script>

<style scoped>
.chat-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--bg-card);
}

.chat-header {
  position: relative;
  padding: 1.25rem;
  border-bottom: 1px solid var(--bg-elevated);
}

.header-info h3 {
  font-size: 0.8rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-muted);
  margin-bottom: 0.25rem;
}

.retract-btn {
  position: absolute;
  top: 1rem;
  right: 0.75rem;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--bg-surface);
  border: 1px solid var(--bg-elevated);
  color: var(--text-muted);
  opacity: 0.7;
  z-index: 10;
}

.retract-btn:hover {
  opacity: 1;
  color: var(--text-main);
  background: var(--bg-elevated);
}

.status {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.7rem;
  color: var(--success);
  font-weight: 600;
}

.dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
  box-shadow: 0 0 8px currentColor;
}

.messages-area {
  flex: 1;
  overflow-y: auto;
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.msg-group {
  display: flex;
  flex-direction: column;
  max-width: 85%;
}

.msg-group.is-me {
  align-self: flex-end;
}

.msg-meta {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.35rem;
  padding: 0 0.25rem;
}

.msg-user {
  font-size: 0.7rem;
  font-weight: 700;
  color: var(--text-muted);
}

.msg-time {
  font-size: 0.65rem;
  color: var(--text-muted);
  opacity: 0.6;
}

.msg-bubble {
  padding: 0.6rem 1rem;
  border-radius: var(--ui-radius);
  font-size: 0.875rem;
  background: var(--bg-surface);
  color: var(--text-main);
  line-height: 1.4;
  border-top-left-radius: 2px;
}

.is-me .msg-bubble {
  background: var(--brand-primary);
  color: white;
  border-top-left-radius: var(--ui-radius);
  border-top-right-radius: 2px;
}

.is-me .msg-meta {
  flex-direction: row-reverse;
}

.chat-input-area {
  padding: 1.25rem;
}

.input-wrapper {
  display: flex;
  align-items: center;
  padding: 0.25rem;
  background: var(--bg-surface) !important;
}

.msg-input {
  flex: 1;
  background: transparent;
  border: none;
  color: var(--text-main);
  padding: 0.6rem 1rem;
  outline: none;
  font-size: 0.875rem;
}

.send-btn {
  width: 36px;
  height: 36px;
  border-radius: calc(var(--ui-radius) - 4px);
  background: var(--brand-primary);
  color: white;
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s var(--ease);
}

.send-btn:hover:not(:disabled) {
  background: var(--brand-secondary);
  transform: scale(1.05);
}

.send-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}
</style>
