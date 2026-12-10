import type {
  CreatePostRequest,
  DataEnvelope,
  ListPostsResponse,
  MessageResponse,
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
};
