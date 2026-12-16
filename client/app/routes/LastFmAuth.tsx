import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { authorizeLfmToken } from "api/api";
import { CheckCircle2, Disc3, LogIn } from "lucide-react";
import { useAppContext } from "~/providers/AppProvider";
import { AsyncButton } from "~/components/AsyncButton";
import LoginForm from "~/components/modals/LoginForm";
import { Modal } from "~/components/modals/Modal";

export function meta() {
  return [{ title: "Authorize Last.fm Scrobbler - Koito" }];
}

function safeCallbackUrl(raw: string | null): string | null {
  if (!raw) return null;
  try {
    const parsed = new URL(raw);
    if (parsed.protocol === "http:" || parsed.protocol === "https:") {
      return parsed.toString();
    }
  } catch {
    return null;
  }
  return null;
}

export default function LastFmAuth() {
  const { user } = useAppContext();
  const [params] = useSearchParams();
  const token = params.get("token")?.trim() || "";
  const cbUrl = safeCallbackUrl(params.get("cb"));

  const [loginOpen, setLoginOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [authorized, setAuthorized] = useState(false);
  const [error, setError] = useState("");

  const handleAuthorize = async () => {
    if (!token) {
      setError("Missing authorization token in URL query.");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const r = await authorizeLfmToken(token);
      if (!r.ok) {
        const j = await r.json().catch(() => ({}));
        setError(j.error || "Failed to authorize token");
        return;
      }
      setAuthorized(true);
      if (cbUrl) {
        const sep = cbUrl.includes("?") ? "&" : "?";
        window.location.href = `${cbUrl}${sep}token=${encodeURIComponent(token)}`;
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to authorize token");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="flex flex-col grow items-center justify-center px-4 py-16">
      <div className="card max-w-md w-full p-6 flex flex-col gap-4 items-center text-center">
        <Disc3 size={36} className="text-(--color-primary)" />
        <h1 className="header-font text-2xl font-bold">
          Authorize Scrobbler
        </h1>
        {!token ? (
          <p className="text-sm text-(--color-error)">
            No Last.fm auth token was provided in this URL.
          </p>
        ) : authorized ? (
          <div className="flex flex-col items-center gap-2">
            <CheckCircle2 size={28} className="text-(--color-primary)" />
            <p className="text-sm">
              Authorized for <span className="font-semibold">@{user?.username}</span>.
              You may return to your scrobbler application.
            </p>
            <Link to="/" className="text-xs text-(--color-primary) hover:underline mt-2">
              Return Home
            </Link>
          </div>
        ) : !user ? (
          <div className="flex flex-col items-center gap-3">
            <p className="text-sm text-(--color-fg-secondary)">
              Sign in to Koito to authorize this scrobbler session.
            </p>
            <button
              type="button"
              onClick={() => setLoginOpen(true)}
              className="inline-flex items-center gap-2 px-4 py-2 text-sm rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) font-medium hover:cursor-pointer"
            >
              <LogIn size={16} />
              Sign In
            </button>
            <Modal isOpen={loginOpen} onClose={() => setLoginOpen(false)}>
              <LoginForm />
            </Modal>
          </div>
        ) : (
          <div className="flex flex-col items-center gap-3 w-full">
            <p className="text-sm text-(--color-fg-secondary)">
              Grant Last.fm 2.0 scrobbling access for{" "}
              <span className="font-semibold text-(--color-fg)">@{user.username}</span>?
            </p>
            {error && <p className="text-xs text-(--color-error)">{error}</p>}
            <AsyncButton loading={loading} onClick={handleAuthorize}>
              Authorize Application
            </AsyncButton>
          </div>
        )}
      </div>
    </main>
  );
}
