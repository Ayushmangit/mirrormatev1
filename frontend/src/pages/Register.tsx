import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router-dom";
import { authService } from "../services/authService";
import { toApiError } from "../services/http";
import { login } from "../store/authSlice";
import { useAppDispatch } from "../store/hooks";
import type { RegisterRequest } from "../types/api";
import { normalizeHandle } from "../utils/format";
import { handleDirectory } from "../utils/storage";
import { ArrowRight } from "lucide-react";

type RegistrationForm = RegisterRequest & { confirmPassword: string };

export default function Register() {
  const dispatch = useAppDispatch();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegistrationForm>();

  const submit = handleSubmit(async (v) => {
    setLoading(true);
    setError(null);
    const handle = normalizeHandle(v.handle);
    const email = v.email.trim();
    try {
      await authService.register({ handle, email, password: v.password });
    } catch (e) {
      setError(toApiError(e).message);
      setLoading(false);
      return;
    }
    handleDirectory.remember(email, handle);
    const res = await dispatch(login({ email, password: v.password }));
    setLoading(false);
    navigate(login.fulfilled.match(res) ? "/home" : "/login", {
      replace: true,
    });
  });

  return (
    <main className="auth-page">
      <Link to="/" className="brand auth-brand">
        <span className="brand-mark">M</span>
        <span>Mirrormate</span>
      </Link>
      <div className="auth-layout">
        <section className="auth-story">
          <span className="eyebrow">START WITH A HELLO</span>
          <h1>Make space for a better conversation.</h1>
          <p>
            Build your corner of a community that values curiosity, craft, and
            the people behind the work.
          </p>
        </section>
        <section className="surface auth-card register-card">
          <span className="eyebrow">JOIN THE COMMUNITY</span>
          <h2>Create your account</h2>
          <p className="auth-subtitle">A few details, then you're in.</p>
          <form onSubmit={submit} noValidate>
            <label className="field" htmlFor="register-handle">
              <span className="field-label">Username</span>
              <input
                id="register-handle"
                className={`text-input${errors.handle ? " input-error" : ""}`}
                autoComplete="username"
                placeholder="Choose a handle"
                aria-invalid={Boolean(errors.handle)}
                {...register("handle", {
                  required: "Username is required",
                  maxLength: { value: 100, message: "At most 100 characters" },
                  validate: (value) =>
                    !/\s/.test(value.trim()) || "No spaces allowed",
                })}
              />
              {errors.handle && (
                <span className="field-error" role="alert">
                  {errors.handle.message}
                </span>
              )}
            </label>

            <label className="field" htmlFor="register-email">
              <span className="field-label">Email address</span>
              <input
                id="register-email"
                className={`text-input${errors.email ? " input-error" : ""}`}
                type="email"
                autoComplete="email"
                placeholder="you@example.com"
                aria-invalid={Boolean(errors.email)}
                {...register("email", {
                  required: "Email is required",
                  maxLength: { value: 255, message: "Email is too long" },
                  pattern: {
                    value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
                    message: "Enter a valid email",
                  },
                })}
              />
              {errors.email && (
                <span className="field-error" role="alert">
                  {errors.email.message}
                </span>
              )}
            </label>

            <label className="field" htmlFor="register-password">
              <span className="field-label">Password</span>
              <input
                id="register-password"
                className={`text-input${errors.password ? " input-error" : ""}`}
                type="password"
                autoComplete="new-password"
                placeholder="Create a password"
                aria-invalid={Boolean(errors.password)}
                {...register("password", {
                  required: "Password is required",
                  minLength: { value: 3, message: "At least 3 characters" },
                  maxLength: { value: 72, message: "At most 72 characters" },
                })}
              />
              {errors.password && (
                <span className="field-error" role="alert">
                  {errors.password.message}
                </span>
              )}
            </label>

            <label className="field" htmlFor="register-confirm-password">
              <span className="field-label">Confirm password</span>
              <input
                id="register-confirm-password"
                className={`text-input${errors.confirmPassword ? " input-error" : ""}`}
                type="password"
                autoComplete="new-password"
                placeholder="Enter it once more"
                aria-invalid={Boolean(errors.confirmPassword)}
                {...register("confirmPassword", {
                  required: "Please confirm your password",
                  validate: (value, values) =>
                    value === values.password || "Passwords do not match",
                })}
              />
              {errors.confirmPassword && (
                <span className="field-error" role="alert">
                  {errors.confirmPassword.message}
                </span>
              )}
            </label>

            {error && (
              <p className="form-error" role="alert">
                {error}
              </p>
            )}

            <button
              className="button button-primary auth-submit"
              type="submit"
              disabled={loading}
            >
              {loading ? (
                "Creating account..."
              ) : (
                <>
                  Create account <ArrowRight size={16} />
                </>
              )}
            </button>
          </form>

          <p className="auth-switch">
            Already part of Mirrormate? <Link to="/login">Sign in</Link>
          </p>
        </section>
        z
      </div>

      <footer className="auth-footer">
        A more considered kind of connection. <span> Mirrormate</span>
      </footer>
    </main>
  );
}
