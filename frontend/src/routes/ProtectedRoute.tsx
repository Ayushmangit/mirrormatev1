import { Navigate, Outlet } from "react-router-dom";
import { restoreSession } from "../store/authThunks";
import { useAppDispatch, useAppSelector } from "../store/hooks";

export function ProtectedRoute() {
  const dispatch = useAppDispatch();
  const { token, user, status, error } = useAppSelector((state) => state.auth);

  if (!token) return <Navigate to="/login" replace />;
  if (status === "succeeded" && user) return <Outlet />;
  if (status === "failed") {
    return (
      <main className="auth-page">
        <p className="form-error" role="alert">
          {error ?? "Unable to verify your session."}
        </p>
        <button
          className="button button-primary"
          type="button"
          onClick={() => void dispatch(restoreSession())}
        >
          Retry session verification
        </button>
      </main>
    );
  }

  return <div role="status">Restoring your session...</div>;
}

export function PublicOnlyRoute() {
  const { token, user, status } = useAppSelector((state) => state.auth);
  return token && user && status === "succeeded" ? (
    <Navigate to="/home" replace />
  ) : (
    <Outlet />
  );
}
