import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import {
  ArrowRight,
  Check,
  ChevronRight,
  Compass,
  Sparkles,
} from "lucide-react";
import { http, toApiError } from "../services/http";
import { postService } from "../services/postService";
import { feedService } from "../services/feedService";
import { setHandle } from "../store/authSlice";
import { useAppDispatch, useAppSelector } from "../store/hooks";
import type { FeedPost } from "../types/api";
import { normalizeHandle } from "../utils/format";
import { CreatePost, ProfileSummary, UserCard } from "../components/Feed";
import { Button, EmptyState } from "../components/Ui";
import Nav from "./Nav";
import { PostCard, PostLoading } from "./Posts";

export default function Home() {
  const dispatch = useAppDispatch();
  const { handle, userId } = useAppSelector((s) => s.auth);

  const [error, setError] = useState<string | null>(null);
  const [body, setBody] = useState("");
  const [saving, setSaving] = useState(false);
  const [done, setDone] = useState(false);
  const [handleInput, setHandleInput] = useState("");

  // Feed state
  const [posts, setPosts] = useState<FeedPost[] | null>(null);
  const [nextCursor, setNextCursor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);

  // Load initial feed
  const load = useCallback(async () => {
    try {
      setError(null);

      const page = await feedService.list(20);

      setPosts(page.posts);
      setNextCursor(page.next_cursor);
    } catch (err) {
      setError(toApiError(err).message);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  // Load next page
  const loadMore = async () => {
    if (nextCursor === null || loadingMore) return;

    try {
      setLoadingMore(true);
      setError(null);

      const page = await feedService.list(20, nextCursor);

      setPosts((current) => [...(current ?? []), ...page.posts]);

      setNextCursor(page.next_cursor);
    } catch (err) {
      setError(toApiError(err).message);
    } finally {
      setLoadingMore(false);
    }
  };

  // Publish post
  const publish = async (e: React.FormEvent) => {
    e.preventDefault();

    setSaving(true);
    setError(null);
    setDone(false);

    try {
      await postService.create({ body: body.trim() });

      setBody("");
      setDone(true);

      await load();
    } catch (err) {
      setError(toApiError(err).message);
    } finally {
      setSaving(false);
    }
  };

  // Save profile handle
  const saveHandle = async (e: React.FormEvent) => {
    e.preventDefault();

    const h = normalizeHandle(handleInput);
    if (!h) return;

    try {
      const list = await postService.listByHandle(h);

      if (list.length && list[0].user_id !== userId) {
        setError("That handle belongs to someone else.");
      } else {
        setError(null);
        dispatch(setHandle(h));
      }
    } catch (err) {
      setError(toApiError(err).message);
    }
  };

  // People search
  const [peopleQuery, setPeopleQuery] = useState("");
  const [peopleResults, setPeopleResults] = useState<
    { id: number; handle: string; followers_count: number }[]
  >([]);

  useEffect(() => {
    const clean = peopleQuery.trim().replace(/^@/, "");

    if (!clean) {
      setPeopleResults([]);
      return;
    }

    const controller = new AbortController();

    const timer = setTimeout(async () => {
      try {
        const res = await http.get("/users/search", {
          params: { handle: clean, limit: 10 },
          signal: controller.signal,
        });

        setPeopleResults(res.data.data.users);
      } catch {
        if (!controller.signal.aborted) setPeopleResults([]);
      }
    }, 250);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [peopleQuery]);

  return (
    <div className="app-shell">
      <Nav />

      <main className="home-layout">
        <aside className="left-rail">
          <ProfileSummary handle={handle ?? undefined} />

          <nav className="surface side-navigation" aria-label="Your space">
            <span className="eyebrow">YOUR SPACE</span>

            <a className="side-link" href="#discover">
              <span className="side-link-icon">
                <Compass size={16} />
              </span>
              connections
              <ChevronRight size={15} />
            </a>
          </nav>
        </aside>

        <section className="feed-column" aria-label="Home feed">
          <div className="feed-heading">
            <div>
              <span className="eyebrow">WEDNESDAY, DECEMBER 10</span>
              <h1>Your community, in focus.</h1>
              <p>A place for thoughtful work and good ideas.</p>
            </div>

            <span className="feed-sparkle">
              <Sparkles size={19} />
            </span>
          </div>

          {!handle && (
            <form className="surface handle-prompt" onSubmit={saveHandle}>
              <div>
                <strong>Set up your profile handle</strong>
                <p>
                  Your account uses email at sign-in. Choose a handle so your
                  posts have a profile.
                </p>
              </div>

              <div className="handle-controls">
                <input
                  aria-label="Profile handle"
                  value={handleInput}
                  onChange={(event) => setHandleInput(event.target.value)}
                  placeholder="yourhandle"
                />

                <Button type="submit">
                  <Check size={15} /> Save
                </Button>
              </div>
            </form>
          )}

          {error && (
            <p className="form-error" role="alert">
              {error}
            </p>
          )}

          <CreatePost
            body={body}
            setBody={setBody}
            onSubmit={publish}
            saving={saving}
            done={done}
          />

          <div className="section-heading" id="your-posts">
            <div>
              <span className="eyebrow">YOUR COMMUNITY</span>
              <h2>Your feed</h2>
            </div>
          </div>

          {!posts && !error && <PostLoading />}

          {posts && posts.length === 0 && (
            <div className="surface feed-empty">
              <EmptyState title="Your feed is quiet">
                Follow people to see their posts here. You can also be the first
                to share something.
              </EmptyState>
            </div>
          )}

          {posts && posts.length > 0 && (
            <>
              <div className="post-list" aria-label="Home feed">
                {posts.map((post) => (
                  <PostCard key={post.id} post={post} />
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

          {error && !posts && (
            <div className="surface feed-empty">
              <EmptyState title="We couldn't load your feed">
                Check your connection and try again.
              </EmptyState>

              <Button variant="secondary" onClick={() => void load()}>
                Try again
              </Button>
            </div>
          )}
        </section>

        <aside className="right-rail">
          <section className="surface discover-panel" id="discover">
            <div className="panel-heading">
              <div>
                <span className="eyebrow">MAKE A CONNECTION</span>
                <h2>People to know</h2>
              </div>

              <Compass size={18} />
            </div>

            <input
              type="text"
              value={peopleQuery}
              onChange={(e) => setPeopleQuery(e.target.value)}
              placeholder="Search people by handle..."
            />

            {peopleResults.map((person) => (
              <Link
                key={person.id}
                to={`/u/${encodeURIComponent(person.handle)}`}
              >
                @{person.handle} ({person.followers_count} followers)
              </Link>
            ))}

            <UserCard
              name="Maya Chen"
              handle="mayachen"
              role="Product designer"
            />

            <UserCard
              name="Jordan Ellis"
              handle="jordanellis"
              role="Founder, Fieldnotes"
            />

            <UserCard
              name="Samira Patel"
              handle="samirapatel"
              role="Research lead"
            />

            <Link className="panel-link" to="/home#discover">
              Explore the community <ArrowRight size={15} />
            </Link>
          </section>

          <section className="community-panel" id="community">
            <div className="community-icon">
              <Sparkles size={17} />
            </div>

            <div>
              <h2>Good work grows here.</h2>
              <p>
                Share what you know. Find people who care about the details.
              </p>

              <a href="#composer">
                Write your first post <ArrowRight size={14} />
              </a>
            </div>
          </section>

          <footer className="site-footer">
            <Link to="/home">About Mirrormate</Link>
            <span>·</span>
            <span>Built for better connections</span>
            <span>© 2026 Mirrormate</span>
          </footer>
        </aside>
      </main>

      <nav className="mobile-dock" aria-label="Mobile navigation">
        <Link to="/home">
          <Compass size={19} />
          <span>Home</span>
        </Link>

        <a href="#composer">
          <Sparkles size={19} />
          <span>Post</span>
        </a>

        {handle && (
          <Link to={`/u/${encodeURIComponent(handle)}`}>
            <ArrowRight size={19} />
            <span>Profile</span>
          </Link>
        )}
      </nav>
    </div>
  );
}
