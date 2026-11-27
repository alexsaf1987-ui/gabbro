import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { ApiError } from '../../shared/api/client'
import { adminLogin, adminLogout, adminMe } from './api'
import type { AdminUser } from './types'

export type AdminSessionStatus = 'loading' | 'ready' | 'unauthorized'

export interface AdminSessionValue {
  admin: AdminUser | null
  status: AdminSessionStatus
  login: (username: string, password: string) => Promise<void>
  logout: () => Promise<void>
}

export const AdminSessionContext = createContext<AdminSessionValue | null>(null)

/** Провайдер сессии админки: единая проверка GET /api/admin/me (§6.3). */
export function AdminSessionProvider({ children }: { children: ReactNode }) {
  const [admin, setAdmin] = useState<AdminUser | null>(null)
  const [status, setStatus] = useState<AdminSessionStatus>('loading')

  useEffect(() => {
    const controller = new AbortController()
    adminMe(controller.signal)
      .then((user) => {
        setAdmin(user)
        setStatus('ready')
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setAdmin(null)
          setStatus('unauthorized')
        }
      })
    return () => controller.abort()
  }, [])

  const login = useCallback(async (username: string, password: string) => {
    const user = await adminLogin(username, password)
    setAdmin(user)
    setStatus('ready')
  }, [])

  const logout = useCallback(async () => {
    try {
      await adminLogout()
    } catch (error) {
      // Сессия могла истечь — для UI это тот же результат: выходим из админки.
      if (!(error instanceof ApiError)) throw error
    }
    setAdmin(null)
    setStatus('unauthorized')
  }, [])

  const value = useMemo(() => ({ admin, status, login, logout }), [admin, status, login, logout])
  return <AdminSessionContext.Provider value={value}>{children}</AdminSessionContext.Provider>
}

/** Хук сессии админки (только внутри AdminSessionProvider). */
export function useAdminSession(): AdminSessionValue {
  const value = useContext(AdminSessionContext)
  if (value === null) {
    throw new Error('useAdminSession вне AdminSessionProvider')
  }
  return value
}

/** Guard: неавторизованных уводит на /admin/login (§22). */
export function AdminGuard({ children }: { children: ReactNode }) {
  const { status } = useAdminSession()
  if (status === 'loading') {
    return (
      <div className="admin-status" role="status">
        Проверка сессии…
      </div>
    )
  }
  if (status === 'unauthorized') {
    return <Navigate to="/admin/login" replace />
  }
  return <>{children}</>
}