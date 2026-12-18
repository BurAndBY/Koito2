import { useFetcher, useLocation, useNavigate } from "react-router";
import { useEffect, useState } from "react";
import { average } from "color.js";
import { type PaginatedResponse } from "api/api";
import PeriodSelector from "~/components/PeriodSelector";
import { useAppContext } from "~/providers/AppProvider";
import { ChevronLeft, ChevronRight } from "lucide-react";

interface ChartLayoutProps<T> {
  title: "Top Albums" | "Top Tracks" | "Top Artists" | "Last Played";
  initialData: PaginatedResponse<T>;
  endpoint: string;
  render: (opts: {
    data: PaginatedResponse<T>;
    page: number;
    onNext: () => void;
    onPrev: () => void;
  }) => React.ReactNode;
}

export default function ChartLayout<T>({
  title,
  initialData,
  endpoint,
  render,
}: ChartLayoutProps<T>) {
  const pgTitle = `${title} - Koito`;

  const fetcher = useFetcher();
  const location = useLocation();
  const navigate = useNavigate();

  const { firstActivity } = useAppContext();

  const currentParams = new URLSearchParams(location.search);
  const currentPage = parseInt(currentParams.get("page") || "1", 10);

  const data: PaginatedResponse<T> = fetcher.data?.[endpoint]
    ? fetcher.data[endpoint]
    : initialData;

  const [bgColor, setBgColor] = useState<string>("(--color-bg)");

  useEffect(() => {
    if ((data?.items?.length ?? 0) === 0) return;

    const img = (data.items[0] as any)?.item?.image;
    if (!img) return;

    average(img.small, { amount: 1 }).then((color) => {
      setBgColor(`rgba(${color[0]},${color[1]},${color[2]},0.2)`);
    });
  }, [data]);

  const period = currentParams.get("period") ?? "day";
  const year = currentParams.get("year");
  const month = currentParams.get("month");
  const week = currentParams.get("week");

  const updateParams = (params: Record<string, string | null>) => {
    const nextParams = new URLSearchParams(location.search);

    for (const key in params) {
      const val = params[key];
      if (val !== null) {
        nextParams.set(key, val);
      } else {
        nextParams.delete(key);
      }
    }

    const url = `/${endpoint}?${nextParams.toString()}`;
    navigate(url, { replace: false });
  };

  const handleSetPeriod = (p: string) => {
    updateParams({
      period: p,
      page: "1",
      year: null,
      month: null,
      week: null,
    });
  };
  const handleSetYear = (val: string) => {
    if (val == "") {
      updateParams({
        period: period,
        page: "1",
        year: null,
        month: null,
        week: null,
      });
      return;
    }
    updateParams({
      period: null,
      page: "1",
      year: val,
    });
  };
  const handleSetMonth = (val: string) => {
    updateParams({
      period: null,
      page: "1",
      year: year ?? new Date().getFullYear().toString(),
      month: val,
    });
  };
  const handleSetWeek = (val: string) => {
    updateParams({
      period: null,
      page: "1",
      year: year ?? new Date().getFullYear().toString(),
      month: null,
      week: val,
    });
  };

  useEffect(() => {
    fetcher.load(`/${endpoint}?${currentParams.toString()}`);
  }, [location.search]);

  const setPage = (nextPage: number) => {
    const nextParams = new URLSearchParams(location.search);
    nextParams.set("page", String(nextPage));
    const url = `/${endpoint}?${nextParams.toString()}`;
    fetcher.load(url);
    navigate(url, { replace: false });
  };

  const handleNextPage = () => setPage(currentPage + 1);
  const handlePrevPage = () => setPage(currentPage - 1);

  const now = new Date();

  const yearLowerLimit =
    firstActivity?.getFullYear() || now.setFullYear(now.getFullYear() - 10);

  const yearOptions = Array.from(
    {
      length: now.getFullYear() - yearLowerLimit + 1,
    },
    (_, i) => `${new Date().getFullYear() - i}`,
  );
  const monthOptions = Array.from({ length: 12 }, (_, i) => `${i + 1}`);
  const weekOptions = Array.from({ length: 53 }, (_, i) => `${i + 1}`);

  const getDateRange = (): string => {
    let from: Date;
    let to: Date;

    const currentYear = now.getFullYear();
    const currentMonth = now.getMonth(); // 0-indexed
    const currentDate = now.getDate();

    if (year && month) {
      from = new Date(parseInt(year), parseInt(month) - 1, 1);
      to = new Date(from);
      to.setMonth(from.getMonth() + 1);
      to.setDate(0);
    } else if (year && week) {
      const base = new Date(parseInt(year), 0, 1); // Jan 1 of the year
      const weekNumber = parseInt(week);
      from = new Date(base);
      from.setDate(base.getDate() + (weekNumber - 1) * 7);
      to = new Date(from);
      to.setDate(from.getDate() + 6);
    } else if (year) {
      from = new Date(parseInt(year), 0, 1);
      to = new Date(parseInt(year), 11, 31);
    } else {
      switch (period) {
        case "day":
          from = new Date(now);
          to = new Date(now);
          break;
        case "week":
          to = new Date(now);
          from = new Date(now);
          from.setDate(to.getDate() - 6);
          break;
        case "month":
          to = new Date(now);
          from = new Date(now);
          if (currentMonth === 0) {
            from = new Date(currentYear - 1, 11, currentDate);
          } else {
            from = new Date(currentYear, currentMonth - 1, currentDate);
          }
          break;
        case "year":
          to = new Date(now);
          from = new Date(currentYear - 1, currentMonth, currentDate);
          break;
        case "all_time":
          return "All Time";
        default:
          return "";
      }
    }

    const formatter = new Intl.DateTimeFormat(undefined, {
      year: "numeric",
      month: "long",
      day: "numeric",
    });

    return `${formatter.format(from)} – ${formatter.format(to)}`;
  };

  const totalPages = Math.max(
    1,
    Math.ceil((data.total_record_count || 0) / (data.items_per_page || 1)),
  );
  const selectClass =
    "px-2.5 py-1.5 text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) text-(--color-fg) outline-none focus:border-(--color-primary)";
  const pageBtnClass =
    "inline-flex items-center gap-1 px-3 py-1.5 text-xs rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) text-(--color-fg-secondary) hover:text-(--color-fg) hover:border-(--color-primary) disabled:opacity-40 disabled:hover:border-(--color-bg-tertiary) transition-colors";
  const paginationBar = (
    <div className="flex items-center justify-between gap-4 w-full">
      <span className="text-xs text-(--color-fg-secondary)">
        Page {currentPage} of {totalPages}
        {data.total_record_count > 0 ? ` · ${data.total_record_count.toLocaleString()} total` : ""}
      </span>
      <div className="flex items-center gap-2">
        <button
          type="button"
          className={pageBtnClass}
          onClick={handlePrevPage}
          disabled={currentPage <= 1}
        >
          <ChevronLeft size={14} />
          Prev
        </button>
        <button
          type="button"
          className={pageBtnClass}
          onClick={handleNextPage}
          disabled={!data.has_next_page}
        >
          Next
          <ChevronRight size={14} />
        </button>
      </div>
    </div>
  );

  return (
    <div
      className="w-full min-h-screen"
      style={{
        background: `linear-gradient(to bottom, ${bgColor}, transparent 600px)`,
      }}
    >
      <title>{pgTitle}</title>
      <meta property="og:title" content={pgTitle} />
      <meta name="description" content={pgTitle} />
      <div className="w-full max-w-5xl mx-auto px-4 sm:px-10 py-8 sm:py-12 flex flex-col gap-5">
        <div>
          <h1 className="header-font text-3xl sm:text-4xl font-bold">{title}</h1>
          <p className="mt-1 text-sm text-(--color-fg-secondary)">{getDateRange()}</p>
        </div>
        <div className="flex flex-col items-start lg:flex-row lg:items-center justify-between gap-3 border-b border-(--color-bg-tertiary) pb-4">
          <PeriodSelector
            current={period}
            setter={handleSetPeriod}
            disableCache
          />
          <div className="flex flex-wrap gap-2">
            <select
              value={year ?? ""}
              onChange={(e) => handleSetYear(e.target.value)}
              className={selectClass}
            >
              <option value="">Year</option>
              {yearOptions.map((y) => (
                <option key={y} value={y}>
                  {y}
                </option>
              ))}
            </select>
            <select
              value={month ?? ""}
              onChange={(e) => handleSetMonth(e.target.value)}
              className={selectClass}
            >
              <option value="">Month</option>
              {monthOptions.map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </select>
            <select
              value={week ?? ""}
              onChange={(e) => handleSetWeek(e.target.value)}
              className={selectClass}
            >
              <option value="">Week</option>
              {weekOptions.map((w) => (
                <option key={w} value={w}>
                  {w}
                </option>
              ))}
            </select>
          </div>
        </div>
        {paginationBar}
        <div className="w-full">
          {render({
            data,
            page: currentPage,
            onNext: handleNextPage,
            onPrev: handlePrevPage,
          })}
        </div>
        {paginationBar}
      </div>
    </div>
  );
}
