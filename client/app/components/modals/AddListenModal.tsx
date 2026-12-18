import { useMemo, useState } from "react";
import { Modal } from "./Modal";
import { submitListen } from "api/api";
import { useNavigate } from "react-router";
import {
  Calendar,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  Clock,
} from "lucide-react";

interface Props {
  open: boolean;
  setOpen: Function;
  trackid: number;
}

const WEEKDAYS = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];
const MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

export default function AddListenModal({ open, setOpen, trackid }: Props) {
  const [ts, setTS] = useState<Date>(() => new Date());
  const [viewMonth, setViewMonth] = useState<Date>(
    () => new Date(ts.getFullYear(), ts.getMonth(), 1),
  );
  const [pickerMode, setPickerMode] = useState<"days" | "months" | "years">(
    "days",
  );
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const navigate = useNavigate();

  const close = () => setOpen(false);

  const submit = () => {
    setLoading(true);
    setError("");
    submitListen(trackid.toString(), ts).then((r) => {
      if (r.ok) {
        setLoading(false);
        navigate(0);
      } else {
        r.json().then((j) => setError(j.error || "Failed to add listen"));
        setLoading(false);
      }
    });
  };

  const monthName = viewMonth.toLocaleString(undefined, { month: "long" });
  const viewYear = viewMonth.getFullYear();

  const daysGrid = useMemo(() => {
    const firstDay = new Date(viewYear, viewMonth.getMonth(), 1).getDay();
    const daysInMonth = new Date(viewYear, viewMonth.getMonth() + 1, 0).getDate();
    const cells: (number | null)[] = [];
    for (let i = 0; i < firstDay; i++) cells.push(null);
    for (let d = 1; d <= daysInMonth; d++) cells.push(d);
    return cells;
  }, [viewMonth, viewYear]);

  const yearsList = useMemo(() => {
    const start = Math.floor(viewYear / 12) * 12;
    return Array.from({ length: 12 }, (_, i) => start + i);
  }, [viewYear]);

  const selectDay = (day: number) => {
    const next = new Date(ts);
    next.setFullYear(viewYear, viewMonth.getMonth(), day);
    setTS(next);
  };

  const updateTime = (hours: number, minutes: number) => {
    const h = ((hours % 24) + 24) % 24;
    const m = ((minutes % 60) + 60) % 60;
    const next = new Date(ts);
    next.setHours(h, m, 0, 0);
    setTS(next);
  };

  const setNow = () => {
    const now = new Date();
    setTS(now);
    setViewMonth(new Date(now.getFullYear(), now.getMonth(), 1));
    setPickerMode("days");
  };

  const isSelectedDay = (day: number) =>
    ts.getFullYear() === viewYear &&
    ts.getMonth() === viewMonth.getMonth() &&
    ts.getDate() === day;

  const spinBtnClass =
    "p-0.5 text-(--color-fg-tertiary) hover:text-(--color-fg) transition-colors hover:cursor-pointer leading-none";
  const numInputClass =
    "w-11 py-1 text-center text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) text-(--color-fg) outline-none focus:border-(--color-primary) [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none";

  return (
    <Modal isOpen={open} onClose={close} maxW={360}>
      <div className="flex flex-col gap-3.5 w-full">
        <div className="flex items-center gap-2 pr-6">
          <Calendar size={17} className="text-(--color-primary) shrink-0" />
          <h3 className="header-font text-base font-semibold leading-none m-0">
            Add Listen
          </h3>
        </div>

        <div className="p-3 rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary) flex flex-col gap-2.5">
          <div className="flex items-center justify-between">
            <button
              type="button"
              onClick={() => {
                if (pickerMode === "years") {
                  setViewMonth(new Date(viewYear - 12, viewMonth.getMonth(), 1));
                } else {
                  setViewMonth(new Date(viewYear, viewMonth.getMonth() - 1, 1));
                }
              }}
              className="p-1 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary)/50 hover:cursor-pointer"
              aria-label="Previous"
            >
              <ChevronLeft size={16} />
            </button>
            <div className="flex items-center gap-1.5 text-sm font-medium">
              <button
                type="button"
                onClick={() =>
                  setPickerMode(pickerMode === "months" ? "days" : "months")
                }
                className="px-1.5 py-0.5 rounded-(--border-radius) hover:bg-(--color-bg-tertiary)/60 hover:text-(--color-primary) transition-colors hover:cursor-pointer"
              >
                {monthName}
              </button>
              <button
                type="button"
                onClick={() =>
                  setPickerMode(pickerMode === "years" ? "days" : "years")
                }
                className="px-1.5 py-0.5 rounded-(--border-radius) hover:bg-(--color-bg-tertiary)/60 hover:text-(--color-primary) transition-colors hover:cursor-pointer"
              >
                {viewYear}
              </button>
            </div>
            <button
              type="button"
              onClick={() => {
                if (pickerMode === "years") {
                  setViewMonth(new Date(viewYear + 12, viewMonth.getMonth(), 1));
                } else {
                  setViewMonth(new Date(viewYear, viewMonth.getMonth() + 1, 1));
                }
              }}
              className="p-1 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary)/50 hover:cursor-pointer"
              aria-label="Next"
            >
              <ChevronRight size={16} />
            </button>
          </div>

          {pickerMode === "months" && (
            <div className="grid grid-cols-3 gap-1.5 py-2 text-xs">
              {MONTHS.map((m, idx) => (
                <button
                  key={m}
                  type="button"
                  onClick={() => {
                    setViewMonth(new Date(viewYear, idx, 1));
                    setPickerMode("days");
                  }}
                  className={`py-2 rounded-(--border-radius) transition-colors hover:cursor-pointer ${
                    viewMonth.getMonth() === idx
                      ? "bg-(--color-primary) text-(--color-bg) font-semibold"
                      : "hover:bg-(--color-bg-tertiary)/60"
                  }`}
                >
                  {m}
                </button>
              ))}
            </div>
          )}

          {pickerMode === "years" && (
            <div className="grid grid-cols-3 gap-1.5 py-2 text-xs">
              {yearsList.map((y) => (
                <button
                  key={y}
                  type="button"
                  onClick={() => {
                    setViewMonth(new Date(y, viewMonth.getMonth(), 1));
                    setPickerMode("days");
                  }}
                  className={`py-2 rounded-(--border-radius) transition-colors hover:cursor-pointer ${
                    viewYear === y
                      ? "bg-(--color-primary) text-(--color-bg) font-semibold"
                      : "hover:bg-(--color-bg-tertiary)/60"
                  }`}
                >
                  {y}
                </button>
              ))}
            </div>
          )}

          {pickerMode === "days" && (
            <>
              <div className="grid grid-cols-7 gap-1 text-center text-[11px] text-(--color-fg-tertiary)">
                {WEEKDAYS.map((w) => (
                  <div key={w} className="py-1">
                    {w}
                  </div>
                ))}
              </div>
              <div className="grid grid-cols-7 gap-1 text-center text-xs">
                {daysGrid.map((day, idx) =>
                  day === null ? (
                    <div key={`empty-${idx}`} />
                  ) : (
                    <button
                      key={day}
                      type="button"
                      onClick={() => selectDay(day)}
                      className={`py-1.5 rounded-(--border-radius) transition-colors hover:cursor-pointer ${
                        isSelectedDay(day)
                          ? "bg-(--color-primary) text-(--color-bg) font-semibold"
                          : "text-(--color-fg) hover:bg-(--color-bg-tertiary)/60"
                      }`}
                    >
                      {day}
                    </button>
                  ),
                )}
              </div>
            </>
          )}

          <div className="flex items-center justify-between gap-2 pt-2 border-t border-(--color-bg-tertiary)">
            <span className="inline-flex items-center gap-1.5 text-xs text-(--color-fg-secondary)">
              <Clock size={13} className="text-(--color-primary)" />
              Time
            </span>
            <div className="flex items-center gap-1.5">
              <div className="flex flex-col items-center">
                <button
                  type="button"
                  aria-label="Increment hour"
                  onClick={() => updateTime(ts.getHours() + 1, ts.getMinutes())}
                  className={spinBtnClass}
                >
                  <ChevronUp size={12} />
                </button>
                <input
                  type="number"
                  min={0}
                  max={23}
                  value={String(ts.getHours()).padStart(2, "0")}
                  onChange={(e) => {
                    const v = parseInt(e.target.value, 10);
                    if (!Number.isNaN(v)) updateTime(v, ts.getMinutes());
                  }}
                  className={numInputClass}
                  aria-label="Hour"
                />
                <button
                  type="button"
                  aria-label="Decrement hour"
                  onClick={() => updateTime(ts.getHours() - 1, ts.getMinutes())}
                  className={spinBtnClass}
                >
                  <ChevronDown size={12} />
                </button>
              </div>
              <span className="text-(--color-fg-secondary) font-medium">:</span>
              <div className="flex flex-col items-center">
                <button
                  type="button"
                  aria-label="Increment minute"
                  onClick={() => updateTime(ts.getHours(), ts.getMinutes() + 1)}
                  className={spinBtnClass}
                >
                  <ChevronUp size={12} />
                </button>
                <input
                  type="number"
                  min={0}
                  max={59}
                  value={String(ts.getMinutes()).padStart(2, "0")}
                  onChange={(e) => {
                    const v = parseInt(e.target.value, 10);
                    if (!Number.isNaN(v)) updateTime(ts.getHours(), v);
                  }}
                  className={numInputClass}
                  aria-label="Minute"
                />
                <button
                  type="button"
                  aria-label="Decrement minute"
                  onClick={() => updateTime(ts.getHours(), ts.getMinutes() - 1)}
                  className={spinBtnClass}
                >
                  <ChevronDown size={12} />
                </button>
              </div>
            </div>
          </div>
        </div>

        {error && <p className="text-xs text-(--color-error)">{error}</p>}

        <div className="flex items-center justify-between gap-2">
          <button
            type="button"
            onClick={setNow}
            className="px-3 py-1.5 text-xs rounded-(--border-radius) border border-(--color-bg-tertiary) text-(--color-primary) hover:border-(--color-primary) transition-colors hover:cursor-pointer"
          >
            Now
          </button>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={close}
              className="px-3.5 py-1.5 text-xs rounded-(--border-radius) border border-(--color-bg-tertiary) hover:cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="button"
              disabled={loading}
              onClick={submit}
              className="px-4 py-1.5 text-xs font-medium rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) disabled:opacity-50 hover:cursor-pointer"
            >
              {loading ? "Submitting..." : "Submit"}
            </button>
          </div>
        </div>
      </div>
    </Modal>
  );
}
