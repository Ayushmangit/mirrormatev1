import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { followService } from "../services/followService";
import { type ApiError, toApiError } from "../services/http";
import { postService } from "../services/postService";
import { useAppSelector } from "../store/hooks";
import type { Post } from "../types/api";
import { normalizeHandle } from "../utils/format";
import { followMemory } from "../utils/storage";
import { ArrowLeft, MapPin, Users } from "lucide-react";
import { Avatar, Button, EmptyState, LoadingState } from "../components/Ui";
import Nav from "./Nav";
import { PostCard } from "./Posts";

export default function Profile() {
  const { handle: raw = "" } = useParams();
  const handle = normalizeHandle(decodeURIComponent(raw));
  const { handle: me, userId } = useAppSelector((s) => s.auth);
  const isMe = me === handle;

  const [posts, setPosts] = useState<Post[] | null>(null);
  const [nextCursor, setNextCursor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);

  const [error, setError] = useState<ApiError | null>(null);
  const [following, setFollowing] = useState(false);
  const [busy, setBusy] = useState(false);
  const [followError, setFollowError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setPosts(null);
    setNextCursor(null);
    setError(null);

    try {
      const page = await postService.listPage(handle, 20);

      setPosts(page.posts);
      setNextCursor(page.next_cursor);
    } catch (e) {
      setError(toApiError(e));
    }
  }, [handle]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    setFollowing(userId != null && followMemory.has(userId, handle));
  }, [handle, userId]);

  const loadMore = async () => {
    if (nextCursor === null || loadingMore) return;

    setLoadingMore(true);

    try {
      const page = await postService.listPage(handle, 20, nextCursor);

      setPosts((current) => [...(current ?? []), ...page.posts]);

      setNextCursor(page.next_cursor);
    } catch (e) {
      setError(toApiError(e));
    } finally {
      setLoadingMore(false);
    }
  };

  const toggle = async () => {
    if (userId == null) return;

    setBusy(true);
    setFollowError(null);

    try {
      if (following) await followService.unfollow(handle);
      else await followService.follow(handle);

      followMemory.set(userId, handle, !following);
      setFollowing(!following);
    } catch (e) {
      setFollowError(toApiError(e).message);
    } finally {
      setBusy(false);
    }
  };

  const notFound = error?.status === 404;

  return (
    <div className="app-shell">
      <Nav />

      <main className="profile-page">
        <Link className="back-link" to="/home">
          <ArrowLeft size={16} /> Back to your space
        </Link>

        {notFound ? (
          <section className="surface profile-not-found">
            <EmptyState title={`@${handle} isn't here yet`}>
              Check the username and try again.
            </EmptyState>
          </section>
        ) : (
          <>
            <section className="surface profile-hero">
              <div className="profile-banner">
                <img
                  src="https://images.unsplash.com/photo-1497366754035-f200968a6e72?auto=format&fit=crop&w=1600&q=80"
                  alt="A bright, collaborative workspace"
                />

                <span className="banner-wordmark">
                  MIRRORMATE <span>·</span> COMMUNITY
                </span>
              </div>

              <div className="profile-hero-body">
                <Avatar name={handle} size="lg" />

                <div className="profile-identity">
                  <span className="eyebrow">MEMBER PROFILE</span>
                  <h1>@{handle}</h1>
                  <p>Thoughtful work starts with a conversation.</p>

                  <span className="location-line">
                    <MapPin size={14} /> Location not added
                  </span>
                </div>

                {!isMe && (
                  <Button
                    variant={following ? "secondary" : "primary"}
                    onClick={toggle}
                    disabled={busy}
                  >
                    {busy ? "Updating..." : following ? "Following" : "Follow"}
                  </Button>
                )}

                {isMe && <span className="you-badge">Your profile</span>}
              </div>

              <div className="profile-metrics">
                <div>
                  <strong>{posts?.length ?? "0"}</strong>
                  <span>Posts loaded</span>
                </div>

                <div>
                  <strong>{following ? "Following" : "0"}</strong>
                  <span>
                    <Users size={14} /> connections
                  </span>
                </div>
              </div>

              {followError && (
                <p className="form-error profile-error" role="alert">
                  {followError}
                </p>
              )}

              {error && !notFound && (
                <p className="form-error profile-error" role="alert">
                  {error.message}
                </p>
              )}
            </section>

            <section className="profile-posts">
              <div className="section-heading">
                <div>
                  <span className="eyebrow">THE CONVERSATION</span>
                  <h2>Posts by @{handle}</h2>
                </div>
              </div>

              {!posts && !error && (
                <div className="surface feed-loading">
                  <LoadingState label="Loading posts" />
                </div>
              )}

              {posts && posts.length === 0 && (
                <div className="surface feed-empty">
                  <EmptyState title="No posts yet">
                    When this member shares something, it will appear here.
                  </EmptyState>
                </div>
              )}

              {posts && posts.length > 0 && (
                <>
                  <div className="post-list" aria-label="Profile posts">
                    {posts.map((post) => (
                      <PostCard key={post.id} post={post} handle={handle} />
                    ))}
                  </div>

                  {nextCursor !== null && (
                    <div className="feed-load-more">
                      <Button
                        variant="secondary"
                        onClick={() => void loadMore()}
                        disabled={loadingMore}
                      >
                        {loadingMore ? "Loading..." : "Load more"}
                      </Button>
                    </div>
                  )}
                </>
              )}

              {error && !notFound && !posts && (
                <div className="surface feed-empty">
                  <EmptyState title="Posts couldn't load">
                    Please try again in a moment.
                  </EmptyState>

                  <Button variant="secondary" onClick={() => void load()}>
                    Try again
                  </Button>
                </div>
              )}
            </section>
          </>
        )}
      </main>
    </div>
  );
}
