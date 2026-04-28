

export const useAuth = () => {
  const store = useAuthStore()
  const config = useRuntimeConfig()

  const register = async (username: string) => {
    try {
      const response: any = await $fetch(`${config.public.apiBase}/auth/register`, {
        method: 'POST',
        body: { username }
      })
      
      store.setUser({
        id: response.user_id,
        username: response.username
      }, response.token)
      
      return response
    } catch (error) {
      console.error('Registration failed:', error)
      throw error
    }
  }

  const login = async (username: string) => {
    // For this demo, login is the same as register (just gets a new token)
    return await register(username)
  }

  return {
    user: computed(() => store.user),
    token: computed(() => store.token),
    isAuthenticated: computed(() => store.isAuthenticated),
    register,
    login,
    logout: store.logout,
    init: store.init
  }
}
