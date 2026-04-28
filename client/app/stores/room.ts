import { defineStore } from 'pinia'

export const useRoomStore = defineStore('room', () => {
  const rooms = ref<any[]>([])
  const loading = ref(false)
  const config = useRuntimeConfig()
  const { token } = useAuth()

  const fetchRooms = async () => {
    loading.value = true
    try {
      const data = await $fetch(`${config.public.apiBase}/rooms`, {
        headers: {
          Authorization: `Bearer ${token.value}`
        }
      })
      rooms.value = data as any[]
    } catch (error) {
      console.error('Failed to fetch rooms:', error)
    } finally {
      loading.value = false
    }
  }

  const createRoom = async () => {
    try {
      const response: any = await $fetch(`${config.public.apiBase}/rooms`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${token.value}`
        }
      })
      await fetchRooms()
      return response.room_id
    } catch (error) {
      console.error('Failed to create room:', error)
      throw error
    }
  }

  return {
    rooms,
    loading,
    fetchRooms,
    createRoom
  }
})
