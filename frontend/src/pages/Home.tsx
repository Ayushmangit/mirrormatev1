import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
} from "react";

import { Link } from "react-router-dom";
import { ArrowRight, Compass, Plus, Send, Sparkles, X } from "lucide-react";

import { toApiError } from "../services/http";
import { postService } from "../services/postService";
import { feedService } from "../services/feedService";
import { useAppSelector } from "../store/hooks";

import type { FeedPost } from "../types/api";

import { CreatePost } from "../components/Feed";
import { EmptyState } from "../components/Ui";

import Nav from "./Nav";
import { PostCard, PostLoading } from "./Posts";

export default function Home() {
  const { user } = useAppSelector((state) => state.auth);
  const handle = user?.handle ?? null;

  // Create post state
  const [body, setBody] = useState("");
  const [saving, setSaving] = useState(false);
  const [done, setDone] = useState(false);
  const [postError, setPostError] = useState<string | null>(null);
  const [showCreateModal, setShowCreateModal] = useState(false);

  // Feed state
  const [posts, setPosts] = useState<FeedPost[] | null>(null);
  const [nextCursor, setNextCursor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Infinite scroll refs
  const observerRef = useRef<HTMLDivElement | null>(null);
  const loadingRef = useRef(false);
  const requestVersion = useRef(0);
  const cursorRef = useRef<number | null>(null);
  const seenCursors = useRef(new Set<number>());

  // Initial feed request
  const load = useCallback(async () => {
    const version = ++requestVersion.current;

    loadingRef.current = true;
    cursorRef.current = null;
    seenCursors.current.clear();

    setLoadingMore(false);
    setNextCursor(null);
    setError(null);

    try {
      const page = await feedService.list(20);

      if (version !== requestVersion.current) return;

      setPosts(page.posts);

      cursorRef.current = page.next_cursor;
      setNextCursor(page.next_cursor);
    } catch (err) {
      if (version === requestVersion.current) {
        setError(toApiError(err).message);
      }
    } finally {
      if (version === requestVersion.current) {
        loadingRef.current = false;
      }
    }
  }, []);

  useEffect(() => {
    void load();

    return () => {
      requestVersion.current++;
    };
  }, [load]);

  // Fetch the next page
  const loadMore = useCallback(async () => {
    const cursor = cursorRef.current;

    if (cursor === null || loadingRef.current || error || saving) {
      return;
    }

    const version = requestVersion.current;

    loadingRef.current = true;
    setLoadingMore(true);

    try {
      const page = await feedService.list(20, cursor);

      if (version !== requestVersion.current) return;

      // Avoid duplicate posts
      setPosts((current) => {
        const existing = current ?? [];
        const ids = new Set(existing.map((post) => post.id));

        const newPosts = page.posts.filter((post) => {
          if (ids.has(post.id)) return false;

          ids.add(post.id);
          return true;
        });

        return [...existing, ...newPosts];
      });

      // Avoid repeated cursors
      seenCursors.current.add(cursor);

      const newCursor =
        page.next_cursor !== null && seenCursors.current.has(page.next_cursor)
          ? null
          : page.next_cursor;

      cursorRef.current = newCursor;
      setNextCursor(newCursor);
    } catch (err) {
      if (version === requestVersion.current) {
        setError(toApiError(err).message);
      }
    } finally {
      if (version === requestVersion.current) {
        loadingRef.current = false;
        setLoadingMore(false);
      }
    }
  }, [error, saving]);

  // Infinite scroll observer
  useEffect(() => {
    const target = observerRef.current;

    if (!target || nextCursor === null || loadingMore || error || saving) {
      return;
    }

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          void loadMore();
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
  }, [nextCursor, loadingMore, loadMore, error, saving]);

  // Modal keyboard and scroll handling
  useEffect(() => {
    if (!showCreateModal) return;

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !saving) {
        setShowCreateModal(false);
      }
    };

    document.body.style.overflow = "hidden";
    document.addEventListener("keydown", handleKeyDown);

    return () => {
      document.body.style.overflow = "";
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [showCreateModal, saving]);

  const openCreateModal = () => {
    setDone(false);
    setPostError(null);
    setShowCreateModal(true);
  };

  const closeCreateModal = () => {
    if (saving) return;
    setShowCreateModal(false);
  };

  // Publish post
  const publish = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (!body.trim() || saving) return;

    setSaving(true);
    setPostError(null);
    setDone(false);

    try {
      await postService.create({
        body: body.trim(),
      });

      setBody("");
      setDone(true);

      await load();

      setShowCreateModal(false);
    } catch (err) {
      setPostError(toApiError(err).message);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <Nav />

      {/* Centered feed */}
      <main className="mx-auto w-full max-w-[720px] px-4 py-6 pb-24 sm:px-6 md:pb-10">
        <section className="flex min-w-0 flex-col gap-5" aria-label="Home feed">
          {/* Feed heading */}
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs font-semibold uppercase tracking-wider text-blue-600">
                Your community
              </p>

              <h1 className="mt-1 text-2xl font-bold tracking-tight text-slate-900">
                Your feed
              </h1>

              <p className="mt-1 text-sm text-slate-500">
                See what your community is sharing.
              </p>
            </div>
            <button
              type="button"
              onClick={openCreateModal}
              aria-label="Create post"
              title="Create post"
              className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-blue-600 text-white shadow-sm transition hover:bg-blue-700 active:scale-95"
            >
              <Send size={19} fill="white" />
            </button>{" "}
          </div>

          {/* Post creation error */}
          {postError && (
            <div
              role="alert"
              className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600"
            >
              {postError}
            </div>
          )}

          {/* Initial loading */}
          {!posts && !error && <PostLoading />}

          {/* Empty feed */}
          {posts && posts.length === 0 && !error && nextCursor === null && (
            <div className="rounded-xl border border-slate-200 bg-white p-8 text-center">
              <EmptyState title="Your feed is quiet">
                Follow people to see their posts here. You can also be the first
                to share something.
              </EmptyState>

              <button
                type="button"
                onClick={openCreateModal}
                className="mt-5 inline-flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-blue-700"
              >
                <Plus size={17} />
                Create your first post
              </button>
            </div>
          )}

          {/* Posts */}
          {posts && posts.length > 0 && (
            <div className="flex flex-col gap-4">
              {posts.map((post) => (
                <PostCard key={post.id} post={post} />
              ))}
            </div>
          )}

          {/* Infinite scroll sentinel */}
          {posts && nextCursor !== null && (
            <div
              ref={observerRef}
              className="flex min-h-12 items-center justify-center py-6"
            >
              {loadingMore && (
                <div
                  role="status"
                  aria-label="Loading more posts"
                  className="h-8 w-8 animate-spin rounded-full border-4 border-blue-200 border-t-blue-600"
                />
              )}
            </div>
          )}

          {/* End of feed */}
          {posts &&
            posts.length > 0 &&
            nextCursor === null &&
            !error &&
            !saving && (
              <div className="py-8 text-center">
                <p className="text-sm font-medium text-slate-500">
                  You're all caught up!
                </p>

                <p className="mt-1 text-xs text-slate-400">
                  No more posts to display.
                </p>
              </div>
            )}

          {/* Feed error */}
          {error && (
            <div className="space-y-4 rounded-xl border border-red-200 bg-white p-6 text-center">
              <p role="alert" className="text-sm text-red-600">
                {error}
              </p>

              <button
                type="button"
                onClick={() => {
                  if (cursorRef.current !== null) {
                    setError(null);
                  } else {
                    void load();
                  }
                }}
                className="rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700"
              >
                Try again
              </button>
            </div>
          )}
        </section>
      </main>

      {/* Create post modal */}
      {showCreateModal && (
        <div
          className="fixed inset-0 z-[100] flex items-center justify-center overflow-y-auto bg-slate-950/50 p-4 backdrop-blur-sm"
          onClick={closeCreateModal}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="create-post-title"
            className="my-auto w-full max-w-xl overflow-hidden rounded-2xl bg-white shadow-2xl"
            onClick={(event) => event.stopPropagation()}
          >
            <div className="flex items-center justify-between border-b border-slate-200 px-5 py-4">
              <div>
                <h2
                  id="create-post-title"
                  className="text-lg font-bold text-slate-900"
                >
                  Create a post
                </h2>

                <p className="mt-0.5 text-sm text-slate-500">
                  Share something with your community.
                </p>
              </div>

              <button
                type="button"
                onClick={closeCreateModal}
                disabled={saving}
                aria-label="Close create post dialog"
                className="flex h-9 w-9 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 disabled:cursor-not-allowed disabled:opacity-50"
              >
                <X size={20} />
              </button>
            </div>

            <div className="p-5">
              <CreatePost
                body={body}
                setBody={setBody}
                onSubmit={publish}
                saving={saving}
                done={done}
              />
            </div>
          </div>
        </div>
      )}

      {/* Mobile navigation */}
      <nav
        className="fixed inset-x-0 bottom-0 z-40 flex items-center justify-around border-t border-slate-200 bg-white px-4 py-3 md:hidden"
        aria-label="Mobile navigation"
      >
        <Link
          to="/home"
          className="flex flex-col items-center gap-1 text-xs font-medium text-blue-600"
        >
          <Compass size={19} />
          <span>Home</span>
        </Link>

        <button
          type="button"
          onClick={openCreateModal}
          className="flex flex-col items-center gap-1 text-xs font-medium text-slate-600 transition hover:text-blue-600"
        >
          <Sparkles size={19} />
          <span>Create</span>
        </button>

        {handle && (
          <Link
            to={`/u/${encodeURIComponent(handle)}`}
            className="flex flex-col items-center gap-1 text-xs font-medium text-slate-600 transition hover:text-blue-600"
          >
            <ArrowRight size={19} />
            <span>Profile</span>
          </Link>
        )}
      </nav>
    </div>
  );
}
