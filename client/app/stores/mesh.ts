import { defineStore } from 'pinia'

export type PeerState = {
  id: string
  username: string
  stream: MediaStream | null
  connectionState: RTCIceConnectionState
}

export const useMeshStore = defineStore('mesh', () => {
  const peers = ref<Map<string, PeerState>>(new Map())
  
  const addPeer = (id: string, username: string) => {
    peers.value.set(id, {
      id,
      username,
      stream: null,
      connectionState: 'new'
    })
  }

  const removePeer = (id: string) => {
    peers.value.delete(id)
  }

  const updatePeerStream = (id: string, stream: MediaStream) => {
    const peer = peers.value.get(id)
    if (peer) {
      peer.stream = stream
    }
  }

  const updatePeerState = (id: string, state: RTCIceConnectionState) => {
    const peer = peers.value.get(id)
    if (peer) {
      peer.connectionState = state
    }
  }

  const clear = () => {
    peers.value.clear()
  }

  return {
    peers: computed(() => Array.from(peers.value.values())),
    addPeer,
    removePeer,
    updatePeerStream,
    updatePeerState,
    clear
  }
})
