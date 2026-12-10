import { useState } from 'react'
import { Bell, Compass, Home as HomeIcon, LogOut, Search } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { logout } from '../store/authSlice'
import { useAppDispatch, useAppSelector } from '../store/hooks'
import { Avatar } from '../components/Ui'
import { normalizeHandle } from '../utils/format'

// Shows the login status (the email you logged in with) plus links.
export default function Nav() {
  const dispatch = useAppDispatch()
  const navigate = useNavigate()
  const { email, handle } = useAppSelector((s) => s.auth)
  const location = useLocation()
  const [query, setQuery] = useState('')

  const search = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const target = normalizeHandle(query)
    if (target) navigate(`/u/${encodeURIComponent(target)}`)
  }

  return (
    <header className="topbar">
      <div className="topbar-inner">
        <Link className="brand" to="/home" aria-label="Mirrormate home"><span className="brand-mark">m</span><span>mirrormate</span></Link>
        <form className="nav-search" role="search" onSubmit={search}><Search size={17} /><input aria-label="Search people" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search people" /><kbd>???</kbd></form>
        <nav className="nav-links" aria-label="Main navigation">
          <Link className={location.pathname === '/home' ? 'nav-item active' : 'nav-item'} to="/home"><HomeIcon size={18} /><span>Home</span></Link>
          <Link className="nav-item" to="/home#discover"><Compass size={18} /><span>Discover</span></Link>
        </nav>
        <div className="nav-actions">
          <button className="icon-button notifications-button" type="button" title="No new notifications" aria-label="Notifications"><Bell size={19} /></button>
          {handle ? <Link className="nav-avatar-link" to={`/u/${encodeURIComponent(handle)}`} aria-label="Open your profile"><Avatar name={handle} size="sm" /></Link> : <Avatar name={email || 'Mirrormate'} size="sm" />}
          <button className="icon-button logout-button" type="button" title="Log out" aria-label="Log out" onClick={() => { dispatch(logout()); navigate('/', { replace: true }) }}><LogOut size={17} /></button>
        </div>
      </div>
    </header>
  )
}
