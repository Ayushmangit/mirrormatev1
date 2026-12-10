import {
  createAsyncThunk,
  createSlice,
  type PayloadAction,
} from "@reduxjs/toolkit";
import { authService } from "../services/authService";
import { toApiError } from "../services/http";
import type { LoginRequest } from "../types/api";
import { decodeToken, isExpired } from "../utils/jwt";
import {
  emailStore,
  handleDirectory,
  handleStore,
  tokenStore,
} from "../utils/storage";

interface AuthState {
  token: string | null;
  userId: number | null;
  handle: string | null;
  email: string | null;
  status: "idle" | "loading";
  error: string | null;
}

function restore(): Pick<AuthState, "token" | "userId" | "handle" | "email"> {
  const token = tokenStore.get();
  const info = token ? decodeToken(token) : null;
  if (!token || !info || isExpired(info)) {
    tokenStore.clear();
    emailStore.clear();
    handleStore.clear();
    return { token: null, userId: null, handle: null, email: null };
  }
  return {
    token,
    userId: info.userId,
    handle: handleStore.get(),
    email: emailStore.get(),
  };
}

const initialState: AuthState = { ...restore(), status: "idle", error: null };

export const login = createAsyncThunk<
  { token: string; email: string },
  LoginRequest,
  { rejectValue: string }
>("auth/login", async (creds, { rejectWithValue }) => {
  try {
    const { token } = await authService.login(creds);
    return { token, email: creds.email };
  } catch (e) {
    const err = toApiError(e);
    // Backend answers 401 for unknown email, but a wrong password currently surfaces as a 500.
    if (err.status === 401 || err.status === 500)
      return rejectWithValue("Incorrect email or password.");
    return rejectWithValue(err.message);
  }
});

const slice = createSlice({
  name: "auth",
  initialState,
  reducers: {
    logout(state) {
      tokenStore.clear();
      handleStore.clear();
      emailStore.clear();
      Object.assign(state, {
        token: null,
        userId: null,
        handle: null,
        email: null,
        error: null,
      });
    },
    setHandle(state, a: PayloadAction<string>) {
      state.handle = a.payload;
      handleStore.set(a.payload);
    },
  },
  extraReducers: (b) => {
    b.addCase(login.pending, (s) => {
      s.status = "loading";
      s.error = null;
    });
    b.addCase(login.fulfilled, (s, { payload }) => {
      const info = decodeToken(payload.token);
      s.status = "idle";
      if (!info) {
        s.error = "The server returned an unreadable token.";
        return;
      }
      tokenStore.set(payload.token);
      s.token = payload.token;
      s.userId = info.userId;
      s.email = payload.email;
      emailStore.set(payload.email);
      s.handle = handleDirectory.lookup(payload.email);
      if (s.handle) handleStore.set(s.handle);
      else handleStore.clear();
    });
    b.addCase(login.rejected, (s, a) => {
      s.status = "idle";
      s.error = a.payload ?? "Login failed.";
    });
  },
});

export const { logout, setHandle } = slice.actions;
export default slice.reducer;
