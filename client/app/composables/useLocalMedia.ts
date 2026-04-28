const localStream = ref<MediaStream | null>(null)
const isMuted = ref(false)
const isVideoOff = ref(false)
const isScreenSharing = ref(false)

export const useLocalMedia = () => {

  const startMedia = async () => {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: {
          width: { ideal: 1280 },
          height: { ideal: 720 },
          facingMode: 'user'
        },
        audio: true
      })
      localStream.value = stream
      return stream
    } catch (err) {
      console.error('Error accessing media devices:', err)
      throw err
    }
  }

  const toggleMute = () => {
    if (localStream.value) {
      localStream.value.getAudioTracks().forEach(track => {
        track.enabled = !track.enabled
      })
      isMuted.value = !localStream.value.getAudioTracks()[0]?.enabled
    }
  }

  const toggleVideo = () => {
    if (localStream.value) {
      localStream.value.getVideoTracks().forEach(track => {
        track.enabled = !track.enabled
      })
      isVideoOff.value = !localStream.value.getVideoTracks()[0]?.enabled
    }
  }

  const startScreenShare = async () => {
    try {
      const stream = await navigator.mediaDevices.getDisplayMedia({
        video: true,
        audio: true
      })
      isScreenSharing.value = true
      
      // Handle stop screen share from browser UI
      const videoTrack = stream.getVideoTracks()[0]
      if (videoTrack) {
        videoTrack.onended = () => {
          stopScreenShare()
        }
      }
      
      return stream
    } catch (err) {
      console.error('Error accessing display media:', err)
      throw err
    }
  }

  const stopScreenShare = () => {
    isScreenSharing.value = false
    // Implementation for switching back to camera will be in useMesh
  }

  const stopMedia = () => {
    if (localStream.value) {
      localStream.value.getTracks().forEach(track => track.stop())
      localStream.value = null
    }
  }

  return {
    localStream,
    isMuted,
    isVideoOff,
    isScreenSharing,
    startMedia,
    toggleMute,
    toggleVideo,
    startScreenShare,
    stopScreenShare,
    stopMedia
  }
}
