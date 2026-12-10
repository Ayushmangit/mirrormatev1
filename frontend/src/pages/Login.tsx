import { useForm } from 'react-hook-form'
import { Link, useNavigate } from 'react-router-dom'
import { useAppDispatch, useAppSelector } from '../store/hooks'
import { login } from '../store/authSlice'
import type { LoginRequest } from '../types/api'

export default function Login() {
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const { status, error } = useAppSelector((s) => s.auth)
  const { register, handleSubmit, formState: { errors } } = useForm<LoginRequest>()

  const submit = handleSubmit(async (v) => {
    const res = await dispatch(login({ email: v.email.trim(), password: v.password }))
    if (login.fulfilled.match(res)) navigate('/home', { replace: true })
  })

  return (
    <main>
      <h1>Log in</h1>
      <form onSubmit={submit} noValidate>
        <p>
          <label>Email<br />
            <input type="email" autoComplete="email"
              {...register('email', { required: 'Email is required', pattern: { value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/, message: 'Enter a valid email' } })} />
          </label>
          {errors.email && <><br /><small role="alert">{errors.email.message}</small></>}
        </p>
        <p>
          <label>Password<br />
            <input type="password" autoComplete="current-password"
              {...register('password', { required: 'Password is required', minLength: { value: 3, message: 'At least 3 characters' }, maxLength: { value: 72, message: 'At most 72 characters' } })} />
          </label>
          {errors.password && <><br /><small role="alert">{errors.password.message}</small></>}
        </p>
        {error && <p role="alert">{error}</p>}
        <button type="submit" disabled={status === 'loading'}>{status === 'loading' ? 'Logging in...' : 'Log in'}</button>
      </form>
      <p>No account? <Link to="/register">Sign up</Link></p>
    </main>
  )
}
