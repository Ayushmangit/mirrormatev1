import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { toApiError } from '../services/http'
import { postService } from '../services/postService'
import { setHandle } from '../store/authSlice'
import { useAppDispatch, useAppSelector } from '../store/hooks'
import type { Post } from '../types/api'
import { normalizeHandle } from '../utils/format'
import Nav from './Nav'
import { PostList } from './Posts'

const POST_MAX = 255 // backend validator: required,max=255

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
  const [find, setFind] = useState('')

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

  const left = POST_MAX - [...body].length

  return (
    <main>
      <Nav />
      <h1>Home</h1>

      {!handle && (
        <form onSubmit={saveHandle}>
          <p>Enter your handle once to see your posts (the server does not send it at login):</p>
          <input value={handleInput} onChange={(e) => setHandleInput(e.target.value)} placeholder="yourhandle" />{' '}
          <button type="submit">Save</button>
        </form>
      )}

      <form onSubmit={publish}>
        <textarea rows={3} cols={50} value={body} onChange={(e) => setBody(e.target.value)} placeholder="What's on your mind?" />
        <br />
        <small>{left} characters left</small>{' '}
        <button type="submit" disabled={saving || !body.trim() || left < 0}>{saving ? 'Posting...' : 'Post'}</button>
        {done && <> <small>Posted.</small></>}
      </form>

      <form onSubmit={(e) => { e.preventDefault(); const h = normalizeHandle(find); if (h) window.location.assign(`/u/${encodeURIComponent(h)}`) }}>
        <p>Open a profile: <input value={find} onChange={(e) => setFind(e.target.value)} placeholder="handle" /> <button type="submit">Go</button></p>
      </form>

      {error && <p role="alert">{error}</p>}

      {handle && (
        <section>
          <h2>Your posts</h2>
          {!posts && !error && <p>Loading...</p>}
          {posts?.length === 0 && <p>No posts yet.</p>}
          {posts && <PostList posts={posts} handle={handle} />}
          <p><Link to={`/u/${handle}`}>View profile</Link></p>
        </section>
      )}
    </main>
  )
}
