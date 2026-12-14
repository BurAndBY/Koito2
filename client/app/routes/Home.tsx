import type { Route } from "./+types/Home";
import TopTracks from "~/components/TopTracks";
import LastPlayed from "~/components/LastPlayed";
import ActivityGrid from "~/components/ActivityGrid";
import TopArtistsCard from "~/components/TopArtistsCard";
import AllTimeStats from "~/components/AllTimeStats";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { getObsessions } from "api/api";
import { Disc3, Flame } from "lucide-react";
import PeriodSelector from "~/components/PeriodSelector";
import { useAppContext } from "~/providers/AppProvider";
import TopAlbumsCard from "~/components/TopAlbumsCard";
import PinnedItemGrid from "~/components/PinnedItemGrid";
import AccountBanner from "~/components/AccountBanner";
import ObsessionsModal from "~/components/modals/ObsessionsModal";

export function meta({}: Route.MetaArgs) {
  return [{ title: "Koito" }, { name: "description", content: "Koito" }];
}

export default function Home() {
  const [period, setPeriod] = useState("week");
  const [obsessionsOpen, setObsessionsOpen] = useState(false);

  const { homeItems } = useAppContext();

  const { data: obsessionsData } = useQuery({
    queryKey: ["obsessions", "me"],
    queryFn: () => getObsessions(),
  });
  const currentObsession = obsessionsData?.current || null;

  const gradientClasses =
    "bg-linear-to-b to-(--color-bg) from-(--color-bg-secondary) to-60%";

  return (
    <main className="flex flex-col grow w-full pb-4">
      <AccountBanner />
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
        <ObsessionsModal open={obsessionsOpen} setOpen={setObsessionsOpen} />
        <div className="flex flex-col lg:flex-row gap-10 md:gap-20">
          <AllTimeStats />
          <ActivityGrid configurable />
        </div>
        <PeriodSelector setter={setPeriod} current={period} />
        <div className="container justify-center flex flex-wrap gap-10">
          {/*<PinnedItemGrid />*/}
          <TopArtistsCard period={period} />
          <TopAlbumsCard period={period} />
          <TopTracks
            period={period}
            limit={10}
            className="min-w-[350px] w-full max-w-[750px] 2xl:max-w-[450px]"
          />
          <LastPlayed showNowPlaying={true} limit={28} showSeeMore />
        </div>
      </div>
    </main>
  );
}
