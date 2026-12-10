import type {
  CreatePostRequest,
  DataEnvelope,
  ListPostsResponse,
  MessageResponse,
  ProfilePostPage,
} from "../types/api";
import { http } from "./http";

export const postService = {
  create: (body: CreatePostRequest) =>
    http
      .post<DataEnvelope<MessageResponse>>("/posts/", body)
      .then((r) => r.data.data),
  listByHandle: (handle: string) =>
    http
      .get<DataEnvelope<ListPostsResponse>>(
        `/users/${encodeURIComponent(handle)}/posts`,
      )
      .then((r) => r.data.data.posts),

  listPage: (handle: string, limit = 20, cursor?: number) =>
    http
      .get<DataEnvelope<{ page: ProfilePostPage }>>(
        `/users/${encodeURIComponent(handle)}/posts`,
        {
          params: {
            limit,
            ...(cursor !== undefined ? { cursor } : {}),
          },
        },
      )
      .then((r) => r.data.data.page),

  listDiscover: async (limit = 20, cursor?: number | null) => {
    const params = new URLSearchParams({
      limit: String(limit),
    });

    if (cursor !== null && cursor !== undefined) {
      params.set("cursor", String(cursor));
    }

    return http.get(`/posts?${params.toString()}`);
  },
};
