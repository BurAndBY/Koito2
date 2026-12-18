import ChartLayout from "./ChartLayout";
import { Link, useLoaderData, type LoaderFunctionArgs } from "react-router";
import { deleteListen, type Listen, type PaginatedResponse } from "api/api";
import { timeSince } from "~/utils/utils";
import ArtistLinks from "~/components/ArtistLinks";
import { useState } from "react";
import { useAppContext } from "~/providers/AppProvider";
import ListensTable from "~/components/ListensTable";

export async function clientLoader({ request }: LoaderFunctionArgs) {
  const url = new URL(request.url);
  const page = url.searchParams.get("page") || "1";
  url.searchParams.set("page", page);

  const res = await fetch(
    `/apis/web/v1/listens?${url.searchParams.toString()}`,
  );
  if (!res.ok) {
    throw new Response("Failed to load top tracks", { status: 500 });
  }

  const listens: PaginatedResponse<Listen> = await res.json();
  return { listens };
}

export default function Listens() {
  const { listens: initialData } = useLoaderData<{
    listens: PaginatedResponse<Listen>;
  }>();

  const [items, setItems] = useState<Listen[] | null>(null);
  const { user } = useAppContext();

  const handleDelete = async (listen: Listen) => {
    if (!initialData) return;
    try {
      const res = await deleteListen(listen);
      if (res.ok || (res.status >= 200 && res.status < 300)) {
        setItems((prev) =>
          (prev ?? initialData.items).filter((i) => i.time !== listen.time),
        );
      } else {
        console.error("Failed to delete listen:", res.status);
      }
    } catch (err) {
      console.error("Error deleting listen:", err);
    }
  };

  const listens = items ?? initialData.items;

  return (
    <ChartLayout
      title="Last Played"
      initialData={initialData}
      endpoint="listens"
      render={({ data }) => (
        <div className="card px-4 py-1 text-sm md:text-[15px] w-full [&_table]:mt-0">
          <ListensTable listens={data.items} onDelete={handleDelete} />
        </div>
      )}
    />
  );
}
