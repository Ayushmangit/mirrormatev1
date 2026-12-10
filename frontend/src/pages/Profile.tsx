import { useCallback, useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { followService } from '../services/followService'
import { type ApiError, toApiError } from '../services/http'
import { postService } from '../services/postService'
import { useAppSelector } from '../store/hooks'
import type { Post } from '../types/api'
import { normalizeHandle } from '../utils/format'
import { followMemory } from '../utils/storage'
import Nav from './Nav'
import { PostList } from './Posts'

export default function Profile() {
  const { handle: raw = '' } = useParams()
  const handle = normalizeHandle(decodeURIComponent(raw))
  const { handle: me, userId } = useAppSelector((s) => s.auth)
  const isMe = me === handle

  const [posts, setPosts] = useState<Post[] | null>(null)
  const [error, setError] = useState<ApiError | null>(null)
  const [following, setFollowing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [followError, setFollowError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setPosts(null); setError(null)
    try { setPosts(await postService.listByHandle(handle)) } catch (e) { setError(toApiError(e)) }
  }, [handle])
  useEffect(() => { void load() }, [load])
  useEffect(() => { setFollowing(userId != null && followMemory.has(userId, handle)) }, [handle, userId])

  const toggle = async () => {
    if (userId == null) return
    setBusy(true); setFollowError(null)
    try {
      if (following) await followService.unfollow(handle)
      else await followService.follow(handle)
      followMemory.set(userId, handle, !following)
      setFollowing(!following)
    } catch (e) {
      setFollowError(toApiError(e).message)
    } finally {
      setBusy(false)
    }
  }

  const notFound = error?.status === 404

  return (
    <main>
      <Nav />
      <h1>@{handle}</h1>
      {isMe && <p>This is you.</p>}
      {!isMe && !notFound && (
        <p>
          <button onClick={toggle} disabled={busy}>{busy ? '...' : following ? 'Unfollow' : 'Follow'}</button>{' '}
          <small>(follow status is remembered on this device)</small>
        </p>
      )}
      {followError && <p role="alert">{followError}</p>}
      {notFound ? <p>No user @{handle}.</p> : error ? <p role="alert">{error.message}</p> : !posts ? <p>Loading...</p>
        : posts.length === 0 ? <p>No posts yet.</p> : <PostList posts={posts} handle={handle} />}
    </main>
  )
}
