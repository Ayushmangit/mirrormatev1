
import { useForm } from 'react-hook-form'
import { Link, useNavigate } from 'react-router-dom'
import { useAppDispatch, useAppSelector } from '../store/hooks'
import { login } from '../store/authSlice'
import type { LoginRequest } from '../types/api'
import { ArrowRight } from 'lucide-react'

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
    <main className="auth-page">
      <Link to="/" className="brand auth-brand"><span className="brand-mark">M</span><span>Mirrormate</span></Link>

      <div className="auth-layout">
        <section className="auth-story">
          <span className="eyebrow">A LITTLE CLOSER, EVERY DAY</span>
          <h1>Every workplace has a story. What's yours?</h1>
          <p>Meet thoughtful people, trade perspective, and make room for what comes next.</p>
          <div className="auth-story-note">
            <span>Find your people.<br />
              <strong>Keep your perspective.</strong>
            </span>
          </div>
        </section>

        <section className="surface auth-card">

          <span className="eyebrow">WELCOME BACK TO TRANSPARENCY</span><h2>Sign in to Mirrormate</h2><p className="auth-subtitle">Pick up where your community left off.</p>

          <form onSubmit={submit} noValidate>

            <label className="field" htmlFor="login-email"><span className="field-label">Email address</span><input id="login-email" className={`text-input${errors.email ? ' input-error' : ''}`} type="email" autoComplete="email" placeholder="you@example.com" aria-invalid={Boolean(errors.email)} {...register('email', { required: 'Email is required', pattern: { value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/, message: 'Enter a valid email' } })} />{errors.email && <span className="field-error" role="alert">{errors.email.message}</span>}</label>

            <label className="field" htmlFor="login-password"><span className="field-label">Password</span><input id="login-password" className={`text-input${errors.password ? ' input-error' : ''}`} type="password" autoComplete="current-password" placeholder="Your password" aria-invalid={Boolean(errors.password)} {...register('password', { required: 'Password is required', minLength: { value: 3, message: 'At least 3 characters' }, maxLength: { value: 72, message: 'At most 72 characters' } })} />{errors.password && <span className="field-error" role="alert">{errors.password.message}</span>}</label>

            {error && <p className="form-error" role="alert">{error}</p>}

            <button className="button button-primary auth-submit" type="submit" disabled={status === 'loading'}>{status === 'loading' ? 'Signing in...' : <>Sign in <ArrowRight size={16} /></>}</button>

          </form>
          <p className="auth-switch">New to Mirrormate? <Link to="/register">Create an account</Link></p>
        </section>
      </div>
      <footer className="auth-footer">A more considered kind of connection. <span>2026 Mirrormate</span></footer>
    </main>
  )
}
