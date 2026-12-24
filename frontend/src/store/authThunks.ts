import { createAsyncThunk } from "@reduxjs/toolkit";
import { authService } from "../services/authService";
import { toApiError } from "../services/http";
import type {
  LoginRequest,
  MessageResponse,
  RegisterRequest,
  User,
} from "../types/api";
import { tokenStore } from "../utils/storage";
import type { AppDispatch, RootState } from "./index";

let requestSequence = 0;
const nextRequestKey = () => `${Date.now()}-${++requestSequence}`;
const loginCredentials = new Map<string, LoginRequest>();
const registrationCredentials = new Map<string, RegisterRequest>();

export interface AuthenticatedUser {
  token: string;
  user: User;
}

export const loginUserRequest = createAsyncThunk<
  AuthenticatedUser,
  string,
  { rejectValue: string; state: RootState }
>(
  "auth/loginUser",
  async (requestKey, { rejectWithValue }) => {
    const credentials = loginCredentials.get(requestKey);
    if (!credentials) return rejectWithValue("Login request is no longer available.");

    let token: string;
    try {
      ({ token } = await authService.login(credentials));
    } catch (error) {
      const apiError = toApiError(error);
      if (apiError.status === 401 || apiError.status === 500) {
        return rejectWithValue("Incorrect email or password.");
      }
      return rejectWithValue(apiError.message);
    }

    try {
      const user = await authService.currentUser(token);
      return { token, user };
    } catch (error) {
      return rejectWithValue(toApiError(error).message);
    }
  },
  {
    condition: (_, { getState }) => getState().auth.status !== "loading",
  },
);

export const loginUser =
  (credentials: LoginRequest) =>
  (dispatch: AppDispatch) => {
    const requestKey = nextRequestKey();
    loginCredentials.set(requestKey, credentials);
    return dispatch(loginUserRequest(requestKey)).finally(() => {
      loginCredentials.delete(requestKey);
    });
  };

export const restoreSession = createAsyncThunk<
  AuthenticatedUser,
  void,
  { rejectValue: string; state: RootState }
>(
  "auth/restoreSession",
  async (_, { rejectWithValue }) => {
    const token = tokenStore.get();
    if (!token) return rejectWithValue("No saved session was found.");

    try {
      const user = await authService.currentUser(token);
      return { token, user };
    } catch (error) {
      const apiError = toApiError(error);
      return rejectWithValue(apiError.message);
    }
  },
  {
    condition: (_, { getState }) => {
      const { status, token } = getState().auth;
      return Boolean(token && status !== "loading" && status !== "succeeded");
    },
  },
);

export const registerUserRequest = createAsyncThunk<
  MessageResponse,
  string,
  { rejectValue: string }
>("auth/register", async (requestKey, { rejectWithValue }) => {
  const credentials = registrationCredentials.get(requestKey);
  if (!credentials)
    return rejectWithValue("Registration request is no longer available.");
  try {
    return await authService.register(credentials);
  } catch (error) {
    return rejectWithValue(toApiError(error).message);
  }
});

export const registerUser =
  (credentials: RegisterRequest) =>
  (dispatch: AppDispatch) => {
    const requestKey = nextRequestKey();
    registrationCredentials.set(requestKey, credentials);
    return dispatch(registerUserRequest(requestKey)).finally(() => {
      registrationCredentials.delete(requestKey);
    });
  };
