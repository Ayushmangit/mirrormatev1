import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowRight, Check, ChevronRight, CircleHelp, Compass, Home as HomeIcon, Sparkles } from 'lucide-react'
import { toApiError } from '../services/http'
import { postService } from '../services/postService'
import { setHandle } from '../store/authSlice'
import { useAppDispatch, useAppSelector } from '../store/hooks'
import type { Post } from '../types/api'
import { normalizeHandle } from '../utils/format'
import { CreatePost, ProfileSummary, UserCard } from '../components/Feed'
import { Button, EmptyState } from '../components/Ui'
import Nav from './Nav'
import { PostList, PostLoading } from './Posts'

const CURRENT_DATE = new Intl.DateTimeFormat('en-US', { weekday: 'long', month: 'long', day: 'numeric' }).format(new Date()).toUpperCase()

// The backend has no home-feed endpoint, so Home shows the composer and your own posts.
export default function Home() {
  const dispatch = useAppDispatch()
  const { handle, userId } = useAppSelector((s) => s.auth)
  const [posts, setPosts] = useState<Post[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [body, setBody] = useState('')
  const [saving, setSaving] = useState(false)
  const [done, setDone] = useState(false)
  const [handleInput, setHandleInput] = useState('')

  const load = useCallback(async () => {
    if (!handle) return
    try {
      setError(null)
      setPosts(await postService.listByHandle(handle))
    } catch (e) {
      setError(toApiError(e).message)
    }
  }, [handle])
  useEffect(() => { void load() }, [load])

  const publish = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true); setError(null); setDone(false)
    try {
      await postService.create({ body: body.trim() })
      setBody(''); setDone(true)
      await load()
    } catch (err) {
      setError(toApiError(err).message)
    } finally {
      setSaving(false)
    }
  }

  const saveHandle = async (e: React.FormEvent) => {
    e.preventDefault()
    const h = normalizeHandle(handleInput)
    if (!h) return
    try {
      const list = await postService.listByHandle(h)
      if (list.length && list[0].user_id !== userId) setError('That handle belongs to someone else.')
      else { setError(null); dispatch(setHandle(h)) }
    } catch (err) {
      setError(toApiError(err).message)
    }
  }

  return (
    <div className="app-shell min-h-screen bg-brand-page text-brand-navy">
      <Nav />
      <main className="home-layout">
        <aside className="left-rail">
          <ProfileSummary handle={handle ?? undefined} postCount={posts?.length} />
          <nav className="surface side-navigation" aria-label="Your space">
            <span className="eyebrow">YOUR SPACE</span>
            <a className="side-link selected" href="#your-posts"><span className="side-link-icon"><Sparkles size={16} /></span>My posts<ChevronRight size={15} /></a>
            <a className="side-link" href="#discover"><span className="side-link-icon"><Compass size={16} /></span>Following<ChevronRight size={15} /></a>
            <a className="side-link" href="#community"><span className="side-link-icon"><CircleHelp size={16} /></span>Community<ChevronRight size={15} /></a>
          </nav>
        </aside>

        <section className="feed-column" aria-label="Home feed">
          <div className="feed-heading"><div><span className="eyebrow">{CURRENT_DATE}</span><h1>Your community, in focus.</h1><p>A place for thoughtful work and good ideas.</p></div><span className="feed-sparkle"><Sparkles size={19} /></span></div>
          {!handle && <form className="surface handle-prompt" onSubmit={saveHandle}><div><strong>Set up your profile handle</strong><p>Your account uses email at sign-in. Choose a handle so your posts have a profile.</p></div><div className="handle-controls"><input aria-label="Profile handle" value={handleInput} onChange={(event) => setHandleInput(event.target.value)} placeholder="yourhandle" /><Button type="submit"><Check size={15} /> Save</Button></div></form>}
          {error && <p className="form-error" role="alert">{error}</p>}
          <CreatePost body={body} setBody={setBody} onSubmit={publish} saving={saving} done={done} />
          <div className="section-heading" id="your-posts"><div><span className="eyebrow">FROM YOUR PROFILE</span><h2>Your posts</h2></div>{handle && <Link className="text-link" to={`/u/${encodeURIComponent(handle)}`}>View profile <ArrowRight size={15} /></Link>}</div>
          {!handle && <div className="surface feed-empty"><EmptyState title="Make this space yours">Add a profile handle to start sharing with the community.</EmptyState></div>}
          {handle && !posts && !error && <PostLoading />}
          {handle && posts && <PostList posts={posts} handle={handle} />}
          {error && !posts && <div className="surface feed-empty"><EmptyState title="We couldn't load your posts">Check your connection and try again.</EmptyState><Button variant="secondary" onClick={() => void load()}>Try again</Button></div>}
        </section>

        <aside className="right-rail">
          <section className="surface discover-panel" id="discover">
            <div className="panel-heading"><div><span className="eyebrow">MAKE A CONNECTION</span><h2>People to know</h2></div><Compass size={18} /></div>
            <UserCard name="Maya Chen" handle="mayachen" role="Product designer" />
            <UserCard name="Jordan Ellis" handle="jordanellis" role="Founder, Fieldnotes" />
            <UserCard name="Samira Patel" handle="samirapatel" role="Research lead" />
            <Link className="panel-link" to="/home#discover">Explore the community <ArrowRight size={15} /></Link>
          </section>
          <section className="community-panel" id="community"><div className="community-icon"><Sparkles size={17} /></div><div><h2>Good work grows here.</h2><p>Share what you know. Find people who care about the details.</p><a href="#composer">Write your first post <ArrowRight size={14} /></a></div></section>
          <footer className="site-footer"><Link to="/home">About Mirrormate</Link><span>??</span><span>Built for better connections</span><span>?? 2026 Mirrormate</span></footer>
        </aside>
      </main>
      <nav className="mobile-dock" aria-label="Mobile navigation"><Link to="/home"><HomeIcon size={19} /><span>Home</span></Link><a href="#composer"><Sparkles size={19} /><span>Post</span></a>{handle && <Link to={`/u/${encodeURIComponent(handle)}`}><ArrowRight size={19} /><span>Profile</span></Link>}</nav>
    </div>
  )
}
