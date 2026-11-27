import { useState, type FormEvent } from 'react'
import { Navigate } from 'react-router-dom'
import { useAdminSession } from '../../features/admin/session'
import { describeAdminError } from '../../features/admin/lib/errors'

/** Вход в админку (API.md §6.1). Пароль не хранится нигде в frontend (§22). */
export function AdminLoginPage() {
  const { status, login } = useAdminSession()
  const [username, setUsername] = useState('admin')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  if (status === 'ready') {
    return <Navigate to="/admin" replace />
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    if (submitting) return
    setError('')
    setSubmitting(true)
    try {
      await login(username.trim(), password)
    } catch (loginError) {
      setError(describeAdminError(loginError))
      setSubmitting(false)
    }
  }

  return (
    <div className="admin-login">
      <form className="admin-login__card" onSubmit={handleSubmit} noValidate>
        <h1>Вход в админку</h1>
        <p className="admin-login__lead">Раздел доступен только администратору.</p>

        <div className="admin-field">
          <label htmlFor="admin-username">Логин</label>
          <input
            id="admin-username"
            type="text"
            autoComplete="username"
            value={username}
            onChange={(event) => setUsername(event.target.value)}
          />
        </div>

        <div className="admin-field">
          <label htmlFor="admin-password">Пароль</label>
          <input
            id="admin-password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
          />
        </div>

        {error && (
          <div className="admin-error" role="alert">
            {error}
          </div>
        )}

        <button type="submit" className="button button--primary admin-login__submit" disabled={submitting}>
          {submitting ? 'Проверяем…' : 'Войти'}
        </button>
      </form>
    </div>
  )
}