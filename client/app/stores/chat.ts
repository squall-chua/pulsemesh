import { defineStore } from 'pinia'

export type ChatMessage = {
  from: string
  username: string
  text: string
  timestamp: number
}

export const useChatStore = defineStore('chat', () => {
  const messages = ref<ChatMessage[]>([])
  
  const addMessage = (msg: ChatMessage) => {
    messages.value.push(msg)
  }

  const clear = () => {
    messages.value = []
  }

  return {
    messages,
    addMessage,
    clear
  }
})
