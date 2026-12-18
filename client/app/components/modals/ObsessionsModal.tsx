import { useEffect, useState } from "react";
import { Link } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  clearCurrentObsession,
  deleteObsession,
  getObsessions,
  search,
  setObsession,
  type Track,
} from "api/api";
import { Modal } from "./Modal";
import { AsyncButton } from "../AsyncButton";
import { useAppContext } from "~/providers/AppProvider";
import {
  Disc3,
  Flame,
  Search,
  Trash2,
  X,
} from "lucide-react";

interface Props {
  open: boolean;
  setOpen: (open: boolean) => void;
  preselectedTrack?: { id: number; title: string; artist?: string } | null;
  username?: string;
  readOnly?: boolean;
}

function daysRemaining(expiresAt: string): string {
  const ms = new Date(expiresAt).getTime() - Date.now();
  if (ms <= 0) return "Expired";
  const days = Math.ceil(ms / (1000 * 60 * 60 * 24));
  return days === 1 ? "1 day left" : `${days} days left`;
}

export default function ObsessionsModal({
  open,
  setOpen,
  preselectedTrack = null,
  username,
  readOnly = false,
}: Props) {
  const { user } = useAppContext();
  const queryClient = useQueryClient();
  const canEdit = Boolean(user) && !readOnly;

  const { data } = useQuery({
    queryKey: ["obsessions", username ?? "me"],
    queryFn: () => getObsessions(username),
    enabled: open,
  });

  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Track[]>([]);
  const [selectedTrack, setSelectedTrack] = useState<{
    id: number;
    title: string;
    artist?: string;
  } | null>(preselectedTrack);
  const [reason, setReason] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  useEffect(() => {
    if (open) {
      setSelectedTrack(preselectedTrack);
      setReason("");
      setQuery("");
      setResults([]);
      setError("");
      setSuccess("");
    }
  }, [open, preselectedTrack?.id]);

  useEffect(() => {
    if (!query.trim()) {
      setResults([]);
      return;
    }
    const timer = setTimeout(() => {
      search(query.trim())
        .then((res) => setResults((res.tracks || []).slice(0, 6)))
        .catch(() => setResults([]));
    }, 200);
    return () => clearTimeout(timer);
  }, [query]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["obsessions", username ?? "me"] });
  };

  const handleSetObsession = async () => {
    if (!selectedTrack) return;
    setSaving(true);
    setError("");
    setSuccess("");
    try {
      const r = await setObsession(selectedTrack.id, reason.trim());
      if (!r.ok) {
        const d = await r.json().catch(() => ({}));
        setError(d.error || "Failed to set obsession");
      } else {
        setSelectedTrack(null);
        setReason("");
        setQuery("");
        setResults([]);
        setSuccess("Obsession updated");
        refresh();
      }
    } catch (e: any) {
      setError(String(e));
    } finally {
      setSaving(false);
    }
  };

  const handleClear = async () => {
    setError("");
    const r = await clearCurrentObsession();
    if (r.ok) {
      refresh();
    }
  };

  const handleDelete = async (id: number) => {
    setError("");
    const r = await deleteObsession(id);
    if (r.ok) {
      refresh();
    }
  };

  const current = data?.current || null;
  const pastItems = (data?.items || []).filter(
    (item) => !current || item.id !== current.id,
  );

  return (
    <Modal isOpen={open} onClose={() => setOpen(false)} maxW={640}>
      <div className="flex flex-col gap-5 max-h-[82vh] overflow-y-auto pr-1">
        {/* Header */}
        <div className="flex items-center gap-2">
          <Flame size={20} className="text-(--color-primary)" />
          <h3 className="header-font text-lg font-semibold tracking-wide">
            Obsessions
          </h3>
        </div>

        {/* Current Obsession */}
        {current && (
          <div className="flex flex-col gap-2 p-3.5 rounded-(--border-radius) bg-(--color-bg) border border-(--color-primary)/40">
            <div className="flex items-center justify-between text-[11px] uppercase tracking-wider text-(--color-primary)">
              <span className="inline-flex items-center gap-1 font-semibold">
                <Flame size={12} />
                Current Obsession · {daysRemaining(current.expires_at)}
              </span>
              {canEdit && (
                <button
                  type="button"
                  onClick={handleClear}
                  className="text-(--color-fg-tertiary) hover:text-(--color-error) transition-colors hover:cursor-pointer normal-case"
                >
                  Clear
                </button>
              )}
            </div>
            <div className="flex items-center gap-3.5">
              {current.track.image?.small ? (
                <img
                  src={current.track.image.small}
                  alt={current.track.title}
                  className="w-14 h-14 rounded-(--border-radius) object-cover border border-(--color-bg-tertiary) shrink-0"
                />
              ) : (
                <div className="w-14 h-14 rounded-(--border-radius) bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                  <Disc3 size={22} className="text-(--color-fg-secondary)" />
                </div>
              )}
              <div className="flex flex-col min-w-0">
                <Link
                  to={`/track/${current.track.id}`}
                  onClick={() => setOpen(false)}
                  className="font-semibold text-base truncate text-(--color-fg) hover:text-(--color-primary) transition-colors"
                >
                  {current.track.title}
                </Link>
                <span className="text-xs text-(--color-fg-secondary) truncate">
                  {current.track.artists?.map((a) => a.name).join(", ")}
                </span>
                {current.reason && (
                  <p className="text-sm text-(--color-fg) mt-1.5 pl-2 border-l-2 border-(--color-primary)/70">
                    “{current.reason}”
                  </p>
                )}
              </div>
            </div>
          </div>
        )}

        {/* Set New Obsession (Logged-in users) */}
        {canEdit && (
          <div className="flex flex-col gap-3 p-3.5 rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary)">
            <span className="text-xs uppercase tracking-wider text-(--color-fg-secondary)">
              Set Current Obsession (7 days)
            </span>

            {selectedTrack ? (
              <div className="flex items-center justify-between gap-2 px-3 py-2 rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-primary)/50">
                <div className="flex flex-col min-w-0">
                  <span className="text-sm font-medium truncate text-(--color-fg)">
                    {selectedTrack.title}
                  </span>
                  {selectedTrack.artist && (
                    <span className="text-xs text-(--color-fg-secondary) truncate">
                      {selectedTrack.artist}
                    </span>
                  )}
                </div>
                <button
                  type="button"
                  onClick={() => setSelectedTrack(null)}
                  className="text-(--color-fg-secondary) hover:text-(--color-fg) hover:cursor-pointer"
                >
                  <X size={15} />
                </button>
              </div>
            ) : (
              <div className="relative">
                <div className="flex items-center gap-2 px-3 py-2 rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) focus-within:border-(--color-primary)">
                  <Search size={14} className="text-(--color-fg-tertiary)" />
                  <input
                    type="text"
                    placeholder="Search a track from your library..."
                    className="w-full bg-transparent border-0 text-sm text-(--color-fg) outline-none focus:outline-none focus-visible:outline-none"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                  />
                </div>
                {results.length > 0 && (
                  <div className="mt-1.5 rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) divide-y divide-(--color-bg-tertiary) max-h-48 overflow-y-auto">
                    {results.map((t) => (
                      <button
                        key={t.id}
                        type="button"
                        onClick={() => {
                          setSelectedTrack({
                            id: t.id,
                            title: t.title,
                            artist: t.artists?.map((a) => a.name).join(", "),
                          });
                          setQuery("");
                          setResults([]);
                        }}
                        className="w-full flex items-center gap-2.5 px-3 py-2 text-left hover:bg-(--color-bg-tertiary) transition-colors hover:cursor-pointer"
                      >
                        {t.image?.xs ? (
                          <img
                            src={t.image.xs}
                            alt=""
                            className="w-7 h-7 rounded object-cover shrink-0"
                          />
                        ) : (
                          <Disc3
                            size={16}
                            className="text-(--color-fg-tertiary) shrink-0"
                          />
                        )}
                        <div className="flex flex-col min-w-0">
                          <span className="text-sm truncate text-(--color-fg)">
                            {t.title}
                          </span>
                          <span className="text-xs truncate text-(--color-fg-secondary)">
                            {t.artists?.map((a) => a.name).join(", ")}
                          </span>
                        </div>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            )}

            <input
              type="text"
              maxLength={200}
              placeholder="Why are you obsessed with this track? (optional)"
              className="w-full fg bg-(--color-bg-secondary) rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none"
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />

            <div className="flex items-center justify-between">
              <div className="text-xs">
                {success && <span className="success">{success}</span>}
                {error && <span className="error">{error}</span>}
              </div>
              <AsyncButton
                loading={saving}
                disabled={!selectedTrack}
                onClick={handleSetObsession}
              >
                Set Obsession
              </AsyncButton>
            </div>
          </div>
        )}

        {/* Past Obsessions History */}
        <div className="flex flex-col gap-2">
          <span className="text-xs uppercase tracking-wider text-(--color-fg-secondary)">
            Past Obsessions ({pastItems.length})
          </span>
          {pastItems.length === 0 ? (
            <p className="text-xs text-(--color-fg-tertiary) py-2">
              No past obsessions yet.
            </p>
          ) : (
            <div className="flex flex-col divide-y divide-(--color-bg-tertiary) rounded-(--border-radius) border border-(--color-bg-tertiary) overflow-hidden">
              {pastItems.map((obs) => (
                <div
                  key={obs.id}
                  className="flex items-center justify-between gap-3 px-3 py-2.5 bg-(--color-bg)"
                >
                  <div className="flex items-center gap-3 min-w-0">
                    {obs.track.image?.xs ? (
                      <img
                        src={obs.track.image.xs}
                        alt={obs.track.title}
                        className="w-9 h-9 rounded object-cover shrink-0 border border-(--color-bg-tertiary)"
                      />
                    ) : (
                      <div className="w-9 h-9 rounded bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                        <Disc3
                          size={15}
                          className="text-(--color-fg-secondary)"
                        />
                      </div>
                    )}
                    <div className="flex flex-col min-w-0">
                      <Link
                        to={`/track/${obs.track.id}`}
                        onClick={() => setOpen(false)}
                        className="text-sm font-medium truncate text-(--color-fg) hover:text-(--color-primary)"
                      >
                        {obs.track.title}
                      </Link>
                      <span className="text-xs text-(--color-fg-secondary) truncate">
                        {obs.track.artists?.map((a) => a.name).join(", ")} ·{" "}
                        {new Date(obs.created_at).toLocaleDateString()}
                      </span>
                      {obs.reason && (
                        <span className="text-xs text-(--color-fg-tertiary) italic truncate">
                          “{obs.reason}”
                        </span>
                      )}
                    </div>
                  </div>
                  {canEdit && (
                    <button
                      type="button"
                      title="Delete obsession"
                      onClick={() => handleDelete(obs.id)}
                      className="p-1.5 text-(--color-fg-tertiary) hover:text-(--color-error) transition-colors shrink-0 hover:cursor-pointer"
                    >
                      <Trash2 size={14} />
                    </button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </Modal>
  );
}
