import { Link, useNavigate } from 'react-router-dom'
import { logout } from '../store/authSlice'
import { useAppDispatch, useAppSelector } from '../store/hooks'

// Shows the login status (the email you logged in with) plus links.
export default function Nav() {
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const { email, handle } = useAppSelector((s) => s.auth)

  return (
    <header>
      <p>
        Logged in as <strong>{email ?? 'unknown email'}</strong>{' '}
        <button onClick={() => { dispatch(logout()); navigate('/', { replace: true }) }}>Log out</button>
      </p>
      <nav>
        <Link to="/home">Home</Link>
        {handle && <> | <Link to={`/u/${handle}`}>Profile</Link></>}
      </nav>
      <hr />
    </header>
  )
}
