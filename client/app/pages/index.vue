<template>
  <div class="page-container animate-fade-in">
    <header class="lobby-header">
      <div class="brand">
        <h1 class="logo-text">PulseMesh</h1>
        <p class="subtitle">Secure Full-Mesh Workspaces</p>
      </div>
      
      <div class="user-pill glass-card">
        <span class="username">{{ user?.username }}</span>
        <div class="divider"></div>
        <button @click="logout" class="logout-btn">
          <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>
        </button>
      </div>
    </header>

    <main class="lobby-content">
      <div class="actions-bar">
        <div class="manual-join glass-card">
          <input 
            v-model="manualRoomId" 
            type="text" 
            class="join-input" 
            placeholder="Enter Room ID..."
          />
          <button @click="handleJoinManual" class="join-btn" :disabled="!manualRoomId">
            Join
          </button>
        </div>
        
        <button @click="handleCreateRoom" class="btn-primary" :disabled="creating">
          <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
          {{ creating ? 'Creating...' : 'New Workspace' }}
        </button>
      </div>

      <div class="rooms-section">
        <h2 class="section-title">Active Workspaces</h2>
        
        <div v-if="loading" class="state-msg">
          <div class="spinner"></div>
          Scanning network...
        </div>
        
        <div v-else-if="rooms.length === 0" class="empty-state glass-card">
          <svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1" stroke-linecap="round" stroke-linejoin="round" class="empty-icon"><circle cx="12" cy="12" r="10"/><line x1="22" y1="12" x2="18" y2="12"/><line x1="6" y1="12" x2="2" y2="12"/><line x1="12" y1="6" x2="12" y2="2"/><line x1="12" y1="22" x2="12" y2="18"/></svg>
          <p>No active workspaces found.</p>
          <span>Create one to start collaborating.</span>
        </div>

        <div v-else class="mesh-grid">
          <RoomCard v-for="room in rooms" :key="room.id" :room="room" />
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
const { user, isAuthenticated, logout } = useAuth()
const roomStore = useRoomStore()
const router = useRouter()

const { rooms, loading } = storeToRefs(roomStore)
const creating = ref(false)
const manualRoomId = ref('')

onMounted(() => {
  if (!isAuthenticated.value) {
    router.push('/login')
    return
  }
  roomStore.fetchRooms()
})

const handleCreateRoom = async () => {
  creating.value = true
  try {
    const roomId = await roomStore.createRoom()
    router.push(`/room/${roomId}`)
  } catch (err) {
    console.error(err)
  } finally {
    creating.value = false
  }
}

const handleJoinManual = () => {
  if (manualRoomId.value) {
    router.push(`/room/${manualRoomId.value.trim()}`)
  }
}
</script>

<style scoped>
.lobby-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 3rem;
}

.logo-text {
  font-size: 2rem;
  font-weight: 700;
  letter-spacing: -0.05em;
  background: linear-gradient(to right, var(--text-main), var(--brand-secondary));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.subtitle {
  color: var(--text-muted);
  font-size: 0.9rem;
}

.user-pill {
  display: flex;
  align-items: center;
  padding: 0.5rem 0.75rem;
  gap: 0.75rem;
}

.username {
  font-size: 0.875rem;
  font-weight: 500;
}

.divider {
  width: 1px;
  height: 16px;
  background: var(--bg-elevated);
}

.logout-btn {
  background: none;
  border: none;
  color: var(--danger);
  cursor: pointer;
  display: flex;
  opacity: 0.7;
  transition: opacity 0.2s;
}

.logout-btn:hover { opacity: 1; }

.actions-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  margin-bottom: 2.5rem;
}

.manual-join {
  display: flex;
  flex: 1;
  max-width: 400px;
  padding: 0.25rem;
}

.join-input {
  flex: 1;
  background: transparent;
  border: none;
  color: var(--text-main);
  padding: 0.5rem 1rem;
  outline: none;
  font-size: 0.9rem;
}

.join-btn {
  background: var(--bg-surface);
  border: none;
  color: var(--text-main);
  padding: 0.5rem 1rem;
  border-radius: calc(var(--ui-radius) - 4px);
  cursor: pointer;
  font-size: 0.875rem;
}

.join-btn:hover:not(:disabled) { background: var(--bg-elevated); }

.section-title {
  font-size: 1.25rem;
  font-weight: 600;
  margin-bottom: 1.5rem;
  color: var(--text-dim);
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 4rem 2rem;
  text-align: center;
  color: var(--text-muted);
}

.empty-icon {
  margin-bottom: 1.5rem;
  opacity: 0.3;
}

.empty-state p {
  color: var(--text-dim);
  font-weight: 500;
  margin-bottom: 0.25rem;
}

.state-msg {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  padding: 4rem;
  color: var(--text-muted);
}

.spinner {
  width: 24px;
  height: 24px;
  border: 2px solid var(--bg-elevated);
  border-top-color: var(--brand-primary);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin { to { transform: rotate(360deg); } }

@media (max-width: 640px) {
  .lobby-header { flex-direction: column; align-items: flex-start; gap: 1.5rem; }
  .actions-bar { flex-direction: column; align-items: stretch; }
  .manual-join { max-width: none; }
}
</style>
