import { useState } from "react";
import { Link } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { addTrackToPlaylist, createPlaylist, getPlaylists } from "api/api";
import { Check, ListMusic, Lock, Plus } from "lucide-react";
import { Modal } from "./Modal";
import { AsyncButton } from "../AsyncButton";

interface Props {
  open: boolean;
  setOpen: (open: boolean) => void;
  track: { id: number; title: string };
}

export default function AddToPlaylistModal({ open, setOpen, track }: Props) {
  const queryClient = useQueryClient();
  const { data: playlists = [], isPending } = useQuery({
    queryKey: ["playlists", "me"],
    queryFn: () => getPlaylists(),
    enabled: open,
  });

  const [addedIds, setAddedIds] = useState<number[]>([]);
  const [newTitle, setNewTitle] = useState("");
  const [isPublic, setIsPublic] = useState(true);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState("");

  const handleAdd = async (playlistId: number) => {
    setError("");
    try {
      const r = await addTrackToPlaylist(playlistId, track.id);
      if (!r.ok) {
        const j = await r.json().catch(() => ({}));
        setError(j.error || "Failed to add track");
        return;
      }
      setAddedIds((prev) => (prev.includes(playlistId) ? prev : [...prev, playlistId]));
      queryClient.invalidateQueries({ queryKey: ["playlists"] });
      queryClient.invalidateQueries({ queryKey: ["playlist", playlistId] });
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to add track");
    }
  };

  const handleCreateAndAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = newTitle.trim();
    if (!title) return;
    setCreating(true);
    setError("");
    try {
      const created = await createPlaylist({ title, is_public: isPublic });
      const r = await addTrackToPlaylist(created.id, track.id);
      if (!r.ok) {
        const j = await r.json().catch(() => ({}));
        setError(j.error || "Playlist created, but failed to add track");
      } else {
        setAddedIds((prev) => [...prev, created.id]);
      }
      setNewTitle("");
      queryClient.invalidateQueries({ queryKey: ["playlists"] });
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to create playlist");
    } finally {
      setCreating(false);
    }
  };

  return (
    <Modal isOpen={open} onClose={() => setOpen(false)} maxW={420}>
      <div className="flex flex-col gap-3.5 w-full">
        <div>
          <h3 className="header-font text-xl font-bold flex items-center gap-2">
            <ListMusic size={20} className="text-(--color-primary)" />
            Add to Playlist
          </h3>
          <p className="text-xs text-(--color-fg-secondary) mt-1 truncate">
            {track.title}
          </p>
        </div>

        {error && (
          <p className="text-xs text-(--color-error) bg-(--color-bg-tertiary)/50 px-3 py-2 rounded-(--border-radius)">
            {error}
          </p>
        )}

        <div className="flex flex-col gap-2 max-h-64 overflow-y-auto pr-1">
          {isPending ? (
            <p className="text-sm text-(--color-fg-secondary) py-4 text-center">
              Loading playlists...
            </p>
          ) : playlists.length === 0 ? (
            <p className="text-sm text-(--color-fg-secondary) py-4 text-center">
              You don&apos;t have any playlists yet. Create one below.
            </p>
          ) : (
            playlists.map((pl) => {
              const added = addedIds.includes(pl.id);
              return (
                <div
                  key={pl.id}
                  className="flex items-center justify-between gap-3 px-3 py-2 rounded-(--border-radius) bg-(--color-bg-tertiary)/50 border border-(--color-bg-tertiary)"
                >
                  <div className="flex flex-col min-w-0">
                    <Link
                      to={`/playlist/${pl.id}`}
                      onClick={() => setOpen(false)}
                      className="text-sm font-medium truncate hover:text-(--color-primary) flex items-center gap-1.5"
                    >
                      {!pl.is_public && (
                        <Lock size={12} className="shrink-0 text-(--color-fg-tertiary)" />
                      )}
                      <span className="truncate">{pl.title}</span>
                    </Link>
                    <span className="text-xs text-(--color-fg-secondary)">
                      {pl.track_count} {pl.track_count === 1 ? "track" : "tracks"}
                    </span>
                  </div>
                  <button
                    type="button"
                    onClick={() => handleAdd(pl.id)}
                    className={`px-3 py-1.5 text-xs rounded-(--border-radius) border transition-colors shrink-0 inline-flex items-center gap-1 hover:cursor-pointer ${
                      added
                        ? "border-(--color-primary) text-(--color-primary) bg-(--color-primary)/10"
                        : "border-(--color-bg-tertiary) bg-(--color-bg-secondary) hover:border-(--color-primary)"
                    }`}
                  >
                    {added ? (
                      <>
                        <Check size={13} />
                        Added
                      </>
                    ) : (
                      <>
                        <Plus size={13} />
                        Add
                      </>
                    )}
                  </button>
                </div>
              );
            })
          )}
        </div>

        <form
          onSubmit={handleCreateAndAdd}
          className="flex flex-col gap-2.5 pt-3 border-t border-(--color-bg-tertiary)"
        >
          <p className="text-xs uppercase tracking-wider text-(--color-fg-secondary)">
            New Playlist
          </p>
          <div className="flex gap-2 items-center">
            <input
              type="text"
              placeholder="Playlist title"
              value={newTitle}
              onChange={(e) => setNewTitle(e.target.value)}
              className="flex-1 px-3 py-1.5 text-sm rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary) text-(--color-fg) focus:outline-none focus:border-(--color-primary)"
            />
            <button
              type="submit"
              disabled={creating}
              className="px-3.5 py-1.5 text-sm font-medium rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) disabled:opacity-50 shrink-0 hover:cursor-pointer"
            >
              {creating ? "Creating..." : "Create"}
            </button>
          </div>
          <label className="inline-flex items-center gap-2 text-xs text-(--color-fg-secondary) hover:cursor-pointer">
            <input
              type="checkbox"
              checked={isPublic}
              onChange={(e) => setIsPublic(e.target.checked)}
            />
            Public playlist
          </label>
        </form>
      </div>
    </Modal>
  );
}
