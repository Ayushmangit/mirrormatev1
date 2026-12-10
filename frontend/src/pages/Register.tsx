import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { Link, useNavigate } from 'react-router-dom'
import { authService } from '../services/authService'
import { toApiError } from '../services/http'
import { login } from '../store/authSlice'
import { useAppDispatch } from '../store/hooks'
import type { RegisterRequest } from '../types/api'
import { normalizeHandle } from '../utils/format'
import { handleDirectory } from '../utils/storage'

export default function Register() {
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const { register, handleSubmit, formState: { errors } } = useForm<RegisterRequest>()

  const submit = handleSubmit(async (v) => {
    setLoading(true)
    setError(null)
    const handle = normalizeHandle(v.handle)
    const email = v.email.trim()
    try {
      await authService.register({ handle, email, password: v.password })
    } catch (e) {
      setError(toApiError(e).message)
      setLoading(false)
      return
    }
    handleDirectory.remember(email, handle)
    const res = await dispatch(login({ email, password: v.password }))
    setLoading(false)
    navigate(login.fulfilled.match(res) ? '/home' : '/login', { replace: true })
  })

  return (
    <main>
      <h1>Sign up</h1>
      <form onSubmit={submit} noValidate>
        <p>
          <label>Handle<br />
            <input autoComplete="username"
              {...register('handle', { required: 'Handle is required', maxLength: { value: 100, message: 'At most 100 characters' }, validate: (x) => !/\s/.test(x.trim()) || 'No spaces allowed' })} />
          </label>
          {errors.handle && <><br /><small role="alert">{errors.handle.message}</small></>}
        </p>
        <p>
          <label>Email<br />
            <input type="email" autoComplete="email"
              {...register('email', { required: 'Email is required', maxLength: { value: 255, message: 'Email is too long' }, pattern: { value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/, message: 'Enter a valid email' } })} />
          </label>
          {errors.email && <><br /><small role="alert">{errors.email.message}</small></>}
        </p>
        <p>
          <label>Password<br />
            <input type="password" autoComplete="new-password"
              {...register('password', { required: 'Password is required', minLength: { value: 3, message: 'At least 3 characters' }, maxLength: { value: 72, message: 'At most 72 characters' } })} />
          </label>
          {errors.password && <><br /><small role="alert">{errors.password.message}</small></>}
        </p>
        {error && <p role="alert">{error}</p>}
        <button type="submit" disabled={loading}>{loading ? 'Creating...' : 'Create account'}</button>
      </form>
      <p>Have an account? <Link to="/login">Log in</Link></p>
    </main>
  )
}
