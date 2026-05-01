<template>
  <div class="glass-card room-card">
    <div class="room-info">
      <div class="icon-box">
        <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="room-icon"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>
      </div>
      <div class="details">
        <h3 class="room-name">{{ name || room.id.split('-')[0] }}</h3>
        <p class="peer-count">{{ room.peer_count }} active member{{ room.peer_count !== 1 ? 's' : '' }}</p>
      </div>
    </div>
    
    <button @click="handleJoin" class="join-btn-compact">
      <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><polyline points="12 5 19 12 12 19"/></svg>
    </button>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  room: { id: string; peer_count: number }
  name?: string
}>()

const router = useRouter()

const handleJoin = () => {
  router.push(`/room/${props.room.id}`)
}
</script>

<style scoped>
.room-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1rem;
}

.room-info {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.icon-box {
  background: var(--bg-surface);
  color: var(--brand-secondary);
  width: 44px;
  height: 44px;
  border-radius: var(--ui-radius);
  display: flex;
  align-items: center;
  justify-content: center;
}

.room-icon {
  opacity: 0.8;
}

.room-name {
  font-size: 1rem;
  font-weight: 600;
  text-transform: capitalize;
}

.peer-count {
  font-size: 0.8rem;
  color: var(--text-muted);
}

.join-btn-compact {
  background: var(--bg-surface);
  border: 1px solid var(--bg-elevated);
  color: var(--text-main);
  width: 36px;
  height: 36px;
  border-radius: calc(var(--ui-radius) - 4px);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all var(--duration) var(--ease);
}

.join-btn-compact:hover {
  background: var(--brand-primary);
  border-color: var(--brand-primary);
  color: white;
  transform: translateX(2px);
}
</style>
