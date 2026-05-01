<template>
  <div class="peer-frame glass-card animate-fade-in" :class="{ 'is-local': isLocal, 'is-failed': connectionState === 'failed' }">
    <video
      ref="videoRef"
      autoplay
      playsinline
      class="peer-video"
      :class="{ 'mirror': isLocal }"
      :muted="isLocal"
    ></video>
    
    <div class="video-overlay">
      <div class="peer-label">
        <span class="status-indicator" :class="connectionState"></span>
        <span class="name">{{ username }} {{ isLocal ? '(You)' : '' }}</span>
      </div>

      <div v-if="connectionState === 'connecting'" class="video-loading">
        <div class="pulse-ring"></div>
      </div>

      <div v-if="connectionState === 'failed'" class="error-overlay">
        <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>
        <span>Link Severed</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  stream: MediaStream | null
  username: string
  isLocal?: boolean
  connectionState?: string
}>()

const videoRef = ref<HTMLVideoElement | null>(null)

watch(() => props.stream, (newStream) => {
  if (videoRef.value && newStream) {
    videoRef.value.srcObject = newStream
  }
}, { immediate: true })
</script>

<style scoped>
.peer-frame {
  position: relative;
  width: 100%;
  height: 100%;
  background: var(--bg-app);
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
}

.peer-video {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s var(--ease);
}

.mirror {
  transform: scaleX(-1);
}

.video-overlay {
  position: absolute;
  inset: 0;
  padding: 0.75rem;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  pointer-events: none;
  background: linear-gradient(to top, rgba(0,0,0,0.6) 0%, transparent 40%);
}

.peer-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: rgba(0, 0, 0, 0.4);
  backdrop-filter: blur(8px);
  padding: 0.35rem 0.75rem;
  border-radius: var(--ui-radius);
  width: fit-content;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.status-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--text-muted);
}

.status-indicator.connected { background: var(--success); box-shadow: 0 0 8px var(--success); }
.status-indicator.connecting { background: var(--warning); }
.status-indicator.failed { background: var(--danger); }

.name {
  font-size: 0.75rem;
  font-weight: 600;
  color: white;
}

.video-loading {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.pulse-ring {
  width: 40px;
  height: 40px;
  border: 2px solid var(--brand-primary);
  border-radius: 50%;
  animation: pulse 1.5s infinite var(--ease);
}

@keyframes pulse {
  0% { transform: scale(0.8); opacity: 0; }
  50% { opacity: 1; }
  100% { transform: scale(1.5); opacity: 0; }
}

.error-overlay {
  position: absolute;
  inset: 0;
  background: rgba(239, 68, 68, 0.15);
  backdrop-filter: blur(4px);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  color: var(--danger);
}

.error-overlay span {
  font-size: 0.7rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.1em;
}
</style>
