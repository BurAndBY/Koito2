// ListensTable.tsx
import ArtistLinks from "./ArtistLinks";
import Image from "./primitives/Image";
import { type Listen, type NowPlaying } from "api/api";
import { Link } from "react-router";
import { timeSince } from "~/utils/utils";
import { useAppContext } from "~/providers/AppProvider";
import { useState } from "react";
import { Flame, ListPlus, Plus, Trash2 } from "lucide-react";
import AddToPlaylistModal from "./modals/AddToPlaylistModal";
import ObsessionsModal from "./modals/ObsessionsModal";
import AddListenModal from "./modals/AddListenModal";
import { Modal } from "./modals/Modal";

interface ListensTableProps {
  listens: Listen[];
  npData?: NowPlaying;
  showNP?: boolean;
  hideArtists?: boolean;
  readOnly?: boolean;
  onDelete?: (listen: Listen) => void;
}

export default function ListensTable({
  listens,
  npData,
  showNP,
  hideArtists,
  readOnly = false,
  onDelete,
}: ListensTableProps) {
  const { user, account } = useAppContext();
  const isOwner = Boolean(
    user && !readOnly && (!account || user.username === account.username),
  );
  const [playlistTrack, setPlaylistTrack] = useState<{
    id: number;
    title: string;
  } | null>(null);
  const [obsessionTrack, setObsessionTrack] = useState<{
    id: number;
    title: string;
    artist?: string;
  } | null>(null);
  const [scrobbleTrackId, setScrobbleTrackId] = useState<number | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Listen | null>(null);
  const [deleting, setDeleting] = useState(false);

  const imgColSizeClasses = "py-3 min-w-8 sm:min-w-11";
  const imgSize = 32;
  const timeColClasses = "text-(--color-fg-tertiary) pr-2 sm:pr-4 sm:text-sm";
  const rowBtnClass =
    "p-1 rounded-(--border-radius) text-(--color-fg-tertiary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary)/60 transition-colors hover:cursor-pointer";

  const renderTrackActions = (
    track: { id: number; title: string; artists?: { name: string }[] },
    listen?: Listen,
  ) => (
    <div className="flex items-center justify-end gap-0.5 opacity-0 group-hover:opacity-100 focus-within:opacity-100 transition-opacity">
      <button
        type="button"
        title="Add to Playlist"
        aria-label="Add to Playlist"
        className={rowBtnClass}
        onClick={() => setPlaylistTrack({ id: track.id, title: track.title })}
      >
        <ListPlus size={14} />
      </button>
      <button
        type="button"
        title="Set as Obsession"
        aria-label="Set as Obsession"
        className={rowBtnClass}
        onClick={() =>
          setObsessionTrack({
            id: track.id,
            title: track.title,
            artist: track.artists?.map((a) => a.name).join(", "),
          })
        }
      >
        <Flame size={14} />
      </button>
      <button
        type="button"
        title="Scrobble Track"
        aria-label="Scrobble Track"
        className={rowBtnClass}
        onClick={() => setScrobbleTrackId(track.id)}
      >
        <Plus size={14} />
      </button>
      {listen && onDelete && (
        <button
          type="button"
          title="Remove Listen"
          aria-label="Delete"
          className="p-1 rounded-(--border-radius) text-(--color-fg-tertiary) hover:text-(--color-error) hover:bg-(--color-bg-tertiary)/60 transition-colors hover:cursor-pointer"
          onClick={() => setDeleteTarget(listen)}
        >
          <Trash2 size={14} />
        </button>
      )}
    </div>
  );

  return (
    <>
      <table className="table border-collapse mt-6 w-full">
      <tbody>
        {showNP && npData && (
          <tr className="group border-b border-(--color-bg-tertiary) relative last:border-b-0">
            <td className={imgColSizeClasses}>
              <Link to={`/track/${npData.track.id}`}>
                <Image
                  src={npData.track.image.small}
                  size={imgSize}
                  alt={npData.track.title}
                  lazy
                />
              </Link>
            </td>
            <td className="max-w-0 w-full px-2 py-2">
              <div>
                {!hideArtists && (
                  <>
                    <ArtistLinks artists={npData.track.artists} />
                    {" — "}
                  </>
                )}
                <Link
                  className="hover:text-(--color-fg-secondary)"
                  to={`/track/${npData.track.id}`}
                >
                  {npData.track.title}
                </Link>
              </div>
            </td>
            <td className={timeColClasses}>
              <div className="flex items-center justify-end gap-2 text-end">
                <div className="h-1.5 w-1.5 rounded-full bg-(--color-primary)" />
                {"Now Playing"}
              </div>
            </td>
            {isOwner && (
              <td className="hidden sm:table-cell pl-1 whitespace-nowrap">
                {renderTrackActions(npData.track)}
              </td>
            )}
          </tr>
        )}
        {listens.map((item) => (
          <tr
            key={`last_listen_${item.time}`}
            className="group border-b border-(--color-bg-tertiary) relative last:border-b-0"
          >
            <td className={imgColSizeClasses}>
              <Link to={`/track/${item.track.id}`}>
                <Image
                  src={item.track.image.small}
                  size={imgSize}
                  alt={item.track.title}
                />
              </Link>
            </td>
            <td className="max-w-0 w-full px-2 py-2">
              <div>
                {!hideArtists && (
                  <>
                    <ArtistLinks artists={item.track.artists} />
                    {" — "}
                  </>
                )}
                <Link
                  className="hover:text-(--color-fg-secondary)"
                  to={`/track/${item.track.id}`}
                >
                  {item.track.title}
                </Link>
              </div>
            </td>
            <td
              className={`text-end whitespace-nowrap ${timeColClasses}`}
              title={new Date(item.time).toString()}
            >
              {timeSince(new Date(item.time))}
            </td>
            {isOwner && (
              <td className="hidden sm:table-cell pl-1 whitespace-nowrap">
                {renderTrackActions(item.track, item)}
              </td>
            )}
          </tr>
        ))}
      </tbody>
    </table>
      {playlistTrack && (
        <AddToPlaylistModal
          open={Boolean(playlistTrack)}
          setOpen={(o) => !o && setPlaylistTrack(null)}
          track={playlistTrack}
        />
      )}
      {obsessionTrack && (
        <ObsessionsModal
          open={Boolean(obsessionTrack)}
          setOpen={(o: boolean) => !o && setObsessionTrack(null)}
          preselectedTrack={obsessionTrack}
        />
      )}
      {scrobbleTrackId !== null && (
        <AddListenModal
          open={scrobbleTrackId !== null}
          setOpen={(o: boolean) => !o && setScrobbleTrackId(null)}
          trackid={scrobbleTrackId}
        />
      )}
      {deleteTarget && onDelete && (
        <Modal
          isOpen={Boolean(deleteTarget)}
          onClose={() => !deleting && setDeleteTarget(null)}
          maxW={400}
        >
          <div className="flex flex-col gap-4">
            <h3 className="header-font text-lg font-semibold">
              Remove Listen?
            </h3>
            <p className="text-sm text-(--color-fg-secondary)">
              Are you sure you want to remove{" "}
              <span className="font-medium text-(--color-fg)">
                {deleteTarget.track.title}
              </span>{" "}
              from your listening history?
            </p>
            <div className="flex justify-end gap-2">
              <button
                type="button"
                disabled={deleting}
                onClick={() => setDeleteTarget(null)}
                className="px-3.5 py-1.5 text-xs rounded-(--border-radius) border border-(--color-bg-tertiary) hover:cursor-pointer"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={deleting}
                onClick={async () => {
                  setDeleting(true);
                  try {
                    await onDelete(deleteTarget);
                    setDeleteTarget(null);
                  } finally {
                    setDeleting(false);
                  }
                }}
                className="px-3.5 py-1.5 text-xs font-medium rounded-(--border-radius) bg-(--color-error) text-white disabled:opacity-50 hover:cursor-pointer"
              >
                {deleting ? "Removing..." : "Remove"}
              </button>
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}
