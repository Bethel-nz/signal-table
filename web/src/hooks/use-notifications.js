import { useState, useCallback, useRef } from 'react'

export function useNotifications(userId) {
  const [notifications, setNotifications] = useState([])
  const [isConnected, setIsConnected] = useState(false)
  const [isConnecting, setIsConnecting] = useState(false)
  const eventSourceRef = useRef(null)

  const connect = useCallback(() => {
    if (!userId) return
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
      eventSourceRef.current = null
    }

    setIsConnecting(true)
    const es = new EventSource(`/api/users/${userId}/events`)
    eventSourceRef.current = es

    es.addEventListener('snapshot', (e) => {
      const items = JSON.parse(e.data)
      setNotifications(items)
      setIsConnected(true)
      setIsConnecting(false)
    })

    es.addEventListener('notification', (e) => {
      const n = JSON.parse(e.data)
      setNotifications((prev) => {
        const idx = prev.findIndex((x) => x.id === n.id)
        if (idx >= 0) {
          const next = [...prev]
          next[idx] = n
          return next
        }
        return [n, ...prev]
      })
      setIsConnected(true)
      setIsConnecting(false)
    })

    es.onerror = () => {
      if (es.readyState === EventSource.CONNECTING) {
        setIsConnecting(true)
      } else {
        setIsConnected(false)
        setIsConnecting(false)
      }
    }
  }, [userId])

  const disconnect = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
      eventSourceRef.current = null
    }
    setIsConnected(false)
    setIsConnecting(false)
  }, [])

  const markAsRead = useCallback(async (id) => {
    if (!userId) return
    await fetch(`/api/notifications/${id}/read?userId=${userId}`, { method: 'PATCH' })
  }, [userId])

  const createNotification = useCallback(async (data) => {
    if (!userId || !isConnected) return
    await fetch('/api/notifications', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ userId, ...data }),
    })
  }, [userId, isConnected])

  return {
    notifications,
    isConnected,
    isConnecting,
    connect,
    disconnect,
    markAsRead,
    createNotification,
  }
}
