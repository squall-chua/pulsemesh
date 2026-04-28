<template>
  <div class="peer-grid" :class="gridClass">
    <PeerVideo 
      :stream="localStream" 
      :username="localUsername" 
      is-local 
      connection-state="connected"
    />
    
    <PeerVideo 
      v-for="peer in peers" 
      :key="peer.id"
      :stream="peer.stream"
      :username="peer.username"
      :connection-state="peer.connectionState"
    />
  </div>
</template>

<script setup lang="ts">
import type { PeerState } from '~/stores/mesh'

const props = defineProps<{
  localStream: MediaStream | null
  localUsername: string
  peers: PeerState[]
}>()

const gridClass = computed(() => {
  const total = props.peers.length + 1
  if (total === 1) return 'grid-cols-1'
  if (total === 2) return 'grid-cols-1 md:grid-cols-2'
  if (total <= 4) return 'grid-cols-2'
  return 'grid-cols-2 lg:grid-cols-3'
})
</script>

<style scoped>
.peer-grid {
  display: grid;
  gap: var(--space-md);
  width: 100%;
}
.grid-cols-1 { grid-template-columns: 1fr; }
@media (min-width: 768px) {
  .md\:grid-cols-2 { grid-template-columns: repeat(2, 1fr); }
}
.grid-cols-2 { grid-template-columns: repeat(2, 1fr); }
@media (min-width: 1024px) {
  .lg\:grid-cols-3 { grid-template-columns: repeat(3, 1fr); }
}
</style>
