<template>
  <div class="mesh-video-grid" :class="`peers-${totalCount}`">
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

const totalCount = computed(() => props.peers.length + 1)
</script>

<style scoped>
.mesh-video-grid {
  display: grid;
  gap: var(--ui-gap);
  width: 100%;
  max-width: 1400px;
  height: 100%;
  padding: var(--ui-padding);
  align-content: center;
  justify-content: center;
}

/* Dynamic Grid Layouts */
.peers-1 { grid-template-columns: 1fr; max-width: 800px; aspect-ratio: 16/9; }
.peers-2 { grid-template-columns: repeat(2, 1fr); aspect-ratio: 16/9; }
.peers-3, .peers-4 { grid-template-columns: repeat(2, 1fr); grid-template-rows: repeat(2, 1fr); }
.peers-5, .peers-6 { grid-template-columns: repeat(3, 1fr); grid-template-rows: repeat(2, 1fr); }

@media (max-width: 768px) {
  .mesh-video-grid {
    grid-template-columns: 1fr !important;
    grid-template-rows: auto !important;
    aspect-ratio: auto !important;
    height: auto !important;
    min-height: 100%;
    overflow-y: auto;
    align-content: start;
    padding-top: 5.5rem; /* Increased for breathing room */
    padding-bottom: 7rem;
    gap: 1rem;
  }
  
  .mesh-video-grid > * {
    aspect-ratio: 4/3 !important;
    min-height: 220px;
    height: auto !important;
  }
}
</style>
