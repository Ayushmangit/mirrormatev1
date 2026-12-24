import { useEffect, useRef, useState } from "react";
import { Bell, Compass, Home as HomeIcon, LogOut, Search } from "lucide-react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { http, toApiError } from "../services/http";
import { logout } from "../store/authSlice";
import { useAppDispatch, useAppSelector } from "../store/hooks";
import { Avatar } from "../components/Ui";
import { normalizeHandle } from "../utils/format";

interface SearchUser {
  id: number;
  handle: string;
  followers_count: number;
}

export default function Nav() {
  const dispatch = useAppDispatch();
  const navigate = useNavigate();
  const { user } = useAppSelector((s) => s.auth);
  const email = user?.email ?? null;
  const handle = user?.handle ?? null;
  const location = useLocation();

  const [query, setQuery] = useState("");
  const [results, setResults] = useState<SearchUser[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState(false);
  const searchRef = useRef<HTMLFormElement>(null);

  useEffect(() => {
    const clean = normalizeHandle(query);
    if (!clean) {
      setResults([]);
      setError(null);
      setLoading(false);
      return;
    }

    const controller = new AbortController();
    const timer = setTimeout(async () => {
      setLoading(true);
      setError(null);
      try {
        const res = await http.get<{ data: { users: SearchUser[] } }>(
          "/users/search",
          {
            params: { handle: clean, limit: 10 },
            signal: controller.signal,
          },
        );
        setResults(res.data.data.users ?? []);
        setOpen(true);
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(toApiError(err).message);
          setResults([]);
          setOpen(true);
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }, 250);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [query]);

  useEffect(() => {
    const onClickOutside = (e: MouseEvent) => {
      if (searchRef.current && !searchRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", onClickOutside);
    return () => document.removeEventListener("mousedown", onClickOutside);
  }, []);

  const search = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const target = results[0]?.handle ?? normalizeHandle(query);
    if (target) {
      setOpen(false);
      navigate(`/u/${encodeURIComponent(target)}`);
    }
  };

  return (
    <header className="topbar">
      <div className="topbar-inner">
        <Link className="brand" to="/home" aria-label="Mirrormate home">
          <span className="brand-mark">m</span>
          <span>mirrormate</span>
        </Link>

        <form
          ref={searchRef}
          className="nav-search"
          role="search"
          onSubmit={search}
        >
          <Search size={17} />
          <input
            aria-label="Search people"
            value={query}
            onFocus={() => query.trim() && setOpen(true)}
            onChange={(event) => {
              setQuery(event.target.value);
              setOpen(true);
            }}
            placeholder="Search people"
          />
          <kbd>⌘K</kbd>

          {open && query.trim() && (
            <div className="nav-search-dropdown" role="listbox">
              {loading && <div className="nav-search-status">Searching...</div>}
              {!loading && error && (
                <div className="nav-search-status">{error}</div>
              )}
              {!loading && !error && results.length === 0 && (
                <div className="nav-search-status">No users found</div>
              )}
              {!loading &&
                !error &&
                results.map((user) => (
                  <Link
                    key={user.id}
                    className="nav-search-item"
                    to={`/u/${encodeURIComponent(user.handle)}`}
                    onClick={() => {
                      setOpen(false);
                      setQuery("");
                    }}
                  >
                    <Avatar name={user.handle} size="sm" />
                    <div>
                      <div className="nav-search-handle">@{user.handle}</div>
                      <div className="nav-search-meta">
                        {user.followers_count} followers
                      </div>
                    </div>
                  </Link>
                ))}
            </div>
          )}
        </form>

        <nav className="nav-links" aria-label="Main navigation">
          <Link
            className={
              location.pathname === "/home" ? "nav-item active" : "nav-item"
            }
            to="/home"
          >
            <HomeIcon size={18} />
            <span>Home</span>
          </Link>
          <Link className="nav-item" to="/discover">
            <Compass size={18} />
            <span>Discover</span>
          </Link>
        </nav>

        <div className="nav-actions">
          <button
            className="icon-button notifications-button"
            type="button"
            title="No new notifications"
            aria-label="Notifications"
          >
            <Bell size={19} />
          </button>
          {handle ? (
            <Link
              className="nav-avatar-link"
              to={`/u/${encodeURIComponent(handle)}`}
              aria-label="Open your profile"
            >
              <Avatar name={handle} size="sm" />
            </Link>
          ) : (
            <Avatar name={email || "Mirrormate"} size="sm" />
          )}
          <button
            className="icon-button logout-button"
            type="button"
            title="Log out"
            aria-label="Log out"
            onClick={() => {
              dispatch(logout());
              navigate("/", { replace: true });
            }}
          >
            <LogOut size={17} />
          </button>
        </div>
      </div>
    </header>
  );
}
