import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { createPortal } from "react-dom";
import {
  ArrowLeft,
  BriefcaseBusiness,
  Check,
  Code2,
  GraduationCap,
  Languages,
  MapPin,
  MessageCircle,
  Pencil,
  UserPlus,
} from "lucide-react";

import Edit from "./Edit";
import Nav from "./Nav";
import { PostCard } from "./Posts";

import { followService } from "../services/followService";
import { type ApiError, toApiError } from "../services/http";
import { postService } from "../services/postService";

import { useAppDispatch, useAppSelector } from "../store/hooks";
import {
  getEducation,
  getEmployments,
  getSkills,
} from "../store/profileThunks";

import type { Post } from "../types/api";
import { normalizeHandle } from "../utils/format";

interface EducationRecord {
  id: number;
  institution: string;
  degree?: string;
  field_of_study?: string;
  start_date?: string;
  end_date?: string;
}

interface EmploymentRecord {
  id: number;
  company_id?: number;
  job_title: string;
  employment_type?: string;
  location?: string;
  start_date?: string;
  end_date?: string;
  description?: string;
  company?: {
    id?: number;
    name?: string;
    industry?: string;
    website?: string;
  };
}

interface SkillsRecord {
  skills?: string[];
  language?: string[];
}

export default function Profile() {
  const { handle: raw = "" } = useParams();
  const handle = normalizeHandle(decodeURIComponent(raw));

  return <ProfileContent key={handle} handle={handle} />;
}

function ProfileContent({ handle }: { handle: string }) {
  const dispatch = useAppDispatch();

  const { user } = useAppSelector((state) => state.auth);
  const profileState = useAppSelector((state) => state.profile);

  const isMe = user?.handle === handle;
  const userId = user?.id ?? null;

  const [isEditOpen, setIsEditOpen] = useState(false);

  const [posts, setPosts] = useState<Post[] | null>(null);
  const [nextCursor, setNextCursor] = useState<number | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [postError, setPostError] = useState<ApiError | null>(null);

  const [following, setFollowing] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);
  const [followError, setFollowError] = useState<string | null>(null);

  const [detailsError, setDetailsError] = useState<string | null>(null);

  const observerRef = useRef<HTMLDivElement | null>(null);
  const loadingMoreRef = useRef(false);
  const cursorRef = useRef<number | null>(null);
  const initialRequestRef = useRef(0);

  const educationResponse = profileState.education as {
    educations?: EducationRecord[];
  } | null;

  const skillsResponse = profileState.skills as {
    skill?: SkillsRecord;
  } | null;

  const employmentResponse = profileState.employments as {
    employments?: EmploymentRecord[];
  } | null;

  const education = isMe ? (educationResponse?.educations ?? []) : [];

  const skills = isMe ? (skillsResponse?.skill?.skills ?? []) : [];

  const languages = isMe ? (skillsResponse?.skill?.language ?? []) : [];

  const employments = employmentResponse?.employments ?? [];

  const loadingEducation = isMe && profileState.educationStatus === "loading";

  const loadingSkills = isMe && profileState.skillsStatus === "loading";

  const loadingEmployment = profileState.employmentStatus === "loading";

  const latestEmployment = employments[0];

  const headline = latestEmployment
    ? `${latestEmployment.job_title}${
        latestEmployment.company?.name
          ? ` at ${latestEmployment.company.name}`
          : ""
      }`
    : null;

  const location = latestEmployment?.location;

  // Load education, skills, and employment.
  const loadProfileDetails = useCallback(async () => {
    setDetailsError(null);

    const requests = [dispatch(getEmployments(handle)).unwrap()];

    if (isMe) {
      requests.push(
        dispatch(getEducation()).unwrap(),
        dispatch(getSkills()).unwrap(),
      );
    }

    const results = await Promise.allSettled(requests);

    if (results.some((result) => result.status === "rejected")) {
      setDetailsError("Some profile details could not be loaded.");
    }
  }, [dispatch, handle, isMe]);

  useEffect(() => {
    void loadProfileDetails();
  }, [loadProfileDetails]);

  // Load the first page of posts.
  const load = useCallback(async () => {
    const requestId = ++initialRequestRef.current;

    setPosts(null);
    setNextCursor(null);
    cursorRef.current = null;
    setPostError(null);
    setLoadingMore(false);
    loadingMoreRef.current = false;

    try {
      const page = await postService.listPage(handle, 20);

      if (requestId !== initialRequestRef.current) return;

      setPosts(page.posts);
      setNextCursor(page.next_cursor);
      cursorRef.current = page.next_cursor;
    } catch (error) {
      if (requestId !== initialRequestRef.current) return;

      setPostError(toApiError(error));
    }
  }, [handle]);

  useEffect(() => {
    void load();

    return () => {
      initialRequestRef.current++;
    };
  }, [load]);

  // Load the next page of posts.
  const loadMore = useCallback(async () => {
    const cursor = cursorRef.current;

    if (cursor === null || loadingMoreRef.current || postError !== null) {
      return;
    }

    loadingMoreRef.current = true;
    setLoadingMore(true);
    setPostError(null);

    try {
      const page = await postService.listPage(handle, 20, cursor);

      setPosts((current) => {
        const existing = current ?? [];
        const existingIds = new Set(existing.map((post) => post.id));

        const newPosts = page.posts.filter((post) => !existingIds.has(post.id));

        return [...existing, ...newPosts];
      });

      cursorRef.current = page.next_cursor;
      setNextCursor(page.next_cursor);
    } catch (error) {
      setPostError(toApiError(error));
    } finally {
      loadingMoreRef.current = false;
      setLoadingMore(false);
    }
  }, [handle, postError]);

  // Automatically load more posts when the sentinel is visible.
  useEffect(() => {
    const target = observerRef.current;

    if (!target || !posts || nextCursor === null || postError) {
      return;
    }

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting) {
          void loadMore();
        }
      },
      {
        root: null,
        rootMargin: "400px",
        threshold: 0,
      },
    );

    observer.observe(target);

    return () => observer.disconnect();
  }, [posts, nextCursor, postError, loadMore]);

  // Follow and unfollow.
  const toggleFollow = async () => {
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
    } catch (error) {
      setFollowError(toApiError(error).message);
    } finally {
      setBusy(false);
    }
  };

  const notFound = postError?.status === 404 && posts === null;

  return (
    <div className="min-h-screen bg-slate-100 text-slate-900">
      <Nav />

      <main className="mx-auto w-full max-w-6xl px-4 py-6 pb-24 sm:px-6 lg:px-8">
        <Link
          to="/home"
          className="mb-5 inline-flex items-center gap-2 text-sm font-medium text-slate-500 transition hover:text-blue-600"
        >
          <ArrowLeft size={16} />
          Back to your space
        </Link>

        {notFound ? (
          <section className="rounded-xl border border-slate-200 bg-white p-10 text-center">
            <h2 className="text-lg font-semibold">@{handle} isn't here yet</h2>
            <p className="mt-2 text-sm text-slate-500">
              Check the username and try again.
            </p>
          </section>
        ) : (
          <div className="grid grid-cols-1 items-start gap-5 lg:grid-cols-[minmax(0,2fr)_minmax(280px,1fr)]">
            <div className="min-w-0 space-y-5">
              {/* Profile header */}
              <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
                <div className="relative h-36 bg-gradient-to-r from-blue-900 via-blue-700 to-sky-500 sm:h-48">
                  <div className="absolute inset-0 bg-gradient-to-t from-black/20 to-transparent" />
                  <span className="absolute bottom-4 right-5 text-xs font-semibold tracking-widest text-white">
                    MIRRORMATE
                  </span>
                </div>

                <div className="px-5 pb-5 sm:px-7">
                  <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div className="-mt-12 flex h-24 w-24 items-center justify-center rounded-full border-4 border-white bg-blue-100 text-3xl font-bold uppercase text-blue-700 shadow-sm">
                      {handle.charAt(0)}
                    </div>

                    <div className="flex flex-wrap gap-2 sm:pb-2">
                      {isMe ? (
                        <button
                          type="button"
                          onClick={() => setIsEditOpen(true)}
                          className="inline-flex items-center gap-2 rounded-full border border-blue-600 px-5 py-2 text-sm font-semibold text-blue-600 transition hover:bg-blue-50"
                        >
                          <Pencil size={15} />
                          Edit profile
                        </button>
                      ) : (
                        <>
                          <button
                            type="button"
                            onClick={() => void toggleFollow()}
                            disabled={busy || userId === null}
                            className={`inline-flex items-center gap-2 rounded-full px-5 py-2 text-sm font-semibold transition disabled:cursor-not-allowed disabled:opacity-50 ${
                              following
                                ? "border border-blue-600 text-blue-600 hover:bg-blue-50"
                                : "bg-blue-600 text-white hover:bg-blue-700"
                            }`}
                          >
                            {following ? (
                              <Check size={16} />
                            ) : (
                              <UserPlus size={16} />
                            )}
                            {busy
                              ? "Updating..."
                              : following
                                ? "Following"
                                : "Follow"}
                          </button>

                          <button
                            type="button"
                            disabled
                            title="Messaging is not available yet"
                            className="inline-flex cursor-not-allowed items-center gap-2 rounded-full border border-slate-300 px-5 py-2 text-sm font-semibold text-slate-400"
                          >
                            <MessageCircle size={16} />
                            Message
                          </button>
                        </>
                      )}
                    </div>
                  </div>

                  <div className="mt-4">
                    <h1 className="text-2xl font-bold tracking-tight">
                      @{handle}
                    </h1>

                    <p className="mt-1 text-sm text-slate-500">
                      {headline ?? "MirrorMate member"}
                    </p>

                    {location && (
                      <p className="mt-3 flex items-center gap-2 text-sm text-slate-500">
                        <MapPin size={15} />
                        {location}
                      </p>
                    )}

                    <p className="mt-3 text-sm text-slate-500">
                      <strong className="text-slate-900">
                        {user?.followers_count ?? 0}
                      </strong>{" "}
                      followers
                    </p>
                  </div>

                  {followError && (
                    <p
                      role="alert"
                      className="mt-4 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600"
                    >
                      {followError}
                    </p>
                  )}
                </div>
              </section>

              {/* About */}
              <section className="rounded-xl border border-slate-200 bg-white p-5 sm:p-6">
                <h2 className="text-lg font-bold">About</h2>
                <p className="mt-3 text-sm leading-6 text-slate-500">
                  {isMe
                    ? "Add a summary about yourself to introduce your experience, interests, and professional journey."
                    : `Explore @${handle}'s posts, experience, and professional background.`}
                </p>
              </section>

              {/* Activity */}
              <section className="rounded-xl border border-slate-200 bg-white p-5 sm:p-6">
                <div className="mb-5">
                  <h2 className="text-lg font-bold">Activity</h2>
                  <p className="mt-1 text-sm text-slate-500">
                    {isMe ? "Your posts" : `Posts by @${handle}`}
                  </p>
                </div>

                {!posts && !postError && (
                  <div
                    role="status"
                    className="flex items-center justify-center gap-3 py-10"
                  >
                    <div className="h-6 w-6 animate-spin rounded-full border-4 border-blue-200 border-t-blue-600" />
                    <span className="text-sm text-slate-500">
                      Loading posts...
                    </span>
                  </div>
                )}

                {posts && posts.length === 0 && !postError && (
                  <div className="py-10 text-center">
                    <p className="font-semibold text-slate-800">No posts yet</p>
                    <p className="mt-2 text-sm text-slate-500">
                      When this member shares something, it will appear here.
                    </p>
                  </div>
                )}

                {posts && posts.length > 0 && (
                  <div className="flex flex-col gap-4">
                    {posts.map((post) => (
                      <PostCard key={post.id} post={post} handle={handle} />
                    ))}
                  </div>
                )}

                {postError && !notFound && (
                  <div className="py-5 text-center">
                    <p role="alert" className="text-sm text-red-600">
                      {postError.message}
                    </p>
                    <button
                      type="button"
                      onClick={() => {
                        if (posts && cursorRef.current !== null) {
                          setPostError(null);
                        } else {
                          void load();
                        }
                      }}
                      className="mt-3 rounded-full bg-blue-600 px-5 py-2 text-sm font-semibold text-white hover:bg-blue-700"
                    >
                      Try again
                    </button>
                  </div>
                )}

                {/* Infinite scroll sentinel */}
                {posts && nextCursor !== null && !postError && (
                  <div
                    ref={observerRef}
                    className="flex min-h-16 items-center justify-center py-5"
                    aria-live="polite"
                  >
                    {loadingMore && (
                      <div className="flex items-center gap-2 text-sm text-slate-500">
                        <div className="h-5 w-5 animate-spin rounded-full border-2 border-blue-200 border-t-blue-600" />
                        Loading more posts...
                      </div>
                    )}
                  </div>
                )}

                {posts &&
                  posts.length > 0 &&
                  nextCursor === null &&
                  !postError && (
                    <p className="py-5 text-center text-xs text-slate-400">
                      You're all caught up.
                    </p>
                  )}
              </section>
            </div>

            {/* Profile sidebar */}
            <aside className="space-y-5">
              {/* Experience */}
              <section className="rounded-xl border border-slate-200 bg-white p-5">
                <div className="mb-4 flex items-center gap-2">
                  <BriefcaseBusiness size={19} className="text-blue-600" />
                  <h2 className="font-bold">Experience</h2>
                </div>

                {loadingEmployment ? (
                  <p className="text-sm text-slate-400">
                    Loading experience...
                  </p>
                ) : employments.length > 0 ? (
                  <div className="space-y-5">
                    {employments.map((employment) => (
                      <div
                        key={employment.id}
                        className="border-b border-slate-100 pb-4 last:border-0 last:pb-0"
                      >
                        <h3 className="text-sm font-semibold">
                          {employment.job_title}
                        </h3>
                        <p className="mt-1 text-sm text-slate-600">
                          {employment.company?.name ?? "Company"}
                        </p>
                        {employment.employment_type && (
                          <p className="mt-1 text-xs text-slate-400">
                            {employment.employment_type}
                          </p>
                        )}
                        {employment.location && (
                          <p className="mt-1 text-xs text-slate-400">
                            {employment.location}
                          </p>
                        )}
                        {(employment.start_date || employment.end_date) && (
                          <p className="mt-1 text-xs text-slate-400">
                            {employment.start_date ?? ""}
                            {employment.end_date
                              ? ` – ${employment.end_date}`
                              : " – Present"}
                          </p>
                        )}
                        {employment.description && (
                          <p className="mt-2 text-sm leading-5 text-slate-500">
                            {employment.description}
                          </p>
                        )}
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="text-sm text-slate-400">
                    No experience added yet.
                  </p>
                )}
              </section>

              {/* Education */}
              {isMe && (
                <section className="rounded-xl border border-slate-200 bg-white p-5">
                  <div className="mb-4 flex items-center gap-2">
                    <GraduationCap size={19} className="text-blue-600" />
                    <h2 className="font-bold">Education</h2>
                  </div>

                  {loadingEducation ? (
                    <p className="text-sm text-slate-400">
                      Loading education...
                    </p>
                  ) : education.length > 0 ? (
                    <div className="space-y-4">
                      {education.map((item) => (
                        <div
                          key={item.id}
                          className="border-b border-slate-100 pb-4 last:border-0 last:pb-0"
                        >
                          <h3 className="text-sm font-semibold">
                            {item.institution}
                          </h3>
                          {(item.degree || item.field_of_study) && (
                            <p className="mt-1 text-sm text-slate-500">
                              {[item.degree, item.field_of_study]
                                .filter(Boolean)
                                .join(" · ")}
                            </p>
                          )}
                          {(item.start_date || item.end_date) && (
                            <p className="mt-1 text-xs text-slate-400">
                              {item.start_date ?? ""}
                              {item.end_date
                                ? ` – ${item.end_date}`
                                : " – Present"}
                            </p>
                          )}
                        </div>
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-slate-400">
                      No education added yet.
                    </p>
                  )}
                </section>
              )}

              {/* Skills */}
              {isMe && (
                <section className="rounded-xl border border-slate-200 bg-white p-5">
                  <div className="mb-4 flex items-center gap-2">
                    <Code2 size={19} className="text-blue-600" />
                    <h2 className="font-bold">Skills</h2>
                  </div>

                  {loadingSkills ? (
                    <p className="text-sm text-slate-400">Loading skills...</p>
                  ) : skills.length > 0 ? (
                    <div className="flex flex-wrap gap-2">
                      {skills.map((skill) => (
                        <span
                          key={skill}
                          className="rounded-full bg-blue-50 px-3 py-1.5 text-xs font-medium text-blue-700"
                        >
                          {skill}
                        </span>
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-slate-400">
                      No skills added yet.
                    </p>
                  )}
                </section>
              )}

              {/* Languages */}
              {isMe && (
                <section className="rounded-xl border border-slate-200 bg-white p-5">
                  <div className="mb-4 flex items-center gap-2">
                    <Languages size={19} className="text-blue-600" />
                    <h2 className="font-bold">Languages</h2>
                  </div>

                  {loadingSkills ? (
                    <p className="text-sm text-slate-400">
                      Loading languages...
                    </p>
                  ) : languages.length > 0 ? (
                    <div className="flex flex-wrap gap-2">
                      {languages.map((language) => (
                        <span
                          key={language}
                          className="rounded-full bg-slate-100 px-3 py-1.5 text-xs font-medium text-slate-700"
                        >
                          {language}
                        </span>
                      ))}
                    </div>
                  ) : (
                    <p className="text-sm text-slate-400">
                      No languages added yet.
                    </p>
                  )}
                </section>
              )}

              {detailsError && (
                <p
                  role="alert"
                  className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600"
                >
                  {detailsError}
                </p>
              )}
            </aside>
          </div>
        )}
      </main>

      {isMe &&
        isEditOpen &&
        createPortal(
          <div
            className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/50 p-4"
            onMouseDown={(event) => {
              if (event.target === event.currentTarget) {
                setIsEditOpen(false);
              }
            }}
          >
            <div className="relative max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-xl bg-white">
              <button
                type="button"
                onClick={() => setIsEditOpen(false)}
                aria-label="Close edit profile"
                className="absolute right-4 top-4 z-10 flex h-8 w-8 items-center justify-center rounded-full bg-slate-100 text-xl text-slate-600 transition hover:bg-slate-200"
              >
                ×
              </button>

              <Edit />
            </div>
          </div>,
          document.body,
        )}
    </div>
  );
}
