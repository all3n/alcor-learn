import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { actAsStore, api, tokenStore, type LinkedAccount, type User } from './api/client'

type AuthValue = {
  user: User | null // Actual logged-in actor
  activeUser: User | null // Current perspective user (self or linked child)
  actAsPermission: 'self' | 'guardian' | 'viewer'
  canWrite: boolean
  linkedChildren: LinkedAccount[]
  loading: boolean
  signIn: (username: string, password: string) => Promise<void>
  signOut: () => void
  refreshAuth: () => Promise<void>
  switchPerspective: (targetUserId: number | null) => Promise<void>
}

const AuthContext = createContext<AuthValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [activeUser, setActiveUser] = useState<User | null>(null)
  const [linkedAccounts, setLinkedAccounts] = useState<LinkedAccount[]>([])
  const [loading, setLoading] = useState(Boolean(tokenStore.get()))
  const queryClient = useQueryClient()

  const loadState = useCallback(async () => {
    if (!tokenStore.get()) {
      setLoading(false)
      return
    }
    try {
      const [actor, links] = await Promise.all([api.me(true), api.linkedAccounts().catch(() => [])])
      setUser(actor)
      setLinkedAccounts(links)
      const storedActAs = actAsStore.get()
      if (storedActAs && storedActAs !== actor.id) {
        try {
          const target = await api.me(false)
          setActiveUser(target)
        } catch {
          actAsStore.set(null)
          setActiveUser(actor)
        }
      } else {
        actAsStore.set(null)
        setActiveUser(actor)
      }
    } catch {
      tokenStore.clear()
      setUser(null)
      setActiveUser(null)
      setLinkedAccounts([])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadState()
  }, [loadState])

  const linkedChildren = useMemo(
    () => linkedAccounts.filter((item) => item.direction === 'child'),
    [linkedAccounts],
  )

  const actAsPermission = useMemo<'self' | 'guardian' | 'viewer'>(() => {
    if (!user || !activeUser || user.id === activeUser.id) return 'self'
    const found = linkedChildren.find((item) => item.user.id === activeUser.id)
    if (found) return found.permission
    return user.role === 'admin' ? 'guardian' : 'viewer'
  }, [activeUser, linkedChildren, user])

  const canWrite = actAsPermission === 'self' || actAsPermission === 'guardian'

  const value = useMemo<AuthValue>(() => ({
    user,
    activeUser: activeUser || user,
    actAsPermission,
    canWrite,
    linkedChildren,
    loading,
    async signIn(username, password) {
      const result = await api.login({ username, password })
      tokenStore.set(result.access_token)
      actAsStore.set(null)
      setUser(result.user)
      setActiveUser(result.user)
      const links = await api.linkedAccounts().catch(() => [])
      setLinkedAccounts(links)
      queryClient.clear()
    },
    signOut() {
      tokenStore.clear()
      setUser(null)
      setActiveUser(null)
      setLinkedAccounts([])
      queryClient.clear()
    },
    async refreshAuth() {
      await loadState()
      await queryClient.invalidateQueries()
    },
    async switchPerspective(targetUserId) {
      if (!user || !targetUserId || targetUserId === user.id) {
        actAsStore.set(null)
        const freshSelf = await api.me(true)
        setUser(freshSelf)
        setActiveUser(freshSelf)
      } else {
        actAsStore.set(targetUserId)
        const target = await api.me(false)
        setActiveUser(target)
      }
      await queryClient.invalidateQueries()
    },
  }), [actAsPermission, activeUser, canWrite, linkedChildren, loadState, loading, queryClient, user])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const value = useContext(AuthContext)
  if (!value) throw new Error('AuthProvider is missing')
  return value
}
