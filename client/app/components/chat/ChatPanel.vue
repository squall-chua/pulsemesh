<template>
  <div class="chat-panel flex flex-col bg-bg-secondary border-l border-bg-tertiary">
    <div class="p-md border-b border-bg-tertiary flex items-center justify-between">
      <h3 class="text-sm font-bold uppercase tracking-wider text-text-secondary">P2P Chat</h3>
      <span class="text-xs text-accent-primary font-medium">Direct Connection</span>
    </div>
    
    <div ref="scrollRef" class="flex-1 overflow-y-auto p-md space-y-md">
      <div v-for="(msg, idx) in messages" :key="idx" class="flex flex-col" :class="{ 'items-end': msg.from === 'me' }">
        <div class="flex items-center gap-xs mb-xs">
          <span class="text-[10px] font-bold text-text-muted">{{ msg.username }}</span>
          <span class="text-[10px] text-text-muted opacity-50">{{ formatTime(msg.timestamp) }}</span>
        </div>
        <div 
          class="px-sm py-xs rounded-lg text-sm max-w-[90%]"
          :class="msg.from === 'me' ? 'bg-accent-primary text-white' : 'bg-bg-tertiary text-text-primary'"
        >
          {{ msg.text }}
        </div>
      </div>
    </div>
    
    <form @submit.prevent="handleSend" class="p-md border-t border-bg-tertiary">
      <input 
        v-model="input" 
        type="text" 
        class="input text-sm py-xs px-sm" 
        placeholder="Send a P2P message..."
      />
    </form>
  </div>
</template>

<script setup lang="ts">

const chatStore = useChatStore()
const { messages } = storeToRefs(chatStore)
const input = ref('')
const scrollRef = ref<HTMLElement | null>(null)

const emit = defineEmits(['send'])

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
.chat-panel {
  width: 320px;
  height: 100%;
}
.space-y-md > * + * { margin-top: var(--space-md); }
.text-\[10px\] { font-size: 10px; }
.mb-xs { margin-bottom: var(--space-xs); }
.px-sm { padding-left: var(--space-sm); padding-right: var(--space-sm); }
.py-xs { padding-top: var(--space-xs); padding-bottom: var(--space-xs); }
</style>
