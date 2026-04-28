type SignalMessage = {
  type: string
  from: string
  to?: string
  roomId: string
  payload?: any
}

const socket = ref<WebSocket | null>(null)
const isConnected = ref(false)
const listeners = new Map<string, ((msg: SignalMessage) => void)[]>()

export const useSignaling = () => {
  const config = useRuntimeConfig()

  const connect = (roomId: string, token?: string, name?: string) => {
    return new Promise((resolve, reject) => {
      let url = `${config.public.wsBase}?roomId=${roomId}`
      if (token) url += `&token=${token}`
      if (name) url += `&name=${name}`

      const ws = new WebSocket(url)
      
      ws.onopen = () => {
        isConnected.value = true
        socket.value = ws
        resolve(ws)
      }

      ws.onmessage = (event) => {
        const msg: SignalMessage = JSON.parse(event.data)
        const typeListeners = listeners.get(msg.type)
        if (typeListeners) {
          typeListeners.forEach(cb => cb(msg))
        }
      }

      ws.onclose = () => {
        isConnected.value = false
        socket.value = null
      }

      ws.onerror = (err) => {
        reject(err)
      }
    })
  }

  const send = (msg: Omit<SignalMessage, 'from'>) => {
    if (socket.value && isConnected.value) {
      console.log(`Sending signaling message: ${msg.type} to ${msg.to || 'broadcast'}`)
      socket.value.send(JSON.stringify(msg))
    } else {
      console.warn(`Cannot send signaling message: ${msg.type}. Socket connected: ${isConnected.value}`)
    }
  }

  const on = (type: string, callback: (msg: SignalMessage) => void) => {
    if (!listeners.has(type)) {
      listeners.set(type, [])
    }
    listeners.get(type)?.push(callback)
  }

  const off = (type: string, callback: (msg: SignalMessage) => void) => {
    const typeListeners = listeners.get(type)
    if (typeListeners) {
      const idx = typeListeners.indexOf(callback)
      if (idx !== -1) {
        typeListeners.splice(idx, 1)
      }
    }
  }

  const disconnect = () => {
    if (socket.value) {
      socket.value.close()
      socket.value = null
    }
    isConnected.value = false
    listeners.clear()
  }

  return {
    isConnected,
    connect,
    send,
    on,
    off,
    disconnect
  }
}
