import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link, useParams } from "react-router";
import { getAccount, getObsessions, getPlaylists } from "api/api";
import { Flame, ListMusic } from "lucide-react";
import AccountBanner from "~/components/AccountBanner";
import AllTimeStats from "~/components/AllTimeStats";
import ActivityGrid from "~/components/ActivityGrid";
import PeriodSelector from "~/components/PeriodSelector";
import TopArtistsCard from "~/components/TopArtistsCard";
import TopAlbumsCard from "~/components/TopAlbumsCard";
import TopTracks from "~/components/TopTracks";
import LastPlayed from "~/components/LastPlayed";
import ObsessionsModal from "~/components/modals/ObsessionsModal";

export function meta({ params }: { params: { username?: string } }) {
  const name = params.username ? `@${params.username}` : "Profile";
  return [
    { title: `${name} - Koito` },
    { name: "description", content: `Listening profile for ${name}` },
  ];
}

export default function UserProfile() {
  const { username } = useParams();
  const [period, setPeriod] = useState("week");
  const [obsessionsOpen, setObsessionsOpen] = useState(false);

  const {
    data: profile,
    isPending,
    isError,
  } = useQuery({
    queryKey: ["account", username],
    queryFn: () => getAccount(username),
    enabled: Boolean(username),
    retry: false,
  });

  const { data: obsessionsData } = useQuery({
    queryKey: ["obsessions", username ?? "me"],
    queryFn: () => getObsessions(username),
    enabled: Boolean(profile),
  });

  const { data: publicPlaylists = [] } = useQuery({
    queryKey: ["playlists", username],
    queryFn: () => getPlaylists(username),
    enabled: Boolean(profile),
  });

  const currentObsession = obsessionsData?.current || null;

  if (isPending) {
    return (
      <main className="flex flex-col grow items-center justify-center w-full py-20 px-4 text-center">
        <p className="text-sm text-(--color-fg-secondary)">
          Loading profile...
        </p>
      </main>
    );
  }

  if (isError || !profile) {
    return (
      <main className="flex flex-col grow items-center justify-center w-full py-20 px-4 text-center gap-4">
        <h2 className="header-font text-3xl font-bold">Profile not found</h2>
        <p className="text-sm text-(--color-fg-secondary)">
          No account exists with username{" "}
          <span className="font-semibold">@{username}</span>.
        </p>
        <Link
          to="/"
          className="px-4 py-2 text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) hover:border-(--color-primary) transition-colors"
        >
          Back to Home
        </Link>
      </main>
    );
  }

  return (
    <main className="flex flex-col grow w-full pb-4">
      <AccountBanner
        username={username}
        readOnly
        accountOverride={profile ?? null}
      />
      <div className="flex-1 flex flex-col items-center gap-10 md:gap-12 min-h-0 mt-8 sm:mt-10 mx-4 sm:mx-10">
        {currentObsession && (
          <div className="w-full max-w-4xl flex items-center justify-between gap-4 px-4 py-3 card">
            <div className="flex items-center gap-3.5 min-w-0">
              {currentObsession.track.image?.small ? (
                <img
                  src={currentObsession.track.image.small}
                  alt={currentObsession.track.title}
                  className="w-12 h-12 rounded-(--border-radius) object-cover border border-(--color-bg-tertiary) shrink-0"
                />
              ) : (
                <div className="w-12 h-12 rounded-(--border-radius) bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                  <Flame size={20} className="text-(--color-primary)" />
                </div>
              )}
              <div className="flex flex-col min-w-0">
                <span className="inline-flex items-center gap-1 text-[11px] uppercase tracking-wider text-(--color-primary) font-medium">
                  <Flame size={11} />
                  Current Obsession
                </span>
                <div className="flex flex-wrap items-baseline gap-x-2 min-w-0">
                  <Link
                    to={`/track/${currentObsession.track.id}`}
                    className="font-semibold text-base truncate text-(--color-fg) hover:text-(--color-primary) transition-colors"
                  >
                    {currentObsession.track.title}
                  </Link>
                  <span className="text-sm text-(--color-fg-secondary) truncate">
                    by{" "}
                    {currentObsession.track.artists
                      ?.map((a) => a.name)
                      .join(", ")}
                  </span>
                </div>
                {currentObsession.reason && (
                  <p className="text-xs text-(--color-fg-secondary) italic truncate mt-0.5">
                    “{currentObsession.reason}”
                  </p>
                )}
              </div>
            </div>
            <button
              type="button"
              onClick={() => setObsessionsOpen(true)}
              className="text-xs text-(--color-fg-secondary) hover:text-(--color-primary) whitespace-nowrap shrink-0 hover:cursor-pointer"
            >
              History
            </button>
          </div>
        )}
        <ObsessionsModal
          open={obsessionsOpen}
          setOpen={setObsessionsOpen}
          username={username}
          readOnly
        />
        <div className="flex flex-col lg:flex-row gap-10 md:gap-20">
          <AllTimeStats username={username} />
          <ActivityGrid username={username} />
        </div>
        {publicPlaylists.length > 0 && (
          <div className="w-full max-w-4xl flex flex-col gap-3">
            <h3 className="header-font text-sm uppercase tracking-wider text-(--color-fg-secondary) flex items-center gap-1.5">
              <ListMusic size={14} className="text-(--color-primary)" />
              Public Playlists
            </h3>
            <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3">
              {publicPlaylists.map((pl) => (
                <Link
                  key={pl.id}
                  to={`/playlist/${pl.id}`}
                  className="card px-3.5 py-2.5 flex items-center gap-3 hover:border-(--color-primary) transition-colors"
                >
                  {pl.image?.small ? (
                    <img
                      src={pl.image.small}
                      alt={pl.title}
                      className="w-10 h-10 rounded-(--border-radius) object-cover shrink-0"
                    />
                  ) : (
                    <div className="w-10 h-10 rounded-(--border-radius) bg-(--color-bg-tertiary) flex items-center justify-center shrink-0">
                      <ListMusic size={16} className="text-(--color-fg-secondary)" />
                    </div>
                  )}
                  <div className="flex flex-col min-w-0">
                    <span className="text-sm font-medium truncate">{pl.title}</span>
                    <span className="text-xs text-(--color-fg-secondary)">
                      {pl.track_count} {pl.track_count === 1 ? "track" : "tracks"}
                    </span>
                  </div>
                </Link>
              ))}
            </div>
          </div>
        )}
        <PeriodSelector setter={setPeriod} current={period} />
        <div className="container justify-center flex flex-wrap gap-10">
          <TopArtistsCard period={period} username={username} />
          <TopAlbumsCard period={period} username={username} />
          <TopTracks
            period={period}
            limit={10}
            username={username}
            className="min-w-[350px] w-full max-w-[750px] 2xl:max-w-[450px]"
          />
          <LastPlayed
            showNowPlaying={true}
            limit={28}
            username={username}
            readOnly
          />
        </div>
      </div>
    </main>
  );
}
