<template>
  <div class="flex h-screen overflow-hidden">
    <!-- Main content: Grid -->
    <main class="flex-1 p-xl relative overflow-y-auto">
      <header class="flex items-center justify-between mb-xl">
        <div class="flex items-center gap-md">
          <NuxtLink to="/" class="p-xs hover:bg-bg-tertiary rounded-md transition-colors">
            <span class="text-xl">←</span>
          </NuxtLink>
          <h2 class="text-2xl font-bold tracking-tight">{{ roomId.split('-')[0] }}</h2>
          <span class="px-sm py-xs bg-bg-tertiary rounded-md text-[10px] font-bold uppercase tracking-widest text-text-muted">PulseMesh Active</span>
        </div>
        
        <div class="flex items-center gap-md">
          <div class="flex -space-x-sm">
            <div v-for="p in peers" :key="p.id" class="w-8 h-8 rounded-full bg-accent-primary border-2 border-bg-primary flex items-center justify-center text-[10px] font-bold">
              {{ p.username ? p.username[0].toUpperCase() : '?' }}
            </div>
          </div>
          <span class="text-xs text-text-muted">{{ peers.length + 1 }} peer{{ peers.length !== 0 ? 's' : '' }}</span>
        </div>
      </header>

      <PeerGrid 
        :local-stream="localStream" 
        :local-username="user?.username || 'Guest'" 
        :peers="peers" 
      />

      <RoomControls 
        :is-muted="isMuted"
        :is-video-off="isVideoOff"
        :is-screen-sharing="isScreenSharing"
        @toggle-mute="toggleMute"
        @toggle-video="toggleVideo"
        @toggle-screen="handleToggleScreen"
        @leave="handleLeave"
      />
    </main>

    <!-- Side panel: Chat -->
    <ChatPanel @send="broadcastMessage($event, user?.username || 'Guest')" />

    <!-- Overlays -->
    <ApprovalModal 
      :pending-requests="pendingRequests" 
      @approve="handleApprove" 
      @reject="handleReject"
    />
  </div>
</template>

<script setup lang="ts">

const route = useRoute()
const router = useRouter()
const roomId = route.params.id as string

const { user, token, isAuthenticated } = useAuth()
const { localStream, isMuted, isVideoOff, isScreenSharing, startMedia, toggleMute, toggleVideo, startScreenShare, stopScreenShare, stopMedia } = useLocalMedia()
const signaling = useSignaling()
const meshStore = useMeshStore()
const { peers } = storeToRefs(meshStore)
const { clear: clearMesh } = meshStore

const mesh = useMesh(roomId, localStream)
const { setupDataChannel, broadcastMessage, cleanup: cleanupChat } = useDataChannel()

const pendingRequests = ref<{ from: string; username: string }[]>([])

onMounted(async () => {
  if (!isAuthenticated.value && !route.query.name) {
    router.push('/login')
    return
  }

  // 1. Get local media
  await startMedia()

  // 2. Connect to signaling
  const name = route.query.name as string
  await signaling.connect(roomId, token.value || undefined, name || undefined)

  // 3. Setup signaling handlers
  signaling.on('room-state', (msg) => {
    const existingPeers = msg.payload as { id: string, username: string }[]
    existingPeers.forEach(p => {
      // We pass the setupDataChannel as a callback to createPC
      mesh.createPC(p.id, p.username, true, (pc) => {
        setupDataChannel(p.id, pc, true)
      })
    })
  })

  signaling.on('peer-joined', (msg) => {
    mesh.createPC(msg.from, msg.payload.username, false, (pc) => {
      setupDataChannel(msg.from, pc, false)
    })
  })

  signaling.on('peer-left', (msg) => {
    const pc = mesh.pcs.get(msg.from)
    if (pc) {
      pc.close()
      mesh.pcs.delete(msg.from)
      useMeshStore().removePeer(msg.from)
    }
  })

  signaling.on('offer', (msg) => {
    mesh.handleOffer(msg.from, msg.payload, (pc) => {
      setupDataChannel(msg.from, pc, false)
    })
  })
  signaling.on('answer', (msg) => mesh.handleAnswer(msg.from, msg.payload))
  signaling.on('ice-candidate', (msg) => mesh.handleCandidate(msg.from, msg.payload))

  // 4. Handle Join Requests (Anonymous flow)
  signaling.on('join-request', (msg) => {
    pendingRequests.value.push({ from: msg.from, username: msg.payload.username })
  })

  signaling.on('join-approved', (msg) => {
    // If we are the one being approved
    if (!isAuthenticated.value) {
      // Logic for anon user to join room state
    }
  })

  signaling.on('join-rejected', () => {
    alert('Your join request was rejected.')
    router.push('/')
  })

  // 5. If anonymous, send join request
  if (!isAuthenticated.value && name) {
    signaling.send({
      type: 'join-request',
      roomId,
      payload: { username: name }
    })
  }
})

const handleApprove = (req: { from: string, username: string }) => {
  signaling.send({
    type: 'join-approved',
    to: req.from,
    roomId
  })
  pendingRequests.value = pendingRequests.value.filter(r => r.from !== req.from)
}

const handleReject = (from: string) => {
  signaling.send({
    type: 'join-rejected',
    to: from,
    roomId
  })
  pendingRequests.value = pendingRequests.value.filter(r => r.from !== from)
}

const handleToggleScreen = async () => {
  if (isScreenSharing.value) {
    stopScreenShare()
    // Logic to switch back to camera tracks on all PCs
  } else {
    const screenStream = await startScreenShare()
    const screenTrack = screenStream.getVideoTracks()[0]
    
    if (screenTrack) {
      // Replace track on all peer connections
      mesh.pcs.forEach(pc => {
        const sender = pc.getSenders().find(s => s.track?.kind === 'video')
        if (sender) sender.replaceTrack(screenTrack)
      })
    }
  }
}

const handleLeave = () => {
  mesh.cleanup()
  cleanupChat()
  signaling.disconnect()
  stopMedia()
  router.push('/')
}

onUnmounted(() => {
  handleLeave()
})

definePageMeta({
  layout: 'blank'
})
</script>

<style scoped>
.-space-x-sm > * + * { margin-left: calc(var(--space-sm) * -1); }
</style>
