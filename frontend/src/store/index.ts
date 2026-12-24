import { configureStore } from "@reduxjs/toolkit";
import auth, { logout } from "./authSlice";
import profile from "./profileSlice";
import { setUnauthorizedHandler } from "../services/http";

export const store = configureStore({
  reducer: {
    auth,
    profile,
  },
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;

setUnauthorizedHandler(() => store.dispatch(logout()));
