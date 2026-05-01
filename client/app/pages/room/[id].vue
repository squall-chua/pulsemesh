<template>
  <div class="room-layout" :class="{ 'chat-open': showChat }">
    <!-- Main Content -->
    <div class="main-stage">
      <!-- Floating Header -->
      <header class="stage-header animate-fade-in">
        <div class="header-left">
          <button @click="handleLeave" class="back-btn btn-icon">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M19 12H5"/><polyline points="12 19 5 12 12 5"/></svg>
          </button>
          <div class="room-title">
            <h2>{{ roomId.split('-')[0] }}</h2>
            <div class="badge">Live Mesh</div>
          </div>
        </div>

        <div class="header-right">
          <div class="participant-stack">
            <div v-for="p in (peers || []).slice(0, 3)" :key="p.id" class="mini-avatar glass-card">
              {{ p.username ? p.username[0].toUpperCase() : '?' }}
            </div>
            <div v-if="(peers || []).length > 3" class="mini-avatar more glass-card">+{{ (peers || []).length - 3 }}</div>
          </div>
          <button @click="showChat = !showChat" class="btn-icon chat-toggle" :class="{ active: showChat }">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>
            <span v-if="unreadCount > 0" class="badge-dot"></span>
          </button>
        </div>
      </header>

      <!-- Grid -->
      <div class="video-container">
        <PeerGrid 
          :local-stream="localStream" 
          :local-username="user?.username || 'Guest'" 
          :peers="peers" 
        />
      </div>

      <!-- Controls Bar -->
      <RoomControls 
        :is-muted="isMuted"
        :is-video-off="isVideoOff"
        :is-screen-sharing="isScreenSharing"
        @toggle-mute="toggleMute"
        @toggle-video="toggleVideo"
        @toggle-screen="handleToggleScreen"
        @leave="handleLeave"
      />
    </div>

    <!-- Right Sidebar: Chat -->
    <Transition name="slide-right">
      <aside v-if="showChat" class="chat-sidebar glass-card">
        <ChatPanel 
          @send="broadcastMessage($event, user?.username || 'Guest')" 
          @close="showChat = false"
        />
      </aside>
    </Transition>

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
const { width } = useWindowSize()
const showChat = ref(width.value > 1024)
const unreadCount = ref(0)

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

  signaling.on('join-request', (msg) => {
    pendingRequests.value.push({ from: msg.from, username: msg.payload.username })
  })

  signaling.on('join-approved', (msg) => {
    if (!isAuthenticated.value) {
      // Logic for anon user to join room state
    }
  })

  signaling.on('join-rejected', () => {
    alert('Your join request was rejected.')
    router.push('/')
  })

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
  } else {
    const screenStream = await startScreenShare()
    const screenTrack = screenStream.getVideoTracks()[0]
    
    if (screenTrack) {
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
.room-layout {
  display: flex;
  height: 100vh;
  width: 100vw;
  background-color: var(--bg-app);
  overflow: hidden;
  position: relative;
}

.main-stage {
  flex: 1;
  display: flex;
  flex-direction: column;
  position: relative;
  transition: all 0.3s var(--ease);
}

.stage-header {
  position: absolute;
  top: var(--ui-padding);
  left: var(--ui-padding);
  right: var(--ui-padding);
  z-index: 10;
  display: flex;
  justify-content: space-between;
  align-items: center;
  pointer-events: none;
}

.header-left, .header-right {
  display: flex;
  align-items: center;
  gap: 1rem;
  pointer-events: auto;
}

.room-title h2 {
  font-size: 1rem;
  font-weight: 700;
  color: white;
  text-shadow: 0 2px 4px rgba(0,0,0,0.5);
}

.badge {
  font-size: 0.65rem;
  text-transform: uppercase;
  font-weight: 800;
  letter-spacing: 0.05em;
  color: var(--brand-secondary);
}

.participant-stack {
  display: flex;
  align-items: center;
}

.mini-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.75rem;
  font-weight: 700;
  margin-left: -12px;
  border: 2px solid var(--bg-app);
  background: var(--brand-primary);
  color: white;
}

.mini-avatar.more {
  background: var(--bg-surface);
  color: var(--text-dim);
}

.chat-toggle {
  position: relative;
}

.badge-dot {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 8px;
  height: 8px;
  background: var(--danger);
  border-radius: 50%;
  border: 2px solid var(--bg-card);
}

.video-container {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

@media (max-width: 768px) {
  .video-container {
    display: block; /* Allow children to scroll naturally */
    overflow-y: auto;
    position: relative;
  }
}

.chat-sidebar {
  width: 350px;
  margin: var(--ui-padding);
  margin-left: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  z-index: 20;
}

@media (max-width: 1024px) {
  .chat-sidebar {
    position: absolute;
    top: 0;
    right: 0;
    bottom: 0;
    width: 100%;
    max-width: 400px;
    margin: 0;
    border-radius: 0;
    border: none;
    border-left: 1px solid var(--bg-elevated);
    box-shadow: -10px 0 30px rgba(0,0,0,0.5);
  }
}

@media (max-width: 640px) {
  .room-layout.chat-open .main-stage {
    opacity: 0.2;
    pointer-events: none;
  }
}

/* Transitions */
.slide-right-enter-active,
.slide-right-leave-active {
  transition: all 0.3s var(--ease);
}

.slide-right-enter-from,
.slide-right-leave-to {
  transform: translateX(100%);
  opacity: 0;
}
</style>
