import {
  useCallback,
  useEffect,
  useState,
  useRef,
  type FormEvent,
} from "react";

import { Link } from "react-router-dom";
import { ArrowRight, Compass, Sparkles } from "lucide-react";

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
  const { user } = useAppSelector((s) => s.auth);
  const handle = user?.handle ?? null;

  // Post creation states
  const [body, setBody] = useState("");
  const [saving, setSaving] = useState(false);
  const [done, setDone] = useState(false);
  const [postError, setPostError] = useState<string | null>(null);

  // Feed states
  const [posts, setPosts] = useState<FeedPost[] | null>(null);
  const [nextCursor, setNextCursor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Infinite scrolling refs
  const observerRef = useRef<HTMLDivElement | null>(null);
  const loadingRef = useRef(false);
  const requestVersion = useRef(0);
  const cursorRef = useRef<number | null>(null);
  const seenCursors = useRef(new Set<number>());

  // Load initial feed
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

  // Load next page automatically
  const loadMore = useCallback(async () => {
    const cursor = cursorRef.current;

    if (
      cursor === null ||
      loadingRef.current ||
      error ||
      saving
    ) {
      return;
    }

    const version = requestVersion.current;

    loadingRef.current = true;
    setLoadingMore(true);

    try {
      const page = await feedService.list(20, cursor);

      if (version !== requestVersion.current) return;

      // Prevent duplicate posts
      setPosts((current) => {
        const existing = current ?? [];

        const ids = new Set(
          existing.map((post) => post.id)
        );

        const newPosts = page.posts.filter((post) => {
          if (ids.has(post.id)) return false;

          ids.add(post.id);
          return true;
        });

        return [...existing, ...newPosts];
      });

      // Prevent repeated pagination cursors
      seenCursors.current.add(cursor);

      const newCursor =
        page.next_cursor !== null &&
          seenCursors.current.has(page.next_cursor)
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

    if (
      !target ||
      nextCursor === null ||
      loadingMore ||
      error ||
      saving
    ) {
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
      }
    );

    observer.observe(target);

    return () => observer.disconnect();

  }, [nextCursor, loadingMore, loadMore, error, saving]);

  // Publish new post
  const publish = async (e: FormEvent) => {
    e.preventDefault();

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

    } catch (err) {
      setPostError(toApiError(err).message);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">

      <Nav />

      <main className="mx-auto w-full max-w-5xl px-4 py-6 pb-24 sm:px-6 lg:px-8 md:pb-6">
        {/* Left Side - Profile Card */}



        {/* Center - Feed */}

        <section
          className="flex w-full min-w-0 flex-col gap-6"
          aria-label="Home feed"
        >

          {/* Feed Heading */}

          <div className="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-5">

            <div>

              <span className="text-xs font-semibold uppercase tracking-wider text-blue-600">

                {new Date().toLocaleDateString("en-US", {
                  weekday: "long",
                  month: "long",
                  day: "numeric",
                })}

              </span>

              <h1 className="mt-2 text-2xl font-bold text-slate-900">
                Your community, in focus.
              </h1>

              <p className="mt-1 text-sm text-slate-500">
                A place for thoughtful work and good ideas.
              </p>

            </div>

            <span className="hidden rounded-full bg-blue-50 p-3 text-blue-600 sm:block">
              <Sparkles size={19} />
            </span>

          </div>

          {/* Post Error */}

          {postError && (
            <p
              role="alert"
              className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600"
            >
              {postError}
            </p>
          )}

          {/* Create Post */}

          <div id="composer" className="scroll-mt-24">

            <CreatePost
              body={body}
              setBody={setBody}
              onSubmit={publish}
              saving={saving}
              done={done}
            />

          </div>

          {/* Feed Title */}

          <div
            id="your-posts"
            className="border-b border-slate-200 pb-3"
          >

            <span className="text-xs font-semibold uppercase tracking-wider text-blue-600">
              Your community
            </span>

            <h2 className="mt-1 text-xl font-bold text-slate-900">
              Your feed
            </h2>

          </div>

          {/* Initial Loading */}

          {!posts && !error && <PostLoading />}

          {/* Empty Feed */}

          {posts && posts.length === 0 && !error && nextCursor === null && (

            <div className="rounded-xl border border-slate-200 bg-white p-8 text-center">

              <EmptyState title="Your feed is quiet">
                Follow people to see their posts here.
                You can also be the first to share something.
              </EmptyState>

            </div>

          )}

          {/* Display Posts */}

          {posts && posts.length > 0 && (

            <div className="flex flex-col gap-4">

              {posts.map((post) => (
                <PostCard
                  key={post.id}
                  post={post}
                />
              ))}

            </div>

          )}

          {/* Infinite Scroll Trigger */}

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

          {/* End of Feed */}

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

          {/* Feed Error */}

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

        {/* Right Side */}



      </main>

      {/* Mobile Navigation */}

      <nav
        className="fixed inset-x-0 bottom-0 z-50 flex items-center justify-around border-t border-slate-200 bg-white px-4 py-3 md:hidden"
        aria-label="Mobile navigation"
      >

        <Link
          to="/home"
          className="flex flex-col items-center gap-1 text-xs font-medium text-blue-600"
        >
          <Compass size={19} />
          <span>Home</span>
        </Link>

        <a
          href="#composer"
          className="flex flex-col items-center gap-1 text-xs font-medium text-slate-600 hover:text-blue-600"
        >
          <Sparkles size={19} />
          <span>Post</span>
        </a>

        {handle && (

          <Link
            to={`/u/${encodeURIComponent(handle)}`}
            className="flex flex-col items-center gap-1 text-xs font-medium text-slate-600 hover:text-blue-600"
          >
            <ArrowRight size={19} />
            <span>Profile</span>
          </Link>

        )}

      </nav>

    </div>
  );
}