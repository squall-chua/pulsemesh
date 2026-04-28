export const useDataChannel = () => {
  const chatStore = useChatStore()
  const dcs = new Map<string, RTCDataChannel>()

  const setupDataChannel = (peerId: string, pc: RTCPeerConnection, isOfferor: boolean) => {
    console.log(`Setting up data channel for ${peerId} (isOfferor: ${isOfferor})`)
    
    if (isOfferor) {
      const dc = pc.createDataChannel('chat')
      setupHandlers(peerId, dc)
      dcs.set(peerId, dc)
    } else {
      // For answerer, we wait for the channel to be created by the offeror
      pc.ondatachannel = (event) => {
        const dc = event.channel
        console.log(`Data channel received from ${peerId}: ${dc.label}`)
        if (dc.label === 'chat') {
          setupHandlers(peerId, dc)
          dcs.set(peerId, dc)
        }
      }
    }
  }

  const setupHandlers = (peerId: string, dc: RTCDataChannel) => {
    dc.onopen = () => {
      console.log(`Data channel to ${peerId} is now OPEN`)
    }
    
    dc.onclose = () => {
      console.log(`Data channel to ${peerId} is now CLOSED`)
      dcs.delete(peerId)
    }

    dc.onerror = (err) => {
      console.error(`Data channel error with ${peerId}:`, err)
    }

    dc.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        console.log(`Received P2P message from ${peerId}:`, data)
        chatStore.addMessage({
          from: peerId,
          username: data.username,
          text: data.text,
          timestamp: Date.now()
        })
      } catch (err) {
        console.error('Failed to parse P2P message:', err)
      }
    }
  }

  const broadcastMessage = (text: string, myUsername: string) => {
    const payload = JSON.stringify({ text, username: myUsername })
    let sentCount = 0
    
    console.log(`Broadcasting to ${dcs.size} data channels...`)
    
    dcs.forEach((dc, peerId) => {
      console.log(`Channel to ${peerId} state: ${dc.readyState}`)
      if (dc.readyState === 'open') {
        dc.send(payload)
        sentCount++
      } else {
        console.warn(`Data channel to ${peerId} is not open (state: ${dc.readyState})`)
      }
    })
    
    chatStore.addMessage({
      from: 'me',
      username: myUsername,
      text,
      timestamp: Date.now()
    })
    
    return sentCount
  }

  const cleanup = () => {
    dcs.forEach(dc => dc.close())
    dcs.clear()
    chatStore.clear()
  }

  return {
    setupDataChannel,
    broadcastMessage,
    cleanup,
    activeChannels: computed(() => Array.from(dcs.keys()))
  }
}
