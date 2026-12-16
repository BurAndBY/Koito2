import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { createPlaylist, getPlaylists, type Playlist } from "api/api";
import { Globe, ListMusic, Lock, Plus } from "lucide-react";
import { useAppContext } from "~/providers/AppProvider";
import { Modal } from "~/components/modals/Modal";
import { AsyncButton } from "~/components/AsyncButton";
import { timeListenedString } from "~/utils/utils";

export function meta() {
  return [
    { title: "Playlists - Koito" },
    { name: "description", content: "User playlists in Koito" },
  ];
}

export default function Playlists() {
  const { user } = useAppContext();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [isPublic, setIsPublic] = useState(true);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState("");

  const { data: playlists = [], isPending } = useQuery<Playlist[]>({
    queryKey: ["playlists", user ? "me" : "public"],
    queryFn: () => getPlaylists(),
  });

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = title.trim();
    if (!trimmed) {
      setError("Title is required");
      return;
    }
    setCreating(true);
    setError("");
    try {
      const created = await createPlaylist({
        title: trimmed,
        description: description.trim(),
        is_public: isPublic,
      });
      queryClient.invalidateQueries({ queryKey: ["playlists"] });
      setCreateOpen(false);
      setTitle("");
      setDescription("");
      setIsPublic(true);
      navigate(`/playlist/${created.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create playlist");
    } finally {
      setCreating(false);
    }
  };

  return (
    <main className="flex flex-col grow w-full max-w-6xl mx-auto px-4 sm:px-10 py-8 sm:py-12 gap-8">
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-(--color-bg-tertiary) pb-4">
        <div>
          <h1 className="header-font text-3xl font-bold flex items-center gap-2.5">
            <ListMusic size={28} className="text-(--color-primary)" />
            Playlists
          </h1>
          <p className="text-sm text-(--color-fg-secondary) mt-1">
            {user
              ? `Your curated playlists (${playlists.length})`
              : "Public playlists"}
          </p>
        </div>
        {user && (
          <button
            type="button"
            onClick={() => setCreateOpen(true)}
            className="inline-flex items-center gap-2 px-4 py-2 text-sm rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) font-medium hover:opacity-90 transition-opacity hover:cursor-pointer"
          >
            <Plus size={16} />
            New Playlist
          </button>
        )}
      </div>

      {isPending ? (
        <p className="text-sm text-(--color-fg-secondary)">Loading playlists...</p>
      ) : playlists.length === 0 ? (
        <div className="card p-10 flex flex-col items-center justify-center text-center gap-3">
          <ListMusic size={36} className="text-(--color-fg-tertiary)" />
          <p className="text-base font-medium">No playlists yet</p>
          <p className="text-sm text-(--color-fg-secondary)">
            {user
              ? "Create your first playlist to organize your favorite tracks and export to JSPF."
              : "Sign in to create and manage playlists."}
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
          {playlists.map((pl) => (
            <Link
              key={pl.id}
              to={`/playlist/${pl.id}`}
              className="card p-4 flex gap-4 items-center hover:border-(--color-primary) transition-colors group"
            >
              {pl.image?.medium ? (
                <img
                  src={pl.image.medium}
                  alt={pl.title}
                  className="w-20 h-20 rounded-(--border-radius) object-cover border border-(--color-bg-tertiary) shrink-0"
                />
              ) : (
                <div className="w-20 h-20 rounded-(--border-radius) bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                  <ListMusic size={28} className="text-(--color-fg-secondary)" />
                </div>
              )}
              <div className="flex flex-col min-w-0 flex-1 gap-1">
                <div className="flex items-center gap-1.5 min-w-0">
                  <h2 className="font-semibold text-base truncate group-hover:text-(--color-primary) transition-colors">
                    {pl.title}
                  </h2>
                  {pl.is_public ? (
                    <Globe size={13} className="shrink-0 text-(--color-fg-tertiary)" />
                  ) : (
                    <Lock size={13} className="shrink-0 text-(--color-fg-tertiary)" />
                  )}
                </div>
                {pl.description && (
                  <p className="text-xs text-(--color-fg-secondary) line-clamp-2">
                    {pl.description}
                  </p>
                )}
                <p className="text-xs text-(--color-fg-tertiary) mt-0.5">
                  {pl.track_count} {pl.track_count === 1 ? "track" : "tracks"}
                  {pl.total_duration > 0
                    ? ` · ${timeListenedString(pl.total_duration)}`
                    : ""}
                </p>
              </div>
            </Link>
          ))}
        </div>
      )}

      <Modal isOpen={createOpen} onClose={() => setCreateOpen(false)}>
        <form onSubmit={handleCreate} className="flex flex-col gap-4">
          <h3 className="header-font text-xl font-bold">New Playlist</h3>
          {error && (
            <p className="text-xs text-(--color-error)">{error}</p>
          )}
          <input
            type="text"
            placeholder="Playlist title"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            required
            className="px-3 py-2 text-sm rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary) text-(--color-fg) focus:outline-none focus:border-(--color-primary)"
          />
          <textarea
            placeholder="Description (optional)"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={3}
            className="px-3 py-2 text-sm rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary) text-(--color-fg) focus:outline-none focus:border-(--color-primary)"
          />
          <label className="inline-flex items-center gap-2 text-sm text-(--color-fg-secondary) hover:cursor-pointer">
            <input
              type="checkbox"
              checked={isPublic}
              onChange={(e) => setIsPublic(e.target.checked)}
            />
            Public playlist
          </label>
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setCreateOpen(false)}
              className="px-4 py-2 text-sm rounded-(--border-radius) border border-(--color-bg-tertiary) hover:cursor-pointer"
            >
              Cancel
            </button>
            <AsyncButton loading={creating} type="submit">
              Create Playlist
            </AsyncButton>
          </div>
        </form>
      </Modal>
    </main>
  );
}
