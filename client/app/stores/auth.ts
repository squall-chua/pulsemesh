import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<{ id: string; username: string } | null>(null)
  const token = ref<string | null>(null)
  
  const isAuthenticated = computed(() => !!token.value)

  const setUser = (newUser: { id: string; username: string }, newToken: string) => {
    user.value = newUser
    token.value = newToken
    localStorage.setItem('pulsemesh_token', newToken)
    localStorage.setItem('pulsemesh_user', JSON.stringify(newUser))
  }

  const logout = () => {
    user.value = null
    token.value = null
    localStorage.removeItem('pulsemesh_token')
    localStorage.removeItem('pulsemesh_user')
  }

  const init = () => {
    const savedToken = localStorage.getItem('pulsemesh_token')
    const savedUser = localStorage.getItem('pulsemesh_user')
    if (savedToken && savedUser) {
      token.value = savedToken
      user.value = JSON.parse(savedUser)
    }
  }

  return {
    user,
    token,
    isAuthenticated,
    setUser,
    logout,
    init
  }
})
