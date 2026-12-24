const TOKEN = "mm_token";
const MIRRORMATE_PREFIX = "mm_";

const safe = <T>(fn: () => T, fallback: T): T => {
  try {
    return fn();
  } catch {
    return fallback;
  }
};

export function clearLegacyMirrormateStorage() {
  safe(() => {
    const legacyKeys: string[] = [];
    for (let index = 0; index < localStorage.length; index += 1) {
      const key = localStorage.key(index);
      if (key?.startsWith(MIRRORMATE_PREFIX) && key !== TOKEN) {
        legacyKeys.push(key);
      }
    }
    legacyKeys.forEach((key) => localStorage.removeItem(key));
  }, undefined);
}

clearLegacyMirrormateStorage();

export const tokenStore = {
  get: () => safe(() => localStorage.getItem(TOKEN), null),
  set: (token: string) => safe(() => localStorage.setItem(TOKEN, token), undefined),
  clear: () => safe(() => localStorage.removeItem(TOKEN), undefined),
};
