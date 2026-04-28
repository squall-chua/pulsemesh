<template>
  <div class="peer-video-container card p-0 overflow-hidden relative">
    <video
      ref="videoRef"
      autoplay
      playsinline
      class="w-full h-full object-cover"
      :class="{ 'mirror': isLocal }"
      :muted="isLocal"
    ></video>
    
    <div class="absolute bottom-md left-md px-sm py-xs bg-black/50 backdrop-blur-sm rounded-md text-xs font-medium flex items-center gap-xs">
      <span class="w-2 h-2 rounded-full" :class="stateColor"></span>
      {{ username }} {{ isLocal ? '(You)' : '' }}
    </div>

    <div v-if="connectionState === 'failed'" class="absolute inset-0 flex items-center justify-center bg-danger/20 backdrop-blur-sm">
      <p class="text-xs font-bold">Connection Failed</p>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  stream: MediaStream | null
  username: string
  isLocal?: boolean
  connectionState?: RTCIceConnectionState
}>()

const videoRef = ref<HTMLVideoElement | null>(null)

watch(() => props.stream, (newStream) => {
  if (videoRef.value && newStream) {
    videoRef.value.srcObject = newStream
  }
}, { immediate: true })

const stateColor = computed(() => {
  switch (props.connectionState) {
    case 'connected': return 'bg-accent-primary'
    case 'connecting': return 'bg-warning'
    case 'failed': return 'bg-danger'
    default: return 'bg-text-muted'
  }
})
</script>

<style scoped>
.peer-video-container {
  aspect-ratio: 16/9;
}
.mirror {
  transform: scaleX(-1);
}
.bg-black\/50 { background-color: rgba(0, 0, 0, 0.5); }
.backdrop-blur-sm { backdrop-filter: blur(4px); }
.p-0 { padding: 0; }
.overflow-hidden { overflow: hidden; }
.relative { position: relative; }
.absolute { position: absolute; }
.bottom-md { bottom: var(--space-md); }
.left-md { left: var(--space-md); }
.px-sm { padding-left: var(--space-sm); padding-right: var(--space-sm); }
.py-xs { padding-top: var(--space-xs); padding-bottom: var(--space-xs); }
.inset-0 { top: 0; left: 0; right: 0; bottom: 0; }
.bg-danger\/20 { background-color: rgba(239, 68, 68, 0.2); }
</style>
