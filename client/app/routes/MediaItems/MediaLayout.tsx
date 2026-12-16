import React, { useEffect, useState } from "react";
import { average } from "color.js";
import { type ImageList, type SearchResponse } from "api/api";
import ImageDropHandler from "~/components/ImageDropHandler";
import { Edit, Flame, ImageIcon, ListPlus, Merge, Plus, Trash } from "lucide-react";
import { useAppContext } from "~/providers/AppProvider";
import MergeModal from "~/components/modals/MergeModal";
import ImageReplaceModal from "~/components/modals/ImageReplaceModal";
import DeleteModal from "~/components/modals/DeleteModal";
import EditModal from "~/components/modals/EditModal/EditModal";
import AddListenModal from "~/components/modals/AddListenModal";
import AddToPlaylistModal from "~/components/modals/AddToPlaylistModal";
import ObsessionsModal from "~/components/modals/ObsessionsModal";
import MbzIcon from "~/components/icons/MbzIcon";
import { timeListenedString } from "~/utils/utils";
import { Link } from "react-router";
import useWindowWidth from "~/hooks/useWindowWidth";

export type MergeFunc = (
  from: number,
  to: number,
  replaceImage: boolean,
) => Promise<Response>;
export type MergeSearchCleanerFunc = (
  r: SearchResponse,
  id: number,
) => SearchResponse;

interface Props {
  type: "Track" | "Album" | "Artist";
  title: string;
  img: ImageList;
  id: number;
  rank: number;
  musicbrainzId: string;
  listenCount: number;
  timeListened: number;
  firstListen: number; // unix
  imgItemId: number;
  mergeFunc: MergeFunc;
  mergeCleanerFunc: MergeSearchCleanerFunc;
  children: React.ReactNode;
  subContent: React.ReactNode;
}

export default function MediaLayout(props: Props) {
  const [bgColor, setBgColor] = useState<string>("(--color-bg)");
  const [mergeModalOpen, setMergeModalOpen] = useState(false);
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [imageModalOpen, setImageModalOpen] = useState(false);
  const [renameModalOpen, setRenameModalOpen] = useState(false);
  const [addListenModalOpen, setAddListenModalOpen] = useState(false);
  const [obsessionModalOpen, setObsessionModalOpen] = useState(false);
  const [addToPlaylistOpen, setAddToPlaylistOpen] = useState(false);
  const { user } = useAppContext();
  const isAdmin = user?.role === "admin";

  useEffect(() => {
    average(props.img.xs, { amount: 1 }).then((color) => {
      setBgColor(`rgba(${color[0]},${color[1]},${color[2]},0.2)`);
    });
  }, [props.img]);

  const replaceImageCallback = () => {
    window.location.reload();
  };

  const title = `${props.title} - Koito`;
  const iconSize = 17;

  const headersizeclass =
    props.title.length > 28 ? "text-2xl lg:text-5xl" : "text-3xl lg:text-7xl";

  const hasActions = Boolean(
    props.musicbrainzId || (user && props.type === "Track") || isAdmin,
  );
  const actionBtnClass =
    "inline-flex items-center justify-center w-9 h-9 rounded-(--border-radius) bg-(--color-bg-secondary)/75 border border-(--color-bg-tertiary) text-(--color-fg-secondary) hover:text-(--color-fg) hover:border-(--color-primary) transition-colors hover:cursor-pointer";

  return (
    <main
      className="w-full flex flex-col grow"
      style={{
        background: `linear-gradient(to bottom, ${bgColor}, transparent 800px)`,
      }}
    >
      {isAdmin && (
        <ImageDropHandler
          itemType={props.type.toLowerCase() === "artist" ? "artist" : "album"}
          onComplete={replaceImageCallback}
        />
      )}
      <title>{title}</title>
      <meta property="og:title" content={title} />
      <meta name="description" content={title} />
      <div className="mx-auto w-19/20 sm:w-auto sm:mx-10 sm:ml-10 mt-6 sm:mt-12">
        <div className="flex gap-8 flex-wrap md:flex-nowrap relative sm:mb-6">
          <div className="flex flex-col justify-around">
            <img
              fetchPriority="high"
              style={{ zIndex: 5 }}
              src={props.img.large}
              srcSet={`${props.img.large} 1x, ${props.img.xl} 2x`}
              sizes="(max-width: 480px) 280px, 385px"
              alt={props.title}
              className="md:w-[385px] rounded-(--border-radius) border w-[280px] h-[280px] h-auto"
            />
          </div>
          <div className="flex flex-col items-start justify-between flex-1 min-w-0">
            <div className="flex flex-col items-start">
              <h3>{props.type}</h3>
              <div className="flex">
                <h5
                  className={`mt-2 sm:mt-4 mb-1 sm:mb-3 font-semibold ${headersizeclass}`}
                >
                  {props.title}
                  <span className="text-xl font-medium text-(--color-fg-secondary) pl-2">
                    {props.rank !== 0 && "#" + props.rank}
                  </span>
                </h5>
              </div>
              <div className="flex flex-col gap-1.5 items-start">
                {props.subContent}
                {props.listenCount > 0 && (
                  <p>
                    {props.listenCount} play{props.listenCount > 1 ? "s" : ""}
                  </p>
                )}
                {props.timeListened !== 0 && (
                  <p title={Math.floor(props.timeListened / 60 / 60) + " hours"}>
                    {timeListenedString(props.timeListened)}
                  </p>
                )}
                {props.firstListen > 0 && (
                  <p title={new Date(props.firstListen * 1000).toLocaleString()}>
                    Listening since{" "}
                    {new Date(props.firstListen * 1000).toLocaleDateString()}
                  </p>
                )}
              </div>
            </div>

            {hasActions && (
              <div className="mt-5 flex flex-wrap gap-2 items-center">
                {props.musicbrainzId && (
                  <Link
                    title="View on MusicBrainz"
                    target="_blank"
                    className={actionBtnClass}
                    to={`https://musicbrainz.org/${props.type.toLowerCase()}/${
                      props.musicbrainzId
                    }`}
                  >
                    <MbzIcon size={iconSize} hover />
                  </Link>
                )}
                {user && props.type === "Track" && (
                  <>
                    <button
                      title="Add Listen"
                      className={actionBtnClass}
                      onClick={() => setAddListenModalOpen(true)}
                    >
                      <Plus size={iconSize} />
                    </button>
                    <AddListenModal
                      open={addListenModalOpen}
                      setOpen={setAddListenModalOpen}
                      trackid={props.id}
                    />
                    <button
                      title="Set as Obsession"
                      className={actionBtnClass}
                      onClick={() => setObsessionModalOpen(true)}
                    >
                      <Flame size={iconSize} />
                    </button>
                    <ObsessionsModal
                      open={obsessionModalOpen}
                      setOpen={setObsessionModalOpen}
                      preselectedTrack={{ id: props.id, title: props.title }}
                    />
                    <button
                      title="Add to Playlist"
                      className={actionBtnClass}
                      onClick={() => setAddToPlaylistOpen(true)}
                    >
                      <ListPlus size={iconSize} />
                    </button>
                    <AddToPlaylistModal
                      open={addToPlaylistOpen}
                      setOpen={setAddToPlaylistOpen}
                      track={{ id: props.id, title: props.title }}
                    />
                  </>
                )}
                {isAdmin && (
                  <>
                    <button
                      title="Edit Item"
                      className={actionBtnClass}
                      onClick={() => setRenameModalOpen(true)}
                    >
                      <Edit size={iconSize} />
                    </button>

                    {props.type !== "Track" && (
                      <button
                        title="Replace Image"
                        className={actionBtnClass}
                        onClick={() => setImageModalOpen(true)}
                      >
                        <ImageIcon size={iconSize} />
                      </button>
                    )}
                    <button
                      title="Merge Items"
                      className={actionBtnClass}
                      onClick={() => setMergeModalOpen(true)}
                    >
                      <Merge size={iconSize} />
                    </button>
                    <button
                      title="Delete Item"
                      className="inline-flex items-center justify-center w-9 h-9 rounded-(--border-radius) bg-(--color-bg-secondary)/75 border border-(--color-bg-tertiary) text-(--color-fg-secondary) hover:text-(--color-error) hover:border-(--color-error) transition-colors hover:cursor-pointer"
                      onClick={() => setDeleteModalOpen(true)}
                    >
                      <Trash size={iconSize} />
                    </button>
                    <EditModal
                      open={renameModalOpen}
                      setOpen={setRenameModalOpen}
                      type={props.type.toLowerCase()}
                      id={props.id}
                    />
                    <ImageReplaceModal
                      open={imageModalOpen}
                      setOpen={setImageModalOpen}
                      id={props.imgItemId}
                      musicbrainzId={props.musicbrainzId}
                      type={props.type === "Track" ? "Album" : props.type}
                    />
                    <MergeModal
                      currentTitle={props.title}
                      mergeFunc={props.mergeFunc}
                      mergeCleanerFunc={props.mergeCleanerFunc}
                      type={props.type}
                      currentId={props.id}
                      open={mergeModalOpen}
                      setOpen={setMergeModalOpen}
                    />
                    <DeleteModal
                      open={deleteModalOpen}
                      setOpen={setDeleteModalOpen}
                      title={props.title}
                      id={props.id}
                      type={props.type}
                    />
                  </>
                )}
              </div>
            )}
          </div>
        </div>
        {props.children}
      </div>
    </main>
  );
}
