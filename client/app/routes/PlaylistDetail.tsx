import { useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  addTrackToPlaylist,
  deletePlaylist,
  deletePlaylistImage,
  getPlaylist,
  playlistJspfUrl,
  removeTrackFromPlaylist,
  reorderPlaylistTracks,
  search,
  type Track,
  updatePlaylist,
  uploadPlaylistImage,
} from "api/api";
import {
  ArrowDown,
  ArrowUp,
  Download,
  Edit,
  Globe,
  ImagePlus,
  ListMusic,
  Lock,
  Plus,
  Search,
  Trash,
  Trash2,
  X,
} from "lucide-react";
import { useAppContext } from "~/providers/AppProvider";
import { timeListenedString } from "~/utils/utils";
import { AsyncButton } from "~/components/AsyncButton";
import { Modal } from "~/components/modals/Modal";

export function meta() {
  return [{ title: "Playlist - Koito" }];
}

function formatDuration(sec: number): string {
  if (!sec || sec <= 0) return "--:--";
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${m}:${String(s).padStart(2, "0")}`;
}

export default function PlaylistDetail() {
  const { id } = useParams();
  const playlistId = Number(id);
  const { user } = useAppContext();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const {
    data: playlist,
    isPending,
    isError,
  } = useQuery({
    queryKey: ["playlist", playlistId],
    queryFn: () => getPlaylist(playlistId),
    enabled: Number.isFinite(playlistId) && playlistId > 0,
    retry: false,
  });

  const isOwner = Boolean(user && playlist && user.id === playlist.user_id);

  const [editing, setEditing] = useState(false);
  const [editTitle, setEditTitle] = useState("");
  const [editDesc, setEditDesc] = useState("");
  const [editPublic, setEditPublic] = useState(true);
  const [saving, setSaving] = useState(false);
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const [trackQuery, setTrackQuery] = useState("");
  const [searchResults, setSearchResults] = useState<Track[]>([]);
  const [searching, setSearching] = useState(false);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["playlist", playlistId] });
    queryClient.invalidateQueries({ queryKey: ["playlists"] });
  };

  const startEdit = () => {
    if (!playlist) return;
    setEditTitle(playlist.title);
    setEditDesc(playlist.description || "");
    setEditPublic(playlist.is_public);
    setEditing(true);
  };

  const handleSaveEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!playlist || !editTitle.trim()) return;
    setSaving(true);
    try {
      await updatePlaylist(playlist.id, {
        title: editTitle.trim(),
        description: editDesc.trim(),
        is_public: editPublic,
      });
      setEditing(false);
      refresh();
    } finally {
      setSaving(false);
    }
  };

  const handleDeletePlaylist = async () => {
    if (!playlist) return;
    setDeleting(true);
    try {
      const r = await deletePlaylist(playlist.id);
      if (r.ok) {
        queryClient.invalidateQueries({ queryKey: ["playlists"] });
        navigate("/playlists");
      }
    } finally {
      setDeleting(false);
    }
  };

  const handleImageUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!playlist || !e.target.files?.[0]) return;
    const fd = new FormData();
    fd.set("image", e.target.files[0]);
    const r = await uploadPlaylistImage(playlist.id, fd);
    if (r.ok) refresh();
    e.target.value = "";
  };

  const handleRemoveImage = async () => {
    if (!playlist) return;
    const r = await deletePlaylistImage(playlist.id);
    if (r.ok) refresh();
  };

  const handleSearchTracks = async (val: string) => {
    setTrackQuery(val);
    if (val.trim().length < 2) {
      setSearchResults([]);
      return;
    }
    setSearching(true);
    try {
      const res = await search(val.trim());
      setSearchResults(res.tracks || []);
    } finally {
      setSearching(false);
    }
  };

  const handleAddTrack = async (trackId: number) => {
    if (!playlist) return;
    const r = await addTrackToPlaylist(playlist.id, trackId);
    if (r.ok) {
      setTrackQuery("");
      setSearchResults([]);
      refresh();
    }
  };

  const handleRemoveTrack = async (itemId: number) => {
    if (!playlist) return;
    const r = await removeTrackFromPlaylist(playlist.id, itemId);
    if (r.ok) refresh();
  };

  const handleMoveTrack = async (idx: number, delta: -1 | 1) => {
    if (!playlist?.tracks) return;
    const nextIdx = idx + delta;
    if (nextIdx < 0 || nextIdx >= playlist.tracks.length) return;
    const ids = playlist.tracks.map((t) => t.id);
    const [moved] = ids.splice(idx, 1);
    ids.splice(nextIdx, 0, moved);
    await reorderPlaylistTracks(playlist.id, ids);
    refresh();
  };

  if (isPending) {
    return (
      <main className="flex flex-col grow items-center justify-center py-20">
        <p className="text-sm text-(--color-fg-secondary)">Loading playlist...</p>
      </main>
    );
  }

  if (isError || !playlist) {
    return (
      <main className="flex flex-col grow items-center justify-center py-20 gap-4">
        <h2 className="header-font text-2xl font-bold">Playlist not found</h2>
        <Link to="/playlists" className="text-sm text-(--color-primary) hover:underline">
          Back to Playlists
        </Link>
      </main>
    );
  }

  const tracks = playlist.tracks || [];
  const iconSize = 17;
  const actionBtnClass =
    "inline-flex items-center justify-center w-9 h-9 rounded-(--border-radius) bg-(--color-bg-secondary)/75 border border-(--color-bg-tertiary) text-(--color-fg-secondary) hover:text-(--color-fg) hover:border-(--color-primary) transition-colors hover:cursor-pointer";
  const deleteBtnClass =
    "inline-flex items-center justify-center w-9 h-9 rounded-(--border-radius) bg-(--color-bg-secondary)/75 border border-(--color-bg-tertiary) text-(--color-fg-secondary) hover:text-(--color-error) hover:border-(--color-error) transition-colors hover:cursor-pointer";

  return (
    <main className="flex flex-col grow w-full max-w-5xl mx-auto px-4 sm:px-10 py-8 sm:py-12 gap-8">
      <div className="flex flex-col sm:flex-row gap-6 items-start sm:items-stretch border-b border-(--color-bg-tertiary) pb-6">
        <div className="relative group w-44 h-44 sm:w-52 sm:h-52 rounded-(--border-radius) overflow-hidden shrink-0 border border-(--color-bg-tertiary) bg-(--color-bg-tertiary)">
          {playlist.image?.large ? (
            <img
              src={playlist.image.large}
              alt={playlist.title}
              className="w-full h-full object-cover"
            />
          ) : (
            <div className="w-full h-full flex items-center justify-center">
              <ListMusic size={48} className="text-(--color-fg-secondary)" />
            </div>
          )}
          {isOwner && (
            <>
              <input
                ref={fileInputRef}
                type="file"
                accept="image/*"
                className="hidden"
                onChange={handleImageUpload}
              />
              <div className="absolute inset-0 bg-black/60 opacity-0 group-hover:opacity-100 focus-within:opacity-100 transition-opacity flex items-center justify-center gap-2">
                <button
                  type="button"
                  title="Change Cover"
                  onClick={() => fileInputRef.current?.click()}
                  className={actionBtnClass}
                >
                  <ImagePlus size={iconSize} />
                </button>
                {playlist.image?.large && (
                  <button
                    type="button"
                    title="Remove Cover"
                    onClick={handleRemoveImage}
                    className={deleteBtnClass}
                  >
                    <X size={iconSize} />
                  </button>
                )}
              </div>
            </>
          )}
        </div>

        <div className="flex-1 min-w-0 flex flex-col justify-between sm:min-h-52 gap-3">
          {editing ? (
            <form onSubmit={handleSaveEdit} className="flex flex-col justify-between h-full gap-2 max-w-lg">
              <div className="flex flex-col gap-2">
                <input
                  type="text"
                  value={editTitle}
                  onChange={(e) => setEditTitle(e.target.value)}
                  required
                  className="px-3 py-1.5 text-base font-bold rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary)"
                />
                <textarea
                  value={editDesc}
                  onChange={(e) => setEditDesc(e.target.value)}
                  rows={2}
                  placeholder="Description"
                  className="px-3 py-1.5 text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary)"
                />
              </div>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <label className="inline-flex items-center gap-2 text-xs text-(--color-fg-secondary) hover:cursor-pointer">
                  <input
                    type="checkbox"
                    checked={editPublic}
                    onChange={(e) => setEditPublic(e.target.checked)}
                  />
                  Public playlist
                </label>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => setEditing(false)}
                    className="px-3 py-1.5 text-xs rounded-(--border-radius) border border-(--color-bg-tertiary) hover:cursor-pointer"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    disabled={saving}
                    className="px-3.5 py-1.5 text-xs font-medium rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) disabled:opacity-50 hover:cursor-pointer"
                  >
                    {saving ? "Saving..." : "Save"}
                  </button>
                </div>
              </div>
            </form>
          ) : (
            <>
              <div className="flex flex-col gap-1.5">
                <h1 className="header-font text-3xl sm:text-4xl font-bold leading-tight break-words">
                  {playlist.title}
                </h1>
                {playlist.description && (
                  <p className="text-sm text-(--color-fg-secondary)">
                    {playlist.description}
                  </p>
                )}
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-(--color-fg-secondary) mt-0.5">
                  {playlist.is_public ? (
                    <span className="inline-flex items-center gap-1 uppercase tracking-wider">
                      <Globe size={12} /> Public Playlist
                    </span>
                  ) : (
                    <span className="inline-flex items-center gap-1 uppercase tracking-wider">
                      <Lock size={12} /> Private Playlist
                    </span>
                  )}
                  {playlist.username && (
                    <Link
                      to={`/u/${playlist.username}`}
                      className="font-medium text-(--color-fg) hover:text-(--color-primary)"
                    >
                      @{playlist.username}
                    </Link>
                  )}
                  <span>
                    {playlist.track_count}{" "}
                    {playlist.track_count === 1 ? "track" : "tracks"}
                  </span>
                  {playlist.total_duration > 0 && (
                    <span>{timeListenedString(playlist.total_duration)}</span>
                  )}
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <a
                  href={playlistJspfUrl(playlist.id)}
                  download
                  title="Download JSPF"
                  className={actionBtnClass}
                >
                  <Download size={iconSize} />
                </a>
                {isOwner && (
                  <>
                    <button
                      type="button"
                      title="Edit Playlist"
                      onClick={startEdit}
                      className={actionBtnClass}
                    >
                      <Edit size={iconSize} />
                    </button>
                    <button
                      type="button"
                      title="Delete Playlist"
                      onClick={() => setDeleteModalOpen(true)}
                      className={deleteBtnClass}
                    >
                      <Trash size={iconSize} />
                    </button>
                  </>
                )}
              </div>
            </>
          )}
        </div>
      </div>

      {isOwner && (
        <div className="relative">
          <div className="flex items-center gap-2 px-3 py-2 rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) focus-within:border-(--color-primary) transition-colors">
            <Search size={16} className="text-(--color-fg-secondary)" />
            <input
              type="text"
              value={trackQuery}
              onChange={(e) => handleSearchTracks(e.target.value)}
              placeholder="Search tracks in your library to add..."
              className="flex-1 bg-transparent border-0 text-sm text-(--color-fg) outline-none focus:outline-none focus-visible:outline-none"
            />
          </div>
          {(searching || searchResults.length > 0) && (
            <div className="mt-2 card p-2 flex flex-col gap-1 max-h-60 overflow-y-auto">
              {searching ? (
                <p className="text-xs text-(--color-fg-secondary) px-2 py-1">
                  Searching...
                </p>
              ) : (
                searchResults.slice(0, 8).map((t) => (
                  <div
                    key={t.id}
                    className="flex items-center justify-between gap-3 px-2.5 py-1.5 rounded-(--border-radius) hover:bg-(--color-bg-tertiary)/50"
                  >
                    <div className="flex items-center gap-2.5 min-w-0 flex-1">
                      {t.image?.small ? (
                        <img
                          src={t.image.small}
                          alt={t.title}
                          className="w-9 h-9 rounded-(--border-radius) object-cover shrink-0"
                        />
                      ) : (
                        <div className="w-9 h-9 rounded-(--border-radius) bg-(--color-bg-tertiary) shrink-0" />
                      )}
                      <div className="flex flex-col min-w-0">
                        <span className="text-sm font-medium truncate">{t.title}</span>
                        <span className="text-xs text-(--color-fg-secondary) truncate">
                          {t.artists?.map((a) => a.name).join(", ")}
                        </span>
                      </div>
                    </div>
                    <button
                      type="button"
                      onClick={() => handleAddTrack(t.id)}
                      className="inline-flex items-center gap-1 px-2.5 py-1 text-xs rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) shrink-0 hover:cursor-pointer"
                    >
                      <Plus size={12} />
                      Add
                    </button>
                  </div>
                ))
              )}
            </div>
          )}
        </div>
      )}

      {tracks.length === 0 ? (
        <p className="text-sm text-(--color-fg-secondary) py-8 text-center">
          No tracks in this playlist yet.
        </p>
      ) : (
        <div className="flex flex-col divide-y divide-(--color-bg-tertiary) card">
          {tracks.map((item, idx) => (
            <div
              key={item.id}
              className="flex items-center gap-3 px-4 py-3 hover:bg-(--color-bg-tertiary)/30 transition-colors"
            >
              <span className="w-6 text-xs text-(--color-fg-tertiary) text-right shrink-0">
                {idx + 1}
              </span>
              {item.track.image?.small ? (
                <img
                  src={item.track.image.small}
                  alt={item.track.title}
                  className="w-10 h-10 rounded-(--border-radius) object-cover shrink-0"
                />
              ) : (
                <div className="w-10 h-10 rounded-(--border-radius) bg-(--color-bg-tertiary) shrink-0" />
              )}
              <div className="flex flex-col min-w-0 flex-1">
                <Link
                  to={`/track/${item.track.id}`}
                  className="text-sm font-medium truncate hover:text-(--color-primary)"
                >
                  {item.track.title}
                </Link>
                <div className="text-xs text-(--color-fg-secondary) truncate">
                  {item.track.artists?.map((a, i) => (
                    <span key={a.id}>
                      {i > 0 && ", "}
                      <Link to={`/artist/${a.id}`} className="hover:underline">
                        {a.name}
                      </Link>
                    </span>
                  ))}
                  {item.album_title && item.album_id ? (
                    <span>
                      {" · "}
                      <Link
                        to={`/album/${item.album_id}`}
                        className="hover:underline"
                      >
                        {item.album_title}
                      </Link>
                    </span>
                  ) : null}
                </div>
              </div>
              {item.duration > 0 && (
                <span className="text-xs text-(--color-fg-tertiary) tabular-nums shrink-0">
                  {formatDuration(item.duration)}
                </span>
              )}
              {isOwner && (
                <div className="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    title="Move Up"
                    disabled={idx === 0}
                    onClick={() => handleMoveTrack(idx, -1)}
                    className="p-1.5 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) disabled:opacity-30 hover:cursor-pointer"
                  >
                    <ArrowUp size={14} />
                  </button>
                  <button
                    type="button"
                    title="Move Down"
                    disabled={idx === tracks.length - 1}
                    onClick={() => handleMoveTrack(idx, 1)}
                    className="p-1.5 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) disabled:opacity-30 hover:cursor-pointer"
                  >
                    <ArrowDown size={14} />
                  </button>
                  <button
                    type="button"
                    title="Remove from Playlist"
                    onClick={() => handleRemoveTrack(item.id)}
                    className="p-1.5 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-error) hover:cursor-pointer"
                  >
                    <Trash2 size={14} />
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
      <Modal isOpen={deleteModalOpen} onClose={() => setDeleteModalOpen(false)}>
        <div className="flex flex-col gap-4">
          <h3 className="header-font text-xl font-bold">Delete Playlist?</h3>
          <p className="text-sm text-(--color-fg-secondary)">
            Are you sure you want to delete <span className="font-semibold text-(--color-fg)">{playlist.title}</span>? This cannot be undone.
          </p>
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setDeleteModalOpen(false)}
              className="px-4 py-2 text-sm rounded-(--border-radius) border border-(--color-bg-tertiary) hover:cursor-pointer"
            >
              Cancel
            </button>
            <AsyncButton loading={deleting} onClick={handleDeletePlaylist} danger>
              Delete
            </AsyncButton>
          </div>
        </div>
      </Modal>
    </main>
  );
}
