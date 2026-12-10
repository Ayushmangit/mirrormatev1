import { ArrowUpRight, ImagePlus, Send } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Avatar, Button } from './Ui'

export function ProfileSummary({ handle, postCount }: { handle?: string; postCount?: number }) {
  const displayName = handle ? `@${handle}` : 'Your profile'
  const postSummary = postCount === undefined ? '???' : postCount === 0 ? 'Share your first idea' : `${postCount} shared`
  return (
    <section className="surface profile-summary">
      <div className="profile-cover" />
      <Avatar name={handle || 'Mirrormate'} size="lg" />
      <div className="profile-summary-copy">
        <h2>{displayName}</h2>
        <p>{handle ? 'Your community profile' : 'Add a handle to complete your profile'}</p>
      </div>
      <div className="profile-stat"><span>Posts</span><strong>{postSummary}</strong></div>
      {handle ? <Link className="text-link profile-link" to={`/u/${encodeURIComponent(handle)}`}>View profile <ArrowUpRight size={14} /></Link> : <span className="profile-link muted-note">Profile setup needed</span>}
    </section>
  )
}

export function CreatePost({ body, setBody, onSubmit, saving, done }: { body: string; setBody: (value: string) => void; onSubmit: (event: React.FormEvent<HTMLFormElement>) => void; saving: boolean; done: boolean }) {
  const remaining = 255 - [...body].length
  return (
    <form className="surface composer" id="composer" onSubmit={onSubmit}>
      <div className="composer-heading"><div><span className="eyebrow">YOUR SPACE</span><h2>Share an update</h2></div><span className="composer-mark"><Send size={17} /></span></div>
      <textarea aria-label="Write a post" value={body} onChange={(event) => setBody(event.target.value)} maxLength={255} placeholder="What have you been thinking about lately?" rows={4} />
      <div className="composer-footer">
        <span className="composer-hint"><ImagePlus size={16} /> Text posts, up to 255 characters</span>
        <div className="composer-submit"><span className={remaining < 20 ? 'character-count count-low' : 'character-count'}>{remaining}</span><Button type="submit" disabled={saving || !body.trim()}>{saving ? 'Sharing...' : 'Share post'}</Button></div>
      </div>
      {done && <p className="inline-success" role="status">Your post is live.</p>}
    </form>
  )
}

export function UserCard({ name, handle, role }: { name: string; handle: string; role: string }) {
  return (
    <div className="user-card">
      <Avatar name={name} size="md" />
      <div className="user-card-copy"><Link to={`/u/${encodeURIComponent(handle)}`}>{name}</Link><span>@{handle}</span><small>{role}</small></div>
      <Link to={`/u/${encodeURIComponent(handle)}`} className="user-card-link" aria-label={`View ${name}'s profile`} title={`View ${name}'s profile`}><ArrowUpRight size={16} /></Link>
    </div>
  )
}