import type { Post } from '../types/api'

export function PostList({ posts, handle }: { posts: Post[]; handle: string }) {
  return (
    <ul>
      {posts.map((p) => (
        <li key={p.id}>
          <strong>@{handle}</strong> <small>{new Date(p.created_at).toLocaleString()}</small>
          <br />
          {p.body}
        </li>
      ))}
    </ul>
  )
}
