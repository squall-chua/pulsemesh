

const ICE_SERVERS = [
  { urls: 'stun:stun.l.google.com:19302' },
  { urls: 'stun:stun1.l.google.com:19302' },
]

export const useMesh = (roomId: string, localStream: Ref<MediaStream | null>) => {
  const meshStore = useMeshStore()
  const signaling = useSignaling()
  const pcs = new Map<string, RTCPeerConnection>()
  const candidateBuffer = new Map<string, RTCIceCandidateInit[]>()
  
  const createPC = (peerId: string, username: string, isOfferor: boolean, onPC?: (pc: RTCPeerConnection) => void) => {
    if (pcs.has(peerId)) {
      console.log(`Using existing PC for peer ${peerId}`)
      return pcs.get(peerId)!
    }

    console.log(`Creating new PC for peer ${peerId} (isOfferor: ${isOfferor})`)
    const pc = new RTCPeerConnection({ iceServers: ICE_SERVERS })
    pcs.set(peerId, pc)
    meshStore.addPeer(peerId, username)

    // Add local tracks
    if (localStream.value) {
      console.log(`Adding ${localStream.value.getTracks().length} tracks to PC ${peerId}`)
      localStream.value.getTracks().forEach(track => {
        pc.addTrack(track, localStream.value!)
      })
    }

    pc.onicecandidate = (event) => {
      if (event.candidate) {
        signaling.send({
          type: 'ice-candidate',
          to: peerId,
          roomId,
          payload: event.candidate
        })
      }
    }

    pc.ontrack = (event) => {
      console.log(`Received remote track from ${peerId}`)
      if (event.streams && event.streams[0]) {
        meshStore.updatePeerStream(peerId, event.streams[0])
      }
    }

    pc.oniceconnectionstatechange = () => {
      console.log(`ICE connection state with ${peerId}: ${pc.iceConnectionState}`)
      meshStore.updatePeerState(peerId, pc.iceConnectionState)
    }

    pc.onconnectionstatechange = () => {
      console.log(`Connection state with ${peerId}: ${pc.connectionState}`)
    }

    pc.onsignalingstatechange = () => {
      console.log(`Signaling state with ${peerId}: ${pc.signalingState}`)
    }

    // Call configuration hook (e.g. to setup DataChannels)
    if (onPC) {
      console.log(`Calling onPC hook for ${peerId}`)
      onPC(pc)
    }

    if (isOfferor) {
      pc.onnegotiationneeded = async () => {
        try {
          console.log(`Negotiation needed for ${peerId}`)
          const offer = await pc.createOffer()
          await pc.setLocalDescription(offer)
          signaling.send({
            type: 'offer',
            to: peerId,
            roomId,
            payload: offer
          })
        } catch (err) {
          console.error('Error creating offer:', err)
        }
      }
      
      // Manually trigger the first negotiation in case onnegotiationneeded doesn't fire
      // We do this in the next tick to ensure onPC has finished
      setTimeout(() => {
        if (pc.signalingState === 'stable') {
          pc.onnegotiationneeded!(new Event('negotiationneeded'))
        }
      }, 100)
    }

    return pc
  }

  const handleOffer = async (from: string, offer: RTCSessionDescriptionInit, onPC?: (pc: RTCPeerConnection) => void) => {
    const pc = createPC(from, 'Remote Peer', false, onPC)
    await pc.setRemoteDescription(new RTCSessionDescription(offer))
    
    // Apply buffered candidates
    const buffered = candidateBuffer.get(from) || []
    for (const cand of buffered) {
      await pc.addIceCandidate(new RTCIceCandidate(cand))
    }
    candidateBuffer.delete(from)

    const answer = await pc.createAnswer()
    await pc.setLocalDescription(answer)
    signaling.send({
      type: 'answer',
      to: from,
      roomId,
      payload: answer
    })
  }

  const handleAnswer = async (from: string, answer: RTCSessionDescriptionInit) => {
    const pc = pcs.get(from)
    if (pc) {
      await pc.setRemoteDescription(new RTCSessionDescription(answer))
      
      // Apply buffered candidates
      const buffered = candidateBuffer.get(from) || []
      for (const cand of buffered) {
        await pc.addIceCandidate(new RTCIceCandidate(cand))
      }
      candidateBuffer.delete(from)
    }
  }

  const handleCandidate = async (from: string, candidate: RTCIceCandidateInit) => {
    const pc = pcs.get(from)
    if (!pc) return

    try {
      if (pc.remoteDescription) {
        await pc.addIceCandidate(new RTCIceCandidate(candidate))
      } else {
        console.log(`Buffering ICE candidate from ${from}`)
        const buffer = candidateBuffer.get(from) || []
        buffer.push(candidate)
        candidateBuffer.set(from, buffer)
      }
    } catch (err) {
      console.error(`Error adding ICE candidate from ${from}:`, err)
    }
  }

  const cleanup = () => {
    pcs.forEach(pc => pc.close())
    pcs.clear()
    meshStore.clear()
  }

  return {
    pcs,
    createPC,
    handleOffer,
    handleAnswer,
    handleCandidate,
    cleanup
  }
}
