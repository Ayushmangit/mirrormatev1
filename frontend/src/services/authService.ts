import type {
  DataEnvelope,
  LoginRequest,
  LoginResponse,
  MessageResponse,
  RegisterRequest,
} from "../types/api";
import { http } from "./http";

export const authService = {
  register: (body: RegisterRequest) =>
    http
      .post<DataEnvelope<MessageResponse>>("/users/", body)
      .then((r) => r.data.data),
  login: (body: LoginRequest) =>
    http
      .post<DataEnvelope<LoginResponse>>("/users/login", body)
      .then((r) => r.data.data),
};
