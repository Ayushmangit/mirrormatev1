import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import {
  loginUserRequest,
  registerUserRequest,
  restoreSession,
} from "./authThunks";
import type { User } from "../types/api";
import { tokenStore } from "../utils/storage";

interface AuthState {
  token: string | null;
  user: User | null;
  status: "idle" | "loading" | "succeeded" | "failed";
  error: string | null;
  registrationStatus: "idle" | "loading" | "succeeded" | "failed";
  registrationError: string | null;
  registrationMessage: string | null;
  activeRequestId: string | null;
}

const initialState: AuthState = {
  token: tokenStore.get(),
  user: null,
  status: "idle",
  error: null,
  registrationStatus: "idle",
  registrationError: null,
  registrationMessage: null,
  activeRequestId: null,
};

const slice = createSlice({
  name: "auth",
  initialState,
  reducers: {
    logout(state) {
      tokenStore.clear();
      Object.assign(state, {
        token: null,
        user: null,
        status: "idle",
        error: null,
        registrationStatus: "idle",
        registrationError: null,
        registrationMessage: null,
        activeRequestId: null,
      });
    },
    setHandle(state, action: PayloadAction<string>) {
      if (state.user) state.user.handle = action.payload;
    },
    resetRegistration(state) {
      state.registrationStatus = "idle";
      state.registrationError = null;
      state.registrationMessage = null;
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase(loginUserRequest.pending, (state, action) => {
        state.status = "loading";
        state.error = null;
        state.token = null;
        state.user = null;
        state.activeRequestId = action.meta.requestId;
        tokenStore.clear();
      })
      .addCase(loginUserRequest.fulfilled, (state, action) => {
        if (state.activeRequestId !== action.meta.requestId) return;
        state.status = "succeeded";
        state.token = action.payload.token;
        state.user = action.payload.user;
        state.activeRequestId = null;
        tokenStore.set(action.payload.token);
      })
      .addCase(loginUserRequest.rejected, (state, action) => {
        if (state.activeRequestId !== action.meta.requestId) return;
        state.status = "failed";
        state.error = action.payload ?? "Login failed. Please try again.";
        state.activeRequestId = null;
      })
      .addCase(restoreSession.pending, (state, action) => {
        state.status = "loading";
        state.error = null;
        state.activeRequestId = action.meta.requestId;
      })
      .addCase(restoreSession.fulfilled, (state, action) => {
        if (state.activeRequestId !== action.meta.requestId) return;
        state.status = "succeeded";
        state.token = action.payload.token;
        state.user = action.payload.user;
        state.activeRequestId = null;
      })
      .addCase(restoreSession.rejected, (state, action) => {
        if (state.activeRequestId !== action.meta.requestId) return;
        state.status = "failed";
        state.error = action.payload ?? "Unable to verify your session.";
        state.activeRequestId = null;
        if (!tokenStore.get()) {
          state.token = null;
          state.user = null;
        }
      })
      .addCase(registerUserRequest.pending, (state) => {
        state.registrationStatus = "loading";
        state.registrationError = null;
        state.registrationMessage = null;
      })
      .addCase(registerUserRequest.fulfilled, (state, action) => {
        state.registrationStatus = "succeeded";
        state.registrationMessage = action.payload.msg;
      })
      .addCase(registerUserRequest.rejected, (state, action) => {
        state.registrationStatus = "failed";
        state.registrationError = action.payload ?? "Registration failed.";
      });
  },
});

export const { logout, resetRegistration, setHandle } = slice.actions;
export default slice.reducer;
