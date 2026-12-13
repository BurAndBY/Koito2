import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import {
  apiFetch,
  getObsessions,
  type PaginatedResponse,
  type Ranked,
  type Stats,
  type Track,
} from "api/api";
import { useAppContext } from "~/providers/AppProvider";
import { Disc3, Flame, Pencil } from "lucide-react";
import AccountProfileModal from "./modals/AccountProfileModal";
import { Modal } from "./modals/Modal";
import LoginForm from "./modals/LoginForm";
import ObsessionsModal from "./modals/ObsessionsModal";

export default function AccountBanner() {
  const { user, account, firstActivity } = useAppContext();
  const [editOpen, setEditOpen] = useState(false);
  const [authOpen, setAuthOpen] = useState(false);
  const [obsessionsOpen, setObsessionsOpen] = useState(false);

  const profile = user || account;

  const { data: stats } = useQuery({
    queryKey: ["stats", "all_time"],
    queryFn: () => apiFetch<Stats>("/apis/web/v1/stats", { period: "all_time" }),
  });

  const { data: topTracksData } = useQuery({
    queryKey: ["top-tracks-banner", "all_time"],
    queryFn: () =>
      apiFetch<PaginatedResponse<Ranked<Track>>>("/apis/web/v1/top/tracks", {
        period: "all_time",
        limit: 1,
      }),
  });

  const { data: obsessionsData } = useQuery({
    queryKey: ["obsessions"],
    queryFn: getObsessions,
  });

  const currentObsession = obsessionsData?.current || null;
  const totalObsessions = obsessionsData?.total_count || 0;

  const topTrack = topTracksData?.items?.[0]?.item;
  const displayName = profile?.display_name || profile?.username || "Koito";
  const username = profile?.username || "";
  const avatarSrc = profile?.avatar?.medium || "";
  const bannerSrc = profile?.banner || "";
  const posX = profile?.banner_pos_x ?? 50;
  const posY = profile?.banner_pos_y ?? 50;
  const zoom = profile?.banner_zoom ?? 100;
  const initial = displayName.charAt(0).toUpperCase();

  const scrobblingSince = firstActivity
    ? firstActivity.toLocaleDateString(undefined, {
        month: "short",
        year: "numeric",
      })
    : null;

  return (
    <section className="relative w-full overflow-hidden">
      {/* Background layer */}
      {bannerSrc ? (
        <img
          src={bannerSrc}
          alt=""
          aria-hidden="true"
          className="absolute inset-0 w-full h-full object-cover select-none pointer-events-none"
          style={{
            objectPosition: `${posX}% ${posY}%`,
            transform: `scale(${zoom / 100})`,
            transformOrigin: `${posX}% ${posY}%`,
          }}
        />
      ) : (
        <div
          className="absolute inset-0"
          style={{
            background:
              "radial-gradient(ellipse at 20% 0%, color-mix(in srgb, var(--color-primary) 18%, var(--color-bg-secondary)) 0%, var(--color-bg-secondary) 55%, var(--color-bg) 100%)",
          }}
        />
      )}

      {/* Smooth fade-out into theme background (no hard bottom border) */}
      <div
        className="absolute inset-0 pointer-events-none"
        style={{
          background: bannerSrc
            ? "linear-gradient(to bottom, color-mix(in srgb, var(--color-bg) 25%, transparent) 0%, color-mix(in srgb, var(--color-bg) 68%, transparent) 58%, var(--color-bg) 100%)"
            : "linear-gradient(to bottom, transparent 0%, color-mix(in srgb, var(--color-bg) 60%, transparent) 70%, var(--color-bg) 100%)",
        }}
      />

      {/* Foreground Content */}
      <div className="relative z-10 max-w-6xl mx-auto px-5 sm:px-10 pt-8 pb-10 sm:pt-10 sm:pb-12">
        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-6">
          {/* Left: Avatar + Name + Bio */}
          <div className="flex items-center gap-4 sm:gap-5 min-w-0 flex-1">
            <button
              type="button"
              onClick={() => (user ? setEditOpen(true) : setAuthOpen(true))}
              title={
                user ? "Customize avatar & banner" : "Log in or create account"
              }
              className="relative w-20 h-20 sm:w-24 sm:h-24 rounded-full overflow-hidden border-2 border-(--color-bg-tertiary) bg-(--color-bg-secondary) shrink-0 shadow-lg flex items-center justify-center group hover:border-(--color-primary) hover:cursor-pointer"
            >
              {avatarSrc ? (
                <img
                  src={avatarSrc}
                  alt={displayName}
                  className="w-full h-full object-cover"
                />
              ) : (
                <span className="header-font text-3xl sm:text-4xl font-bold leading-none pt-0.5 text-(--color-primary) select-none">
                  {initial}
                </span>
              )}
              {user && (
                <div className="absolute inset-0 bg-black/45 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
                  <Pencil size={18} className="text-white" />
                </div>
              )}
            </button>

            <div className="flex flex-col justify-center min-w-0 flex-1 overflow-hidden">
              <h2 className="header-font text-2xl sm:text-4xl font-bold leading-tight truncate text-(--color-fg)">
                {displayName}
              </h2>
              <div className="flex flex-col text-xs text-(--color-fg-tertiary) mt-0.5 leading-snug min-w-0">
                {username && <span className="truncate">@{username}</span>}
                {scrobblingSince && (
                  <span className="truncate">
                    scrobbling since {scrobblingSince}
                  </span>
                )}
              </div>
              {profile?.bio && (
                <p className="text-sm text-(--color-fg) font-normal mt-2 pl-2.5 border-l-2 border-(--color-primary)/70 line-clamp-2 max-w-md leading-snug break-words">
                  {profile.bio}
                </p>
              )}
            </div>
          </div>

          {/* Right: Last.fm-style Scrobbles, Artists, Top Track */}
          <div className="flex flex-wrap sm:flex-nowrap items-center justify-between lg:justify-end gap-5 sm:gap-7 w-full lg:w-auto shrink-0">
            <div className="flex items-center gap-5 sm:gap-7 shrink-0">
              <div className="flex flex-col">
                <span className="text-[11px] uppercase tracking-wider text-(--color-fg-secondary)">
                  Scrobbles
                </span>
                <span className="header-font text-xl sm:text-2xl font-bold text-(--color-fg) leading-tight">
                  {stats ? stats.listen_count.toLocaleString() : "—"}
                </span>
              </div>

              <div className="flex flex-col">
                <span className="text-[11px] uppercase tracking-wider text-(--color-fg-secondary)">
                  Artists
                </span>
                <span className="header-font text-xl sm:text-2xl font-bold text-(--color-fg) leading-tight">
                  {stats ? stats.artist_count.toLocaleString() : "—"}
                </span>
              </div>
            </div>

            {currentObsession ? (
              <button
                type="button"
                onClick={() => setObsessionsOpen(true)}
                title={
                  currentObsession.reason
                    ? `Obsession: ${currentObsession.reason}`
                    : "View obsessions"
                }
                className="flex items-center gap-3 px-3 py-2 rounded-(--border-radius) bg-(--color-bg-secondary)/75 backdrop-blur-sm border border-(--color-primary)/50 hover:border-(--color-primary) transition-colors max-w-[270px] sm:max-w-[300px] text-left group hover:cursor-pointer"
              >
                {currentObsession.track.image?.small ? (
                  <img
                    src={currentObsession.track.image.small}
                    alt={currentObsession.track.title}
                    className="w-10 h-10 rounded-[6px] object-cover shrink-0 border border-(--color-bg-tertiary)"
                  />
                ) : (
                  <div className="w-10 h-10 rounded-[6px] bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                    <Flame size={18} className="text-(--color-primary)" />
                  </div>
                )}
                <div className="flex flex-col min-w-0">
                  <span className="inline-flex items-center gap-1 text-[10px] uppercase tracking-wider text-(--color-primary) font-medium">
                    <Flame size={10} />
                    Obsession
                  </span>
                  <span className="text-sm font-semibold truncate text-(--color-fg) group-hover:text-(--color-primary) transition-colors">
                    {currentObsession.track.title}
                  </span>
                  <span className="text-xs text-(--color-fg-secondary) truncate">
                    {currentObsession.reason
                      ? `“${currentObsession.reason}”`
                      : currentObsession.track.artists
                          ?.map((a) => a.name)
                          .join(", ")}
                  </span>
                </div>
              </button>
            ) : (
              (user || totalObsessions > 0) && (
                <button
                  type="button"
                  onClick={() => setObsessionsOpen(true)}
                  className="inline-flex items-center gap-1.5 px-3 py-2 text-xs font-medium rounded-(--border-radius) bg-(--color-bg-secondary)/75 backdrop-blur-sm border border-(--color-bg-tertiary) text-(--color-fg-secondary) hover:text-(--color-fg) hover:border-(--color-primary) transition-colors hover:cursor-pointer"
                >
                  <Flame size={13} className="text-(--color-primary)" />
                  {totalObsessions > 0
                    ? `Obsessions (${totalObsessions})`
                    : "Set Obsession"}
                </button>
              )
            )}

            {topTrack && (
              <Link
                to={`/track/${topTrack.id}`}
                className="flex items-center gap-3 px-3 py-2 rounded-(--border-radius) bg-(--color-bg-secondary)/75 backdrop-blur-sm border border-(--color-bg-tertiary) hover:border-(--color-primary) transition-colors max-w-[260px] xl:max-w-[300px] min-w-0 group"
              >
                {topTrack.image?.small ? (
                  <img
                    src={topTrack.image.small}
                    alt={topTrack.title}
                    className="w-10 h-10 rounded-[6px] object-cover shrink-0 border border-(--color-bg-tertiary)"
                  />
                ) : (
                  <div className="w-10 h-10 rounded-[6px] bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                    <Disc3 size={18} className="text-(--color-fg-secondary)" />
                  </div>
                )}
                <div className="flex flex-col min-w-0">
                  <span className="text-[10px] uppercase tracking-wider text-(--color-fg-secondary)">
                    Top Track · {topTrack.listen_count.toLocaleString()} plays
                  </span>
                  <span className="text-sm font-semibold truncate text-(--color-fg) group-hover:text-(--color-primary) transition-colors">
                    {topTrack.title}
                  </span>
                  <span className="text-xs text-(--color-fg-secondary) truncate">
                    {topTrack.artists?.map((a) => a.name).join(", ")}
                  </span>
                </div>
              </Link>
            )}
          </div>
        </div>
      </div>

      <AccountProfileModal open={editOpen} setOpen={setEditOpen} />
      <ObsessionsModal open={obsessionsOpen} setOpen={setObsessionsOpen} />
      <Modal isOpen={authOpen} onClose={() => setAuthOpen(false)} maxW={460}>
        <LoginForm />
      </Modal>
    </section>
  );
}
