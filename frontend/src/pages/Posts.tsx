import { useState } from "react";
import { Heart, MessageCircle, MoreHorizontal, Share2 } from "lucide-react";
import type { FeedPost, Post } from "../types/api";
import { Avatar, Dropdown, EmptyState, LoadingState } from "../components/Ui";

type PostItem = Post | FeedPost;

export function PostList({ posts, handle }: { posts: Post[]; handle: string }) {
  if (posts.length === 0)
    return (
      <EmptyState title="Your story starts here">
        Share a thought, a lesson, or a small win with your community.
      </EmptyState>
    );

  return (
    <div className="post-list" aria-label="Posts">
      {posts.map((post) => (
        <PostCard key={post.id} post={post} handle={handle} />
      ))}
    </div>
  );
}

export function PostCard({
  post,
  handle,
}: {
  post: PostItem;
  handle?: string;
}) {
  const [liked, setLiked] = useState(false);
  const [message, setMessage] = useState("");

  // FeedPost contains its own author handle.
  // Profile Post uses the handle passed by PostList.
  const authorHandle = "handle" in post ? post.handle : (handle ?? "");

  const postedAt = new Date(post.created_at);
  const timeLabel = Number.isNaN(postedAt.getTime())
    ? ""
    : postedAt.toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
      });

  const share = async () => {
    try {
      const postUrl = new URL(
        `/u/${encodeURIComponent(authorHandle)}#post-${post.id}`,
        window.location.origin,
      ).toString();

      await navigator.clipboard.writeText(postUrl);
      setMessage("Link copied to clipboard.");
    } catch {
      setMessage("Copy the page address to share this post.");
    }
  };

  return (
    <article className="surface post-card" id={`post-${post.id}`}>
      <header className="post-header">
        <Avatar name={authorHandle} />

        <div className="post-author">
          <strong>@{authorHandle}</strong>
          <span>Community member{timeLabel ? ` · ${timeLabel}` : ""}</span>
        </div>

        <Dropdown label="Post options" trigger={<MoreHorizontal size={19} />}>
          <button type="button" onClick={() => void share()}>
            Copy post link
          </button>
        </Dropdown>
      </header>

      <p className="post-body">{post.body}</p>

      <div className="post-actions">
        <button
          type="button"
          className={`post-action${liked ? " is-liked" : ""}`}
          aria-pressed={liked}
          onClick={() => setLiked((value) => !value)}
        >
          <Heart size={17} fill={liked ? "currentColor" : "none"} />
          Like{liked ? " · 1" : ""}
        </button>

        <button
          type="button"
          className="post-action"
          onClick={() => setMessage("Conversation tools are coming soon.")}
        >
          <MessageCircle size={17} /> Comment
        </button>

        <button
          type="button"
          className="post-action"
          onClick={() => void share()}
        >
          <Share2 size={17} /> Share
        </button>
      </div>

      {message && (
        <p className="post-feedback" role="status">
          {message}
        </p>
      )}
    </article>
  );
}

export function PostLoading() {
  return (
    <div className="surface feed-loading">
      <LoadingState label="Finding your posts" />
    </div>
  );
}
