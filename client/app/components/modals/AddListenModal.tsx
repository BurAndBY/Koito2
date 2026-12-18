import { useMemo, useState } from "react";
import { Modal } from "./Modal";
import { submitListen } from "api/api";
import { useNavigate } from "react-router";
import { Calendar, ChevronLeft, ChevronRight, Clock } from "lucide-react";

interface Props {
  open: boolean;
  setOpen: Function;
  trackid: number;
}

const WEEKDAYS = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];

export default function AddListenModal({ open, setOpen, trackid }: Props) {
  const [ts, setTS] = useState<Date>(() => new Date());
  const [viewMonth, setViewMonth] = useState<Date>(
    () => new Date(ts.getFullYear(), ts.getMonth(), 1),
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

  const monthLabel = viewMonth.toLocaleString(undefined, {
    month: "long",
    year: "numeric",
  });

  const daysGrid = useMemo(() => {
    const year = viewMonth.getFullYear();
    const month = viewMonth.getMonth();
    const firstDay = new Date(year, month, 1).getDay();
    const daysInMonth = new Date(year, month + 1, 0).getDate();
    const cells: (number | null)[] = [];
    for (let i = 0; i < firstDay; i++) cells.push(null);
    for (let d = 1; d <= daysInMonth; d++) cells.push(d);
    return cells;
  }, [viewMonth]);

  const selectDay = (day: number) => {
    const next = new Date(ts);
    next.setFullYear(viewMonth.getFullYear(), viewMonth.getMonth(), day);
    setTS(next);
  };

  const updateTime = (hours: number, minutes: number) => {
    const next = new Date(ts);
    next.setHours(
      Math.max(0, Math.min(23, Number.isFinite(hours) ? hours : 0)),
      Math.max(0, Math.min(59, Number.isFinite(minutes) ? minutes : 0)),
      0,
      0,
    );
    setTS(next);
  };

  const setNow = () => {
    const now = new Date();
    setTS(now);
    setViewMonth(new Date(now.getFullYear(), now.getMonth(), 1));
  };

  const isSelectedDay = (day: number) =>
    ts.getFullYear() === viewMonth.getFullYear() &&
    ts.getMonth() === viewMonth.getMonth() &&
    ts.getDate() === day;

  return (
    <Modal isOpen={open} onClose={close} maxW={360}>
      <div className="flex flex-col gap-3.5 w-full">
        <div className="flex items-center justify-between">
          <h3 className="header-font text-lg font-semibold flex items-center gap-2">
            <Calendar size={18} className="text-(--color-primary)" />
            Add Listen
          </h3>
          <button
            type="button"
            onClick={setNow}
            className="text-xs text-(--color-primary) hover:underline hover:cursor-pointer"
          >
            Now
          </button>
        </div>

        <div className="p-3 rounded-(--border-radius) bg-(--color-bg) border border-(--color-bg-tertiary) flex flex-col gap-2.5">
          <div className="flex items-center justify-between">
            <button
              type="button"
              onClick={() =>
                setViewMonth(
                  new Date(viewMonth.getFullYear(), viewMonth.getMonth() - 1, 1),
                )
              }
              className="p-1 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary)/50 hover:cursor-pointer"
              aria-label="Previous month"
            >
              <ChevronLeft size={16} />
            </button>
            <span className="text-sm font-medium">{monthLabel}</span>
            <button
              type="button"
              onClick={() =>
                setViewMonth(
                  new Date(viewMonth.getFullYear(), viewMonth.getMonth() + 1, 1),
                )
              }
              className="p-1 rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary)/50 hover:cursor-pointer"
              aria-label="Next month"
            >
              <ChevronRight size={16} />
            </button>
          </div>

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

          <div className="flex items-center justify-between gap-2 pt-2 border-t border-(--color-bg-tertiary)">
            <span className="inline-flex items-center gap-1.5 text-xs text-(--color-fg-secondary)">
              <Clock size={13} className="text-(--color-primary)" />
              Time
            </span>
            <div className="flex items-center gap-1">
              <input
                type="number"
                min={0}
                max={23}
                value={String(ts.getHours()).padStart(2, "0")}
                onChange={(e) =>
                  updateTime(parseInt(e.target.value, 10), ts.getMinutes())
                }
                className="w-12 px-2 py-1 text-center text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) text-(--color-fg)"
                aria-label="Hour"
              />
              <span className="text-(--color-fg-secondary)">:</span>
              <input
                type="number"
                min={0}
                max={59}
                value={String(ts.getMinutes()).padStart(2, "0")}
                onChange={(e) =>
                  updateTime(ts.getHours(), parseInt(e.target.value, 10))
                }
                className="w-12 px-2 py-1 text-center text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) text-(--color-fg)"
                aria-label="Minute"
              />
            </div>
          </div>
        </div>

        {error && <p className="text-xs text-(--color-error)">{error}</p>}

        <div className="flex justify-end gap-2">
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
    </Modal>
  );
}
