const safe = <T>(fn: () => T, fallback: T): T => {
  try {
    return fn();
  } catch {
    return fallback;
  }
};

export const storage = {
  get: (k: string): string | null => safe(() => localStorage.getItem(k), null),
  set: (k: string, v: string) =>
    safe(() => localStorage.setItem(k, v), undefined),
  remove: (k: string) => safe(() => localStorage.removeItem(k), undefined),
};

const TOKEN = "mm_token";
const HANDLE = "mm_handle";
const EMAIL = "mm_email";
const HANDLES = "mm_handles"; // email -> handle, filled at registration on this device

export const tokenStore = {
  get: () => storage.get(TOKEN),
  set: (t: string) => storage.set(TOKEN, t),
  clear: () => storage.remove(TOKEN),
};
export const emailStore = {
  get: () => storage.get(EMAIL),
  set: (e: string) => storage.set(EMAIL, e),
  clear: () => storage.remove(EMAIL),
};
export const handleStore = {
  get: () => storage.get(HANDLE),
  set: (h: string) => storage.set(HANDLE, h),
  clear: () => storage.remove(HANDLE),
};
export const handleDirectory = {
  remember(email: string, handle: string) {
    const map = this.all();
    map[email.toLowerCase()] = handle;
    storage.set(HANDLES, JSON.stringify(map));
  },
  lookup(email: string): string | null {
    return this.all()[email.toLowerCase()] ?? null;
  },
  all(): Record<string, string> {
    return safe(
      () => JSON.parse(storage.get(HANDLES) ?? "{}") as Record<string, string>,
      {},
    );
  },
};

// The backend has no "am I following X" endpoint, so we remember it per user on this device.
export const followMemory = {
  key: (uid: number) => `mm_following_${uid}`,
  list(uid: number): string[] {
    return safe(
      () => JSON.parse(storage.get(this.key(uid)) ?? "[]") as string[],
      [],
    );
  },
  has(uid: number, handle: string) {
    return this.list(uid).includes(handle);
  },
  set(uid: number, handle: string, following: boolean) {
    const rest = this.list(uid).filter((h) => h !== handle);
    storage.set(
      this.key(uid),
      JSON.stringify(following ? [...rest, handle] : rest),
    );
  },
};
