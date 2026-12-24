import { useEffect, useRef, useState } from "react";
import { Bell, Home, LogOut, MessageCircle, Search, Users } from "lucide-react";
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
  const location = useLocation();

  const { user } = useAppSelector((state) => state.auth);

  const email = user?.email ?? null;
  const handle = user?.handle ?? null;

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
        const response = await http.get<{
          data: { users: SearchUser[] };
        }>("/users/search", {
          params: { handle: clean, limit: 10 },
          signal: controller.signal,
        });

        setResults(response.data.data.users ?? []);
        setOpen(true);
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(toApiError(err).message);
          setResults([]);
          setOpen(true);
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }, 250);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [query]);

  useEffect(() => {
    const onClickOutside = (event: MouseEvent) => {
      if (
        searchRef.current &&
        !searchRef.current.contains(event.target as Node)
      ) {
        setOpen(false);
      }
    };

    document.addEventListener("mousedown", onClickOutside);

    return () => {
      document.removeEventListener("mousedown", onClickOutside);
    };
  }, []);

  const search = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    const target = results[0]?.handle ?? normalizeHandle(query);

    if (target) {
      setOpen(false);
      navigate(`/u/${encodeURIComponent(target)}`);
    }
  };

  const logoutUser = () => {
    dispatch(logout());
    navigate("/", { replace: true });
  };

  return (
    <header className="sticky top-0 z-50 h-16 border-b border-gray-200 bg-white">
      <div className="mx-auto flex h-full max-w-7xl items-center gap-3 px-3 sm:gap-5 sm:px-6">
        {/* Brand */}
        <Link
          to="/home"
          aria-label="Mirrormate home"
          className="flex shrink-0 items-center gap-2"
        >
          <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-900 text-xl font-bold text-white">
            m
          </span>

          <span className="hidden text-lg font-bold tracking-tight text-slate-900 sm:block">
            mirrormate
          </span>
        </Link>

        {/* Search */}
        <form
          ref={searchRef}
          className="relative flex min-w-0 flex-1 sm:max-w-xs"
          role="search"
          onSubmit={search}
        >
          <div className="flex h-10 w-full items-center gap-2 rounded-lg border border-transparent bg-gray-100 px-3 transition focus-within:border-blue-300 focus-within:bg-white">
            <Search size={17} className="shrink-0 text-gray-500" />

            <input
              aria-label="Search people"
              value={query}
              onFocus={() => query.trim() && setOpen(true)}
              onChange={(event) => {
                setQuery(event.target.value);
                setOpen(true);
              }}
              placeholder="Search people"
              className="w-full min-w-0 bg-transparent text-sm text-slate-900 outline-none placeholder:text-gray-500"
            />

            <kbd className="hidden shrink-0 rounded border border-gray-200 px-1.5 py-0.5 text-[10px] text-gray-400 lg:block">
              ⌘K
            </kbd>
          </div>

          {open && query.trim() && (
            <div className="absolute left-0 right-0 top-full z-50 mt-2 max-h-72 overflow-y-auto rounded-xl border border-gray-200 bg-white p-2 shadow-lg">
              {loading && (
                <div className="px-3 py-3 text-sm text-gray-500">
                  Searching...
                </div>
              )}

              {!loading && error && (
                <div className="px-3 py-3 text-sm text-red-500">{error}</div>
              )}

              {!loading && !error && results.length === 0 && (
                <div className="px-3 py-3 text-sm text-gray-500">
                  No users found
                </div>
              )}

              {!loading &&
                !error &&
                results.map((result) => (
                  <Link
                    key={result.id}
                    to={`/u/${encodeURIComponent(result.handle)}`}
                    onClick={() => {
                      setOpen(false);
                      setQuery("");
                    }}
                    className="flex items-center gap-3 rounded-lg px-3 py-2 transition hover:bg-gray-50"
                  >
                    <Avatar name={result.handle} size="sm" />

                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold text-slate-900">
                        @{result.handle}
                      </p>
                      <p className="text-xs text-gray-500">
                        {result.followers_count} followers
                      </p>
                    </div>
                  </Link>
                ))}
            </div>
          )}
        </form>

        {/* Main navigation */}
        <nav
          aria-label="Main navigation"
          className="ml-auto flex h-full shrink-0 items-center gap-2 sm:gap-5"
        >
          <Link
            to="/home"
            aria-current={location.pathname === "/home" ? "page" : undefined}
            className={`flex h-full flex-col items-center justify-center gap-1 border-b-2 px-2 text-xs transition sm:px-3 ${
              location.pathname === "/home"
                ? "border-blue-600 text-blue-600"
                : "border-transparent text-gray-500 hover:text-slate-900"
            }`}
          >
            <Home size={19} />
            <span className="hidden sm:block">Home</span>
          </Link>

          <button
            type="button"
            disabled
            title="Network is coming soon"
            className="flex h-full cursor-not-allowed flex-col items-center justify-center gap-1 border-b-2 border-transparent px-2 text-xs text-gray-400 sm:px-3"
          >
            <Users size={19} />
            <span className="hidden sm:block">Network</span>
          </button>

          <button
            type="button"
            disabled
            title="Messaging is coming soon"
            className="flex h-full cursor-not-allowed flex-col items-center justify-center gap-1 border-b-2 border-transparent px-2 text-xs text-gray-400 sm:px-3"
          >
            <MessageCircle size={19} />
            <span className="hidden sm:block">Messaging</span>
          </button>

          <button
            type="button"
            title="No new notifications"
            aria-label="Notifications"
            className="flex h-full flex-col items-center justify-center gap-1 border-b-2 border-transparent px-2 text-xs text-gray-500 transition hover:text-slate-900 sm:px-3"
          >
            <Bell size={19} />
            <span className="hidden sm:block">Notifications</span>
          </button>
        </nav>

        {/* Profile and logout */}
        <div className="flex h-full shrink-0 items-center gap-3 border-l border-gray-200 pl-3 sm:pl-5">
          <details className="group relative">
            <summary className="flex cursor-pointer list-none flex-col items-center gap-0.5">
              <Avatar name={handle || email || "Mirrormate"} size="sm" />
              <span className="hidden text-[10px] text-gray-600 sm:block">
                Me
              </span>
            </summary>

            <div className="absolute right-0 top-full z-50 mt-3 w-48 rounded-xl border border-gray-200 bg-white p-2 shadow-lg">
              {handle && (
                <Link
                  to={`/u/${encodeURIComponent(handle)}`}
                  onClick={(event) => {
                    event.currentTarget
                      .closest("details")
                      ?.removeAttribute("open");
                  }}
                  className="block rounded-lg px-3 py-2.5 text-sm text-slate-800 transition hover:bg-gray-100"
                >
                  View Profile
                </Link>
              )}
            </div>
          </details>

          <button
            type="button"
            onClick={logoutUser}
            title="Log out"
            aria-label="Log out"
            className="flex h-9 w-9 items-center justify-center rounded-lg text-gray-500 transition hover:bg-red-50 hover:text-red-600"
          >
            <LogOut size={19} />
          </button>
        </div>
      </div>
    </header>
  );
}
