import { useState, useEffect } from 'react'
import { motion, AnimatePresence } from 'motion/react'
import { Bell, Wifi, WifiOff, Send, CircleCheck, Sparkles, UserRound } from 'lucide-react'
import { useNotifications } from './hooks/use-notifications'
import { cn } from './lib/utils'

export default function App() {
  const [userId, setUserId] = useState(() => crypto.randomUUID())
  const [activeUserId, setActiveUserId] = useState('')

  const {
    notifications,
    isConnected,
    isConnecting,
    connect,
    disconnect,
    markAsRead,
    createNotification,
  } = useNotifications(activeUserId)

  useEffect(() => {
    if (activeUserId) {
      connect()
    }
    return () => {
      disconnect()
    }
  }, [activeUserId, connect, disconnect])

  const handleConnect = (e) => {
    e.preventDefault()
    if (isConnected && activeUserId === userId) {
      disconnect()
      setActiveUserId('')
    } else {
      setActiveUserId(userId)
    }
  }

  const handleSimulateNotification = () => {
    createNotification({
      kind: 'message',
      title: 'New Message',
      body: 'Hey! Just checking in to see how the new system is working.',
    })
  }

  const unreadCount = notifications.filter((n) => !n.readAt).length

  return (
    <div className="w-full max-w-[420px] mx-auto pt-10 pb-20 px-4">
      {/* Header */}
      <motion.div
        initial={{ y: -20, opacity: 0 }}
        animate={{ y: 0, opacity: 1 }}
        transition={{ type: 'spring', stiffness: 400, damping: 30 }}
        className="mb-8"
      >
        <div className="flex items-center gap-4 mb-2">
          <div className="bg-accent text-white p-3 rounded-full shadow-[0_4px_16px_rgba(255,90,95,0.3)]">
            <Bell className="w-6 h-6" />
          </div>
          <h1 className="text-3xl font-bold tracking-tight text-foreground">Updates</h1>
        </div>
        <p className="text-foreground-muted pl-[52px]">Stay in the loop, in real-time.</p>
      </motion.div>

      {/* Connection Card */}
      <motion.div
        initial={{ y: 20, opacity: 0 }}
        animate={{ y: 0, opacity: 1 }}
        transition={{ type: 'spring', stiffness: 400, damping: 30, delay: 0.1 }}
        className="bg-surface p-6 rounded-[32px] shadow-[0_8px_32px_rgba(0,0,0,0.03)] border border-surface-muted mb-6"
      >
        <form onSubmit={handleConnect} className="flex flex-col gap-4">
          <div>
            <label className="text-sm font-bold text-foreground-muted ml-2 mb-1 block">
              Subscriber ID
            </label>
            <div className="flex gap-2">
              <div className="relative flex-1">
                <div className="absolute inset-y-0 left-4 flex items-center pointer-events-none text-foreground-muted">
                  <UserRound className="w-4 h-4" />
                </div>
                <input
                  type="text"
                  value={userId}
                  onChange={(e) => setUserId(e.target.value)}
                  disabled={isConnected}
                  className="w-full bg-surface-muted pl-11 pr-4 py-3 rounded-full text-base font-mono text-sm focus:outline-none focus:ring-2 focus:ring-accent/20 transition-all disabled:opacity-60"
                  placeholder="Enter UUID"
                />
              </div>
              <button
                type="button"
                onClick={() => setUserId(crypto.randomUUID())}
                disabled={isConnected}
                className="px-4 py-3 rounded-full bg-surface-muted text-foreground-muted font-bold text-xs hover:bg-[#EBE7E1] transition-colors active:scale-95 disabled:opacity-60 whitespace-nowrap"
              >
                Generate
              </button>
            </div>
          </div>

          <button
            type="submit"
            className={cn(
              'w-full py-3.5 rounded-full font-bold text-[15px] flex items-center justify-center gap-2 transition-all active:scale-[0.97]',
              isConnected
                ? 'bg-surface-muted text-foreground hover:bg-[#EBE7E1]'
                : 'bg-accent text-white hover:bg-accent-hover shadow-[0_4px_12px_rgba(255,90,95,0.25)]'
            )}
          >
            {isConnecting ? (
              <span className="flex items-center gap-2">
                <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                Connecting...
              </span>
            ) : isConnected ? (
              <>
                <WifiOff className="w-4 h-4" /> Disconnect
              </>
            ) : (
              <>
                <Wifi className="w-4 h-4" /> Connect to Stream
              </>
            )}
          </button>
        </form>

        <AnimatePresence>
          {isConnected && (
            <motion.div
              initial={{ height: 0, opacity: 0, marginTop: 0 }}
              animate={{ height: 'auto', opacity: 1, marginTop: 16 }}
              exit={{ height: 0, opacity: 0, marginTop: 0 }}
              className="overflow-hidden"
            >
              <div className="flex items-center justify-between bg-[#F2FCE8] text-[#3E7B15] px-4 py-3 rounded-2xl">
                <div className="flex items-center gap-2 font-medium text-sm">
                  <div className="relative flex h-2.5 w-2.5">
                    <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-[#52A31C] opacity-50" />
                    <span className="relative inline-flex rounded-full h-2.5 w-2.5 bg-[#52A31C]" />
                  </div>
                  Live connection active
                </div>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </motion.div>

      {/* Simulate Button */}
      <AnimatePresence>
        {isConnected && (
          <motion.div
            initial={{ y: 20, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            exit={{ y: 10, opacity: 0 }}
            className="mb-8"
          >
            <button
              onClick={handleSimulateNotification}
              className="w-full bg-surface py-4 rounded-[28px] border border-dashed border-[#DCD6CE] text-foreground font-bold hover:border-accent/50 hover:bg-surface-muted transition-colors active:scale-[0.98] flex items-center justify-center gap-2"
            >
              <Send className="w-4 h-4 text-accent" />
              Simulate Database Insert
            </button>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Feed */}
      <div className="mb-4 flex items-center justify-between px-2">
        <h2 className="font-bold text-lg text-foreground">Recent</h2>
        {unreadCount > 0 && (
          <span className="bg-accent/10 text-accent font-bold text-xs px-2.5 py-1 rounded-full">
            {unreadCount} new
          </span>
        )}
      </div>

      <div className="space-y-3">
        <AnimatePresence mode="popLayout">
          {notifications.map((notif) => (
            <NotificationItem key={notif.id} notification={notif} onRead={markAsRead} />
          ))}
          {notifications.length === 0 && (
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              className="text-center py-12"
            >
              <div className="w-16 h-16 bg-surface-muted rounded-full flex items-center justify-center mx-auto mb-4">
                <Sparkles className="w-6 h-6 text-foreground-muted" />
              </div>
              <p className="font-bold text-foreground">You&apos;re all caught up!</p>
              <p className="text-foreground-muted text-sm mt-1">No new notifications.</p>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  )
}

function NotificationItem({ notification, onRead }) {
  const isUnread = !notification.readAt

  return (
    <motion.div
      layout
      initial={{ opacity: 0, scale: 0.95, y: 10 }}
      animate={{ opacity: 1, scale: 1, y: 0 }}
      exit={{ opacity: 0, scale: 0.95, filter: 'blur(4px)' }}
      transition={{ type: 'spring', stiffness: 500, damping: 35 }}
      className={cn(
        'relative p-5 rounded-[28px] transition-colors border',
        isUnread
          ? 'bg-white border-transparent shadow-[0_4px_24px_rgba(0,0,0,0.04)]'
          : 'bg-surface-muted border-transparent'
      )}
    >
      <div className="flex gap-4">
        <div className="mt-0.5">
          {isUnread ? (
            <div className="w-2.5 h-2.5 rounded-full bg-accent mt-2" />
          ) : (
            <div className="w-2.5 h-2.5 rounded-full bg-foreground-muted/30 mt-2" />
          )}
        </div>

        <div className="flex-1 min-w-0">
          <div className="flex items-start justify-between gap-2 mb-1">
            <h3
              className={cn(
                'font-bold text-[15px] truncate',
                isUnread ? 'text-foreground' : 'text-foreground-muted'
              )}
            >
              {notification.title}
            </h3>
            <span className="text-xs font-medium text-foreground-muted whitespace-nowrap mt-0.5">
              {new Date(notification.createdAt).toLocaleTimeString([], {
                hour: '2-digit',
                minute: '2-digit',
              })}
            </span>
          </div>
          <p
            className={cn(
              'text-[14px] leading-relaxed',
              isUnread ? 'text-foreground/80' : 'text-foreground-muted'
            )}
          >
            {notification.body}
          </p>

          <AnimatePresence>
            {isUnread && (
              <motion.div
                initial={{ height: 0, opacity: 0 }}
                animate={{ height: 'auto', opacity: 1 }}
                exit={{ height: 0, opacity: 0 }}
                className="overflow-hidden"
              >
                <div className="pt-3 flex">
                  <button
                    onClick={() => onRead(notification.id)}
                    className="flex items-center gap-1.5 text-xs font-bold text-accent hover:text-accent-hover bg-accent/5 hover:bg-accent/10 px-3 py-1.5 rounded-full transition-colors active:scale-95"
                  >
                    <CircleCheck className="w-3.5 h-3.5" />
                    Mark as read
                  </button>
                </div>
              </motion.div>
            )}
          </AnimatePresence>
        </div>
      </div>
    </motion.div>
  )
}
