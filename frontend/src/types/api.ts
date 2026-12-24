// Shapes taken from the Go backend (internal/Domain + cmd/api handlers).

export interface DataEnvelope<T> {
  data: T;
}
export interface ErrorEnvelope {
  error: string;
}

export interface RegisterRequest {
  handle: string; // required, max 100 (server lowercases)
  email: string; // required, valid email, max 255
  password: string; // required, 3..72
}
export interface LoginRequest {
  email: string;
  password: string;
}
export interface LoginResponse {
  token: string;
}
export interface User {
  id: number;
  handle: string;
  email: string;
  followers_count: number;
  created_at: string;
}
export interface CurrentUserResponse {
  user: User;
}
export interface MessageResponse {
  msg: string;
}

export interface CreatePostRequest {
  body: string; // required, max 255 (validator)
}
export interface Post {
  id: number;
  user_id: number;
  body: string;
  created_at: string; // RFC3339
}
export interface ListPostsResponse {
  posts: Post[];
}

export interface FeedPost {
  id: number;
  handle: string;
  body: string;
  created_at: string;
}

export interface FeedPage {
  posts: FeedPost[];
  next_cursor: number | null;
}

export interface ProfilePostPage {
  posts: Post[];
  next_cursor: number | null;
}

export interface PostPage {
  posts: Post[];
  next_cursor: number | null;
}
