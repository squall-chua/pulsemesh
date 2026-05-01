<template>
  <div class="mesh-controls glass-card animate-fade-in">
    <div class="controls-group">
      <button 
        @click="$emit('toggleMute')" 
        class="control-btn" 
        :class="{ 'is-active': !isMuted, 'is-danger': isMuted }"
        :title="isMuted ? 'Unmute' : 'Mute'"
      >
        <svg v-if="!isMuted" xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><line x1="12" y1="19" x2="12" y2="23"/><line x1="8" y1="23" x2="16" y2="23"/></svg>
        <svg v-else xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="1" y1="1" x2="23" y2="23"/><path d="M9 9v3a3 3 0 0 0 5.12 2.12M15 9.34V4a3 3 0 0 0-5.94-.6"/><path d="M17 16.95A7 7 0 0 1 5 12v-2m14 0v2a7 7 0 0 1-.11 1.23"/><line x1="12" y1="19" x2="12" y2="23"/><line x1="8" y1="23" x2="16" y2="23"/></svg>
      </button>
      
      <button 
        @click="$emit('toggleVideo')" 
        class="control-btn" 
        :class="{ 'is-active': !isVideoOff, 'is-danger': isVideoOff }"
        :title="isVideoOff ? 'Turn Camera On' : 'Turn Camera Off'"
      >
        <svg v-if="!isVideoOff" xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M23 7l-7 5 7 5V7z"/><rect x="1" y="5" width="15" height="14" rx="2" ry="2"/></svg>
        <svg v-else xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 16v1a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h2m5.66 0H14a2 2 0 0 1 2 2v3.34"/><path d="M23 7l-7 5 7 5V7z"/><line x1="1" y1="1" x2="23" y2="23"/></svg>
      </button>

      <button 
        @click="$emit('toggleScreen')" 
        class="control-btn" 
        :class="{ 'is-active': isScreenSharing }"
        :title="isScreenSharing ? 'Stop Sharing' : 'Share Screen'"
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="3" width="20" height="14" rx="2" ry="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
      </button>
    </div>

    <div class="divider"></div>

    <button @click="$emit('leave')" class="control-btn leave-btn" title="Leave Session">
      <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.68 13.31a16 16 0 0 0 3.41 2.6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7 2 2 0 0 1 1.72 2v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.42 19.42 0 0 1-6.13-6.14 19.8 19.8 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 2.59 3.4z"/></svg>
    </button>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  isMuted: boolean
  isVideoOff: boolean
  isScreenSharing: boolean
}>()

defineEmits(['toggleMute', 'toggleVideo', 'toggleScreen', 'leave'])
</script>

<style scoped>
.mesh-controls {
  position: fixed;
  bottom: 2rem;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  padding: 0.5rem;
  gap: 0.5rem;
  border-radius: 999px;
  background-color: rgba(15, 23, 42, 0.8);
  backdrop-filter: blur(12px);
  z-index: 100;
}

.controls-group {
  display: flex;
  gap: 0.25rem;
}

.control-btn {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  border: none;
  background: transparent;
  color: var(--text-dim);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all var(--duration) var(--ease);
}

.control-btn:hover {
  background: var(--bg-surface);
  color: var(--text-main);
}

.control-btn.is-active {
  background: var(--bg-surface);
  color: var(--brand-primary);
}

.control-btn.is-danger {
  color: var(--danger);
  background: rgba(239, 68, 68, 0.1);
}

.control-btn.is-danger:hover {
  background: rgba(239, 68, 68, 0.2);
}

.leave-btn {
  background: var(--danger);
  color: white;
}

.leave-btn:hover {
  background: #dc2626;
  transform: rotate(135deg);
}

.divider {
  width: 1px;
  height: 24px;
  background: var(--bg-elevated);
  margin: 0 0.25rem;
}

@media (max-width: 640px) {
  .mesh-controls {
    bottom: 1rem;
    padding: 0.4rem;
  }
  
  .control-btn {
    width: 40px;
    height: 40px;
  }
}
</style>
