<template>
  <div class="flex items-center justify-center min-h-screen">
    <div class="card w-full max-w-md">
      <div class="text-center mb-xl">
        <h1 class="text-3xl mb-sm">PulseMesh</h1>
        <p class="text-secondary">Enter your username to join the mesh</p>
      </div>
      
      <form @submit.prevent="handleLogin" class="flex flex-col gap-md">
        <div>
          <label class="text-sm font-medium mb-xs block">Username</label>
          <input 
            v-model="username" 
            type="text" 
            class="input" 
            placeholder="e.g. developer"
            required
          />
        </div>
        
        <button 
          type="submit" 
          class="btn btn-primary mt-md w-full"
          :disabled="loading"
        >
          {{ loading ? 'Connecting...' : 'Enter Workspace' }}
        </button>
      </form>
      
      <div v-if="error" class="mt-md text-danger text-sm text-center">
        {{ error }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { login } = useAuth()
const router = useRouter()

const username = ref('')
const loading = ref(false)
const error = ref('')

const handleLogin = async () => {
  loading.value = true
  error.value = ''
  
  try {
    await login(username.value)
    router.push('/')
  } catch (err) {
    error.value = 'Failed to connect. Is the signaling server running?'
  } finally {
    loading.value = false
  }
}

definePageMeta({
  layout: 'blank'
})
</script>
