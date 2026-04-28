<template>
  <div class="max-w-4xl mx-auto py-xl px-md">
    <header class="flex items-center justify-between mb-xl">
      <div>
        <h1 class="text-4xl">Workspaces</h1>
        <p class="text-secondary">Join an active session or create a new one</p>
      </div>
      
      <div class="flex items-center gap-md">
        <span class="text-sm font-medium">{{ user?.username }}</span>
        <button @click="logout" class="text-sm text-danger hover:underline">Logout</button>
      </div>
    </header>

    <div class="flex flex-col gap-md">
      <div class="flex flex-wrap items-center justify-between gap-md mb-md">
        <div class="flex gap-sm flex-1 max-w-sm">
          <input 
            v-model="manualRoomId" 
            type="text" 
            class="input text-sm" 
            placeholder="Enter Room ID manually..."
          />
          <button @click="handleJoinManual" class="btn btn-secondary text-sm" :disabled="!manualRoomId">
            Join
          </button>
        </div>
        
        <button @click="handleCreateRoom" class="btn btn-primary" :disabled="creating">
          {{ creating ? 'Creating...' : '+ New Workspace' }}
        </button>
      </div>

      <div v-if="loading" class="text-center py-xl text-secondary">
        Loading workspaces...
      </div>
      
      <div v-else-if="rooms.length === 0" class="text-center py-xl border-2 border-dashed border-tertiary rounded-lg text-secondary">
        No active workspaces. Be the first to create one!
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-md">
        <RoomCard v-for="room in rooms" :key="room.id" :room="room" />
      </div>
    </div>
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
    alert('Failed to create room')
  } finally {
    creating.value = false
  }
}

const handleJoinManual = () => {
  if (manualRoomId.value) {
    router.push(`/room/${manualRoomId.value}`)
  }
}
</script>

<style scoped>
.mx-auto { margin-left: auto; margin-right: auto; }
.py-xl { padding-top: var(--space-xl); padding-bottom: var(--space-xl); }
.px-md { padding-left: var(--space-md); padding-right: var(--space-md); }
.grid { display: grid; }
.grid-cols-1 { grid-template-columns: repeat(1, minmax(0, 1fr)); }
@media (min-width: 768px) {
  .md\:grid-cols-2 { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
.border-2 { border-width: 2px; }
.border-dashed { border-style: dashed; }
.border-tertiary { border-color: var(--bg-tertiary); }
.rounded-lg { border-radius: var(--radius-lg); }
</style>
