import { http } from "./http";

export const followService = {
  follow: (handle: string) =>
    http
      .put(`/users/${encodeURIComponent(handle)}/follow`)
      .then(() => undefined),
  unfollow: (handle: string) =>
    http
      .delete(`/users/${encodeURIComponent(handle)}/follow`)
      .then(() => undefined),
};
