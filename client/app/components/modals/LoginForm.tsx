import { login, register } from "api/api";
import { useEffect, useState } from "react";
import { AsyncButton } from "../AsyncButton";
import SubHeader from "../primitives/SubHeader";
import { useAppContext } from "~/providers/AppProvider";

interface Props {
  initialMode?: "login" | "register";
}

export default function LoginForm({ initialMode = "login" }: Props) {
  const { oidcEnabled, oidcProviderName } = useAppContext();
  const [mode, setMode] = useState<"login" | "register">(initialMode);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (typeof window === "undefined") return;
    const params = new URLSearchParams(window.location.search);
    const oidcErr = params.get("oidc_error");
    if (oidcErr) {
      setError(oidcErr);
    }
  }, []);
  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPw, setConfirmPw] = useState("");
  const [remember, setRemember] = useState(false);

  const switchMode = (next: "login" | "register") => {
    setMode(next);
    setError("");
  };

  const handleSubmit = async () => {
    setError("");
    if (!username.trim() || !password) {
      setError("username and password are required");
      return;
    }

    if (mode === "register") {
      if (password.length < 8) {
        setError("password must be at least 8 characters");
        return;
      }
      if (password !== confirmPw) {
        setError("passwords do not match");
        return;
      }
    }

    setLoading(true);
    try {
      const r =
        mode === "login"
          ? await login(username.trim(), password, remember)
          : await register(username.trim(), password, displayName.trim(), remember);

      if (r.status >= 200 && r.status < 300) {
        window.location.reload();
      } else {
        const data = await r.json().catch(() => ({}));
        setError(data.error || "authentication failed");
      }
    } catch (err: any) {
      setError(String(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex flex-col items-center gap-5 w-full">
      {/* Mode Switcher */}
      <div className="inline-flex rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary) p-1">
        <button
          type="button"
          onClick={() => switchMode("login")}
          className={`px-4 py-1.5 text-sm font-medium rounded-(--border-radius) transition-colors hover:cursor-pointer ${
            mode === "login"
              ? "bg-(--color-bg-secondary) text-(--color-fg) border border-(--color-bg-tertiary)"
              : "text-(--color-fg-secondary) hover:text-(--color-fg)"
          }`}
        >
          Log In
        </button>
        <button
          type="button"
          onClick={() => switchMode("register")}
          className={`px-4 py-1.5 text-sm font-medium rounded-(--border-radius) transition-colors hover:cursor-pointer ${
            mode === "register"
              ? "bg-(--color-bg-secondary) text-(--color-fg) border border-(--color-bg-tertiary)"
              : "text-(--color-fg-secondary) hover:text-(--color-fg)"
          }`}
        >
          Create Account
        </button>
      </div>

      <SubHeader>{mode === "login" ? "Log In" : "Create Account"}</SubHeader>

      <p className="text-sm text-(--color-fg-secondary) text-center max-w-md">
        {mode === "login"
          ? "Log in to customize your account banner, manage API keys, and access editing tools."
          : "Create a new Koito account with its own profile, banner, avatar, and API keys."}
      </p>

      <form
        action="#"
        className="flex flex-col items-center gap-3.5 w-full max-w-sm"
        onSubmit={(e) => {
          e.preventDefault();
          handleSubmit();
        }}
      >
        <input
          name="koito-username"
          type="text"
          placeholder="Username (letters, numbers, _ . -)"
          className="w-full fg bg rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
        {mode === "register" && (
          <input
            name="koito-display-name"
            type="text"
            placeholder="Display name (optional)"
            maxLength={64}
            className="w-full fg bg rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none"
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
        )}
        <input
          name="koito-password"
          type="password"
          placeholder={
            mode === "register" ? "Password (min 8 characters)" : "Password"
          }
          className="w-full fg bg rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        {mode === "register" && (
          <input
            name="koito-confirm-password"
            type="password"
            placeholder="Confirm password"
            className="w-full fg bg rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none"
            value={confirmPw}
            onChange={(e) => setConfirmPw(e.target.value)}
          />
        )}
        <div className="flex gap-2 items-center self-start">
          <input
            type="checkbox"
            name="koito-remember"
            id="koito-remember"
            checked={remember}
            onChange={(e) => setRemember(e.target.checked)}
          />
          <label htmlFor="koito-remember" className="text-sm">
            Remember me
          </label>
        </div>
        <AsyncButton loading={loading} onClick={handleSubmit}>
          {mode === "login" ? "Log In" : "Create Account"}
        </AsyncButton>
      </form>
      {oidcEnabled && mode === "login" && (
        <div className="w-full max-w-sm flex flex-col items-center gap-2 pt-2 border-t border-(--color-bg-tertiary)">
          <a
            href="/apis/web/v1/auth/oidc/login"
            className="w-full text-center px-4 py-2 text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) hover:border-(--color-primary) transition-colors"
          >
            Sign in with {oidcProviderName}
          </a>
        </div>
      )}
      {error && <p className="error text-sm">{error}</p>}
    </div>
  );
}
