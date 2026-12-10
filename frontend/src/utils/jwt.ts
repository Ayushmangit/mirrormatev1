export interface TokenInfo {
  userId: number;
  exp: number;
}

/** Reads (does not verify) the JWT payload. The server issues `sub` = numeric user id. */
export function decodeToken(token: string): TokenInfo | null {
  try {
    const part = token.split(".")[1];
    const json = atob(part.replace(/-/g, "+").replace(/_/g, "/"));
    const p = JSON.parse(json) as { sub?: number | string; exp?: number };
    const userId = Number(p.sub);
    if (!Number.isFinite(userId) || !p.exp) return null;
    return { userId, exp: p.exp };
  } catch {
    return null;
  }
}

export const isExpired = (info: TokenInfo) => info.exp * 1000 <= Date.now();
