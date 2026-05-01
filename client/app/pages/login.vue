<template>
  <div class="auth-wrapper">
    <div class="auth-card glass-card animate-fade-in">
      <header class="auth-header">
        <div class="mesh-icon">
          <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/></svg>
        </div>
        <h1>PulseMesh</h1>
        <p>Seamless P2P Collaboration</p>
      </header>
      
      <form @submit.prevent="handleLogin" class="auth-form">
        <div class="input-group">
          <label>Alias</label>
          <div class="input-container glass-card">
            <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="field-icon"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
            <input 
              v-model="username" 
              type="text" 
              placeholder="Your display name..."
              required
              class="auth-input"
            />
          </div>
        </div>
        
        <button 
          type="submit" 
          class="btn-primary w-full"
          :disabled="loading"
        >
          {{ loading ? 'Initializing...' : 'Join Mesh Network' }}
          <svg v-if="!loading" xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><polyline points="12 5 19 12 12 19"/></svg>
        </button>
      </form>
      
      <div v-if="error" class="error-toast animate-fade-in">
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
        {{ error }}
      </div>
    </div>
    
    <footer class="auth-footer">
      <p>&copy; 2026 PulseMesh. WebRTC Full-Mesh Architecture.</p>
    </footer>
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
    error.value = 'Signaling server unreachable. Please check your connection.'
  } finally {
    loading.value = false
  }
}

definePageMeta({
  layout: 'blank'
})
</script>

<style scoped>
.auth-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 1.5rem;
  background: radial-gradient(circle at top right, rgba(59, 130, 246, 0.05), transparent 40%),
              radial-gradient(circle at bottom left, rgba(59, 130, 246, 0.05), transparent 40%);
}

.auth-card {
  width: 100%;
  max-width: 420px;
  padding: 3rem 2.5rem;
}

.auth-header {
  text-align: center;
  margin-bottom: 2.5rem;
}

.mesh-icon {
  width: 64px;
  height: 64px;
  background: var(--brand-glow);
  color: var(--brand-primary);
  border-radius: var(--ui-radius);
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 1.5rem;
}

.auth-header h1 {
  font-size: 2rem;
  font-weight: 800;
  letter-spacing: -0.05em;
  margin-bottom: 0.5rem;
}

.auth-header p {
  color: var(--text-muted);
  font-size: 0.95rem;
}

.auth-form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.input-group label {
  display: block;
  font-size: 0.8rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-muted);
  margin-bottom: 0.5rem;
  padding-left: 0.25rem;
}

.input-container {
  display: flex;
  align-items: center;
  padding: 0.25rem 0.75rem;
  background: var(--bg-surface) !important;
}

.field-icon {
  color: var(--text-muted);
  opacity: 0.5;
}

.auth-input {
  flex: 1;
  background: transparent;
  border: none;
  color: var(--text-main);
  padding: 0.75rem;
  outline: none;
  font-size: 1rem;
}

.w-full { width: 100%; }

.error-toast {
  margin-top: 1.5rem;
  padding: 0.75rem 1rem;
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.2);
  border-radius: var(--ui-radius);
  color: var(--danger);
  font-size: 0.85rem;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  line-height: 1.4;
}

.auth-footer {
  margin-top: 3rem;
  color: var(--text-muted);
  font-size: 0.75rem;
  opacity: 0.6;
}

@media (max-width: 480px) {
  .auth-card {
    padding: 2.5rem 1.5rem;
    border: none;
    background: transparent;
    box-shadow: none;
  }
}
</style>
