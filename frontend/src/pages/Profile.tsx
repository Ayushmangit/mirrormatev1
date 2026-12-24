
import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import Edit from "./Edit";
import { createPortal } from "react-dom";

import {
  ArrowLeft,
  MapPin,
  GraduationCap,
  MessageCircle,
  Pencil,
  UserPlus,
  Check,
} from "lucide-react";

import { followService } from "../services/followService";
import { type ApiError, toApiError } from "../services/http";
import { postService } from "../services/postService";
import { useAppSelector } from "../store/hooks";
import type { Post, User } from "../types/api";
import { normalizeHandle } from "../utils/format";

import Nav from "./Nav";
import { PostCard } from "./Posts";

// Optional fields for future profile API integration
interface ProfileDetails {
  full_name?: string;
  location?: string;
  gender?: string;
  show_gender?: boolean;
  skills?: string[];
  educations?: {
    institution: string;
    degree?: string;
  }[];
}

export default function Profile() {
  const { handle: raw = "" } = useParams();
  const handle = normalizeHandle(decodeURIComponent(raw));

  return <ProfileContent key={handle} handle={handle} />;
}

function ProfileContent({ handle }: { handle: string }) {
  const { user } = useAppSelector((s) => s.auth);
  const [isEditOpen, setIsEditOpen] = useState(false);
  const isMe = user?.handle === handle;
  const userId = user?.id ?? null;

  const profile: (User & ProfileDetails) | null =
    isMe ? user : null;

  const fullName = profile?.full_name?.trim();
  const skills = profile?.skills ?? [];
  const education = profile?.educations ?? [];

  const [posts, setPosts] = useState<Post[] | null>(null);
  const [nextCursor, setNextCursor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  const [following, setFollowing] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);
  const [followError, setFollowError] = useState<string | null>(null);

  // Load profile posts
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

  // Load more posts
  const loadMore = async () => {
    if (nextCursor === null || loadingMore) return;

    setLoadingMore(true);
    setError(null);

    try {
      const page = await postService.listPage(
        handle,
        20,
        nextCursor
      );

      setPosts((current) => {
        const existing = current ?? [];
        const ids = new Set(existing.map((post) => post.id));

        return [
          ...existing,
          ...page.posts.filter((post) => !ids.has(post.id)),
        ];
      });

      setNextCursor(page.next_cursor);
    } catch (e) {
      setError(toApiError(e));
    } finally {
      setLoadingMore(false);
    }
  };

  // Follow and unfollow
  const toggle = async () => {
    if (userId === null || isMe || busy) return;

    setBusy(true);
    setFollowError(null);

    try {
      if (following === true) {
        await followService.unfollow(handle);
        setFollowing(false);
      } else {
        await followService.follow(handle);
        setFollowing(true);
      }
    } catch (e) {
      setFollowError(toApiError(e).message);
    } finally {
      setBusy(false);
    }
  };

  const notFound = error?.status === 404 && posts === null;

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <Nav />

      <main className="mx-auto w-full max-w-5xl px-4 py-6 pb-24 sm:px-6 lg:px-8 md:pb-6">

        {/* Back Button */}

        <Link
          to="/home"
          className="mb-5 inline-flex items-center gap-2 text-sm font-medium text-slate-500 transition hover:text-blue-600"
        >
          <ArrowLeft size={16} />
          Back to your space
        </Link>

        {notFound ? (
          <section className="rounded-xl border border-slate-200 bg-white p-10 text-center">
            <h2 className="text-lg font-semibold text-slate-900">
              @{handle} isn't here yet
            </h2>

            <p className="mt-2 text-sm text-slate-500">
              Check the username and try again.
            </p>
          </section>
        ) : (
          <>
            {/* Main Profile Card */}

            <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">

              {/* Original Banner */}

              <div className="relative h-40 overflow-hidden sm:h-52">

                <img
                  src="https://images.unsplash.com/photo-1497366754035-f200968a6e72?auto=format&fit=crop&w=1600&q=80"
                  alt="A bright, collaborative workspace"
                  className="h-full w-full object-cover object-center"
                />

                <div className="absolute inset-0 bg-gradient-to-t from-slate-900/40 to-transparent" />

                <span className="absolute bottom-4 right-5 text-xs font-semibold tracking-widest text-white">
                  MIRRORMATE · COMMUNITY
                </span>

              </div>

              {/* Profile Information */}

              <div className="flex flex-col gap-5 px-5 pb-6 pt-5 sm:flex-row sm:items-start sm:px-7">

                {/* Profile Avatar */}

                <div className="relative -mt-14 flex h-24 w-24 shrink-0 items-center justify-center rounded-full border-4 border-white bg-blue-100 text-3xl font-bold uppercase text-blue-700 shadow-sm sm:h-28 sm:w-28">
                  {(fullName || handle).charAt(0)}
                </div>

                {/* Name and Personal Details */}

                <div className="min-w-0 flex-1">

                  <span className="text-xs font-semibold uppercase tracking-wider text-blue-600">
                    Member Profile
                  </span>

                  <h1 className="mt-1 break-words text-2xl font-bold text-slate-900 sm:text-3xl">
                    {fullName || `@${handle}`}
                  </h1>

                  {fullName && (
                    <p className="mt-1 text-sm text-slate-500">
                      @{handle}
                    </p>
                  )}

                  {/* Optional Gender */}

                  {profile?.show_gender && profile.gender && (
                    <p className="mt-1 text-sm text-slate-500">
                      {profile.gender}
                    </p>
                  )}

                  {/* Location */}

                  <div className="mt-3 flex items-center gap-2 text-sm text-slate-500">
                    <MapPin size={16} />

                    <span>
                      {profile?.location || "Location unavailable"}
                    </span>
                  </div>

                  {/* College */}

                  <div className="mt-2 flex items-center gap-2 text-sm text-slate-500">
                    <GraduationCap size={17} />

                    <span>
                      {education.length > 0
                        ? education
                          .map((item) => item.institution)
                          .join(" · ")
                        : "Education unavailable"}
                    </span>
                  </div>

                  {/* Skills */}

                  <div className="mt-4">

                    <h2 className="mb-2 text-xs font-semibold uppercase tracking-wider text-slate-500">
                      Skills
                    </h2>

                    {skills.length > 0 ? (
                      <div className="flex flex-wrap gap-2">

                        {skills.map((skill) => (
                          <span
                            key={skill}
                            className="rounded-full bg-blue-50 px-3 py-1 text-xs font-medium text-blue-700"
                          >
                            {skill}
                          </span>
                        ))}

                      </div>
                    ) : (
                      <p className="text-sm text-slate-400">
                        Skills unavailable
                      </p>
                    )}

                  </div>

                </div>

                {/* Profile Action Buttons */}

                <div className="flex shrink-0 flex-wrap items-center gap-2 sm:pt-2">

                  {isMe ? (
                    <button
                      type="button"
                      onClick={() => setIsEditOpen(true)}
                      className="rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-blue-700"
                    >
                      Edit Profile
                    </button>
                  ) : (
                    <>
                      <button
                        type="button"
                        onClick={() => void toggle()}
                        disabled={busy || userId === null}
                        className={`inline-flex items-center justify-center gap-2 rounded-lg px-4 py-2.5 text-sm font-semibold transition disabled:cursor-not-allowed disabled:opacity-50 ${following === true
                          ? "border border-blue-600 bg-white text-blue-600 hover:bg-blue-50"
                          : "bg-blue-600 text-white hover:bg-blue-700"
                          }`}
                      >
                        {following === true ? (
                          <Check size={16} />
                        ) : (
                          <UserPlus size={16} />
                        )}

                        {busy
                          ? "Updating..."
                          : following === true
                            ? "Following"
                            : "Follow"}
                      </button>

                      <button
                        type="button"
                        disabled
                        title="Messaging is not available yet"
                        className="inline-flex cursor-not-allowed items-center justify-center gap-2 rounded-lg border border-slate-200 px-4 py-2.5 text-sm font-semibold text-slate-500 opacity-60"
                      >
                        <MessageCircle size={16} />
                        Message
                      </button>
                    </>
                  )}

                </div>

              </div>

              {/* Profile Metrics */}

              <div className="flex items-center gap-8 border-t border-slate-100 px-6 py-4 sm:px-8">

                <div>
                  <strong className="block text-xl font-bold text-slate-900">
                    {profile?.followers_count ?? "—"}
                  </strong>

                  <span className="text-xs text-slate-500">
                    Followers
                  </span>
                </div>

                <div className="h-9 w-px bg-slate-200" />

                <div>
                  <strong className="block text-xl font-bold text-slate-900">
                    {posts?.length ?? "—"}
                  </strong>

                  <span className="text-xs text-slate-500">
                    Posts loaded
                  </span>
                </div>

              </div>

              {/* Follow Error */}

              {followError && (
                <p
                  role="alert"
                  className="mx-5 mb-5 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600"
                >
                  {followError}
                </p>
              )}

            </section>

            {/* Posts Section */}

            <section className="mt-6 flex flex-col gap-4">

              <div className="border-b border-slate-200 pb-3">

                <span className="text-xs font-semibold uppercase tracking-wider text-blue-600">
                  The Conversation
                </span>

                <h2 className="mt-1 text-xl font-bold text-slate-900">
                  {isMe
                    ? "Your Posts"
                    : `Posts by ${fullName || `@${handle}`}`}
                </h2>

              </div>

              {/* Loading State */}

              {!posts && !error && (
                <div
                  role="status"
                  className="flex items-center justify-center gap-3 rounded-xl border border-slate-200 bg-white p-10"
                >
                  <div className="h-7 w-7 animate-spin rounded-full border-4 border-blue-200 border-t-blue-600" />

                  <span className="text-sm text-slate-500">
                    Loading posts...
                  </span>
                </div>
              )}

              {/* Empty Posts */}

              {posts && posts.length === 0 && !error && (
                <div className="rounded-xl border border-slate-200 bg-white p-10 text-center">

                  <h3 className="font-semibold text-slate-900">
                    No posts yet
                  </h3>

                  <p className="mt-2 text-sm text-slate-500">
                    When this member shares something,
                    it will appear here.
                  </p>

                </div>
              )}

              {/* Display Posts */}

              {posts && posts.length > 0 && (
                <>
                  <div
                    className="flex flex-col gap-4"
                    aria-label="Profile posts"
                  >
                    {posts.map((post) => (
                      <PostCard
                        key={post.id}
                        post={post}
                        handle={handle}
                      />
                    ))}
                  </div>

                  {nextCursor !== null && !error && (
                    <div className="flex justify-center py-4">

                      <button
                        type="button"
                        onClick={() => void loadMore()}
                        disabled={loadingMore}
                        className="rounded-lg border border-blue-600 px-5 py-2.5 text-sm font-semibold text-blue-600 transition hover:bg-blue-50 disabled:opacity-50"
                      >
                        {loadingMore
                          ? "Loading..."
                          : "Load more"}
                      </button>

                    </div>
                  )}
                </>
              )}

              {/* Error State */}

              {error && !notFound && (
                <div className="rounded-xl border border-red-200 bg-white p-6 text-center">

                  <p
                    role="alert"
                    className="text-sm text-red-600"
                  >
                    {error.message}
                  </p>

                  <button
                    type="button"
                    onClick={() => {
                      if (posts && nextCursor !== null) {
                        void loadMore();
                      } else {
                        void load();
                      }
                    }}
                    className="mt-4 rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-blue-700"
                  >
                    Try again
                  </button>

                </div>
              )}

            </section>
          </>
        )}

      </main>
      {isMe && isEditOpen && createPortal(
        <div className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/50 p-4">
          <div className="relative max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-xl bg-white">

            <button
              type="button"
              onClick={() => setIsEditOpen(false)}
              className="absolute right-4 top-4 z-10 text-2xl"
            >
              ×
            </button>

            <Edit />

          </div>
        </div>,
        document.body
      )}
    </div>
  );
}
