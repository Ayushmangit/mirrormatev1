import axios, { AxiosError } from "axios";
import type { ErrorEnvelope } from "../types/api";
import { tokenStore } from "../utils/storage";

export const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/v1",
  headers: { "Content-Type": "application/json" },
  timeout: 15000,
});

let onUnauthorized: (() => void) | null = null;
export const setUnauthorizedHandler = (fn: () => void) => {
  onUnauthorized = fn;
};

http.interceptors.request.use((config) => {
  const token = tokenStore.get();
  if (token && !config.headers.Authorization)
    config.headers.Authorization = `Bearer ${token}`;
  return config;
});

http.interceptors.response.use(
  (r) => r,
  (error: AxiosError) => {
    const requestAuthorization =
      error.config?.headers?.get("Authorization") ?? null;
    const currentToken = tokenStore.get();
    if (
      error.response?.status === 401 &&
      !error.config?.url?.endsWith("/login") &&
      currentToken &&
      requestAuthorization === `Bearer ${currentToken}`
    )
      onUnauthorized?.();
    return Promise.reject(error);
  },
);

export class ApiError extends Error {
  status?: number;
  constructor(message: string, status?: number) {
    super(message);
    this.status = status;
  }
}

/** Turns anything thrown by Axios into a readable message. The backend sends {"error": "..."} or plain text. */
export function toApiError(err: unknown): ApiError {
  if (axios.isAxiosError(err)) {
    if (!err.response) {
      return new ApiError(
        err.code === "ECONNABORTED"
          ? "The server took too long to respond."
          : "Can't reach the server. Is the backend running?",
      );
    }
    const { status, data } = err.response;
    const msg =
      typeof data === "object" && data && "error" in data
        ? (data as ErrorEnvelope).error
        : null;
    if (status >= 500)
      return new ApiError(
        "The server ran into a problem. Please try again.",
        status,
      );
    if (status === 404)
      return new ApiError(
        msg && msg !== "not found" ? msg : "Not found.",
        status,
      );
    return new ApiError(msg ?? `Request failed (${status}).`, status);
  }
  return new ApiError(
    err instanceof Error ? err.message : "Something went wrong.",
  );
}
