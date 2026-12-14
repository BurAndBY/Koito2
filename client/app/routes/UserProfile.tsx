import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link, useParams } from "react-router";
import { getAccount } from "api/api";
import AccountBanner from "~/components/AccountBanner";
import AllTimeStats from "~/components/AllTimeStats";
import ActivityGrid from "~/components/ActivityGrid";
import PeriodSelector from "~/components/PeriodSelector";
import TopArtistsCard from "~/components/TopArtistsCard";
import TopAlbumsCard from "~/components/TopAlbumsCard";
import TopTracks from "~/components/TopTracks";
import LastPlayed from "~/components/LastPlayed";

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
        <div className="flex flex-col lg:flex-row gap-10 md:gap-20">
          <AllTimeStats username={username} />
          <ActivityGrid username={username} />
        </div>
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
