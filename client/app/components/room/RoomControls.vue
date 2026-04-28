<template>
  <div class="controls-bar flex items-center justify-center gap-md py-md px-lg bg-bg-secondary border border-bg-tertiary rounded-full shadow-lg backdrop-blur-md bg-opacity-80">
    <button 
      @click="$emit('toggleMute')" 
      class="control-btn" 
      :class="{ 'btn-danger': isMuted }"
      v-tooltip="isMuted ? 'Unmute' : 'Mute'"
    >
      <span class="icon">{{ isMuted ? '🔇' : '🎤' }}</span>
    </button>
    
    <button 
      @click="$emit('toggleVideo')" 
      class="control-btn" 
      :class="{ 'btn-danger': isVideoOff }"
    >
      <span class="icon">{{ isVideoOff ? '❌' : '📹' }}</span>
    </button>
    
    <button 
      @click="$emit('toggleScreen')" 
      class="control-btn" 
      :class="{ 'active': isScreenSharing }"
    >
      <span class="icon">💻</span>
    </button>
    
    <div class="divider"></div>
    
    <button @click="$emit('leave')" class="control-btn btn-danger-solid">
      <span class="icon">📞</span>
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
.controls-bar {
  position: fixed;
  bottom: var(--space-xl);
  left: 50%;
  transform: translateX(-50%);
  z-index: 50;
}
.control-btn {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-full);
  display: flex;
  items-center: center;
  justify-content: center;
  background-color: var(--bg-tertiary);
  transition: all var(--transition-base);
}
.control-btn:hover {
  background-color: var(--text-muted);
}
.btn-danger {
  background-color: rgba(239, 68, 68, 0.2);
  color: var(--danger);
  border: 1px solid var(--danger);
}
.btn-danger-solid {
  background-color: var(--danger);
  color: white;
}
.btn-danger-solid:hover {
  background-color: #dc2626;
  box-shadow: 0 0 15px rgba(239, 68, 68, 0.4);
}
.active {
  background-color: var(--accent-primary);
  color: white;
}
.divider {
  width: 1px;
  height: 24px;
  background-color: var(--bg-tertiary);
}
.icon { font-size: 1.25rem; }
</style>
