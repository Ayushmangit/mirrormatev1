import { useCallback, useEffect, useRef, useState } from "react";
import { postService } from "../services/postService";
import { toApiError } from "../services/http";
import type { Post, PostPage } from "../types/api";
import { PostCard } from "./Posts";
import { Link } from "react-router-dom";

const PAGE_SIZE = 21;

export default function Discover() {
  const [posts, setPosts] = useState<Post[]>([]);
  const [loading, setLoading] = useState(false);
  const [hasMore, setHasMore] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const observerTarget = useRef<HTMLDivElement | null>(null);
  const loadingRef = useRef(false);
  const cursorRef = useRef<number | null>(null);
  const hasMoreRef = useRef(true);

  const loadPosts = useCallback(async () => {
    if (loadingRef.current || !hasMoreRef.current) return;

    loadingRef.current = true;
    setLoading(true);
    setError(null);

    try {
      const response = await postService.listDiscover(
        PAGE_SIZE,
        cursorRef.current,
      );

      const page: PostPage = response.data.data.page;

      setPosts((previous) => {
        const existingIDs = new Set(previous.map((post) => post.id));

        const newPosts = page.posts.filter((post) => !existingIDs.has(post.id));

        return [...previous, ...newPosts];
      });

      cursorRef.current = page.next_cursor;

      hasMoreRef.current = page.next_cursor !== null;
      setHasMore(page.next_cursor !== null);
    } catch (err) {
      setError(toApiError(err).message);
    } finally {
      loadingRef.current = false;
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadPosts();
  }, [loadPosts]);

  useEffect(() => {
    const target = observerTarget.current;

    if (!target || !hasMore || loading) return;

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) {
          void loadPosts();
        }
      },
      {
        root: null,
        rootMargin: "300px",
        threshold: 0,
      },
    );

    observer.observe(target);

    return () => observer.disconnect();
  }, [loadPosts, hasMore, loading]);

  return (
    <main className="mx-auto w-full max-w-2xl px-4 py-6">
      <header className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Discover</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Explore what's happening across MirrorMate.
          </p>
        </div>

        <Link
          to="/"
          className="rounded-lg border px-4 py-2 text-sm font-medium transition-colors hover:bg-accent"
        >
          Home
        </Link>
      </header>

      <section className="space-y-4">
        {posts.map((post) => (
          <PostCard key={post.id} post={post} />
        ))}
      </section>

      {loading && (
        <div className="py-8 text-center text-sm text-muted-foreground">
          Loading posts...
        </div>
      )}

      {error && (
        <div className="py-6 text-center">
          <p className="text-sm text-red-500">{error}</p>
          <button
            onClick={() => void loadPosts()}
            disabled={loading}
            className="mt-2 text-sm font-medium underline"
          >
            Try again
          </button>
        </div>
      )}

      {!loading && posts.length === 0 && !error && (
        <div className="py-16 text-center">
          <h2 className="text-lg font-semibold">Nothing to discover yet</h2>
          <p className="mt-2 text-sm text-muted-foreground">
            Be the first to share something with the community.
          </p>
        </div>
      )}

      {!hasMore && posts.length > 0 && (
        <p className="py-8 text-center text-sm text-muted-foreground">
          You're all caught up!
        </p>
      )}

      <div ref={observerTarget} className="h-4" />
    </main>
  );
}
