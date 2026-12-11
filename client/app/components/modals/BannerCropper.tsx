import { useEffect, useRef, useState } from "react";
import { Check, X } from "lucide-react";

export interface CropResult {
  blob?: Blob;
  previewUrl: string;
  posX: number;
  posY: number;
  zoom: number;
}

interface Props {
  imageSrc: string;
  aspect?: number; // width / height, default 4 (wide banner)
  onCancel: () => void;
  onApply: (result: CropResult) => void;
}

type DragMode = "move" | "nw" | "ne" | "sw" | "se" | null;

// Coordinates stored as percentages (0..100) relative to the displayed image dimensions
interface CropBox {
  x: number;
  y: number;
  w: number;
  h: number;
}

export default function BannerCropper({
  imageSrc,
  aspect = 4,
  onCancel,
  onApply,
}: Props) {
  const imgRef = useRef<HTMLImageElement>(null);
  const [imgSize, setImgSize] = useState<{ w: number; h: number } | null>(null);
  const [box, setBox] = useState<CropBox>({ x: 5, y: 20, w: 90, h: 60 });
  const [dragMode, setDragMode] = useState<DragMode>(null);
  const [applying, setApplying] = useState(false);

  const dragStartRef = useRef<{
    clientX: number;
    clientY: number;
    startBox: CropBox;
  } | null>(null);

  const initCropBox = (natW: number, natH: number) => {
    if (!natW || !natH) return;
    const imgAspect = natW / natH;
    // Fit the largest crop box with the target aspect ratio centered inside the image
    let w = 90;
    let h = (w * imgAspect) / aspect;
    if (h > 88) {
      h = 88;
      w = (h * aspect) / imgAspect;
    }
    w = Math.min(100, Math.max(15, w));
    h = Math.min(100, Math.max(15, h));
    setBox({
      x: (100 - w) / 2,
      y: (100 - h) / 2,
      w,
      h,
    });
  };

  useEffect(() => {
    setImgSize(null);
  }, [imageSrc]);

  const handleImageLoad = () => {
    const img = imgRef.current;
    if (!img) return;
    setImgSize({ w: img.naturalWidth, h: img.naturalHeight });
    initCropBox(img.naturalWidth, img.naturalHeight);
  };

  const startDrag = (mode: DragMode, e: React.PointerEvent) => {
    e.preventDefault();
    e.stopPropagation();
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    setDragMode(mode);
    dragStartRef.current = {
      clientX: e.clientX,
      clientY: e.clientY,
      startBox: { ...box },
    };
  };

  const handlePointerMove = (e: React.PointerEvent) => {
    if (!dragMode || !dragStartRef.current || !imgRef.current || !imgSize) return;
    e.preventDefault();
    const rect = imgRef.current.getBoundingClientRect();
    if (!rect.width || !rect.height) return;

    const dxPct = ((e.clientX - dragStartRef.current.clientX) / rect.width) * 100;
    const dyPct = ((e.clientY - dragStartRef.current.clientY) / rect.height) * 100;
    const s = dragStartRef.current.startBox;
    const imgAspect = imgSize.w / imgSize.h;
    const minW = 18;

    if (dragMode === "move") {
      const nx = Math.max(0, Math.min(100 - s.w, s.x + dxPct));
      const ny = Math.max(0, Math.min(100 - s.h, s.y + dyPct));
      setBox({ ...s, x: nx, y: ny });
      return;
    }

    // Aspect-locked corner resizing
    const heightForWidth = (wPct: number) => (wPct * imgAspect) / aspect;

    let nx = s.x;
    let ny = s.y;
    let nw = s.w;
    let nh = s.h;

    if (dragMode === "se") {
      const maxW = Math.min(100 - s.x, ((100 - s.y) * aspect) / imgAspect);
      nw = Math.max(minW, Math.min(maxW, s.w + dxPct));
      nh = heightForWidth(nw);
    } else if (dragMode === "sw") {
      const anchorRight = s.x + s.w;
      const maxW = Math.min(anchorRight, ((100 - s.y) * aspect) / imgAspect);
      nw = Math.max(minW, Math.min(maxW, s.w - dxPct));
      nh = heightForWidth(nw);
      nx = anchorRight - nw;
    } else if (dragMode === "ne") {
      const anchorBottom = s.y + s.h;
      const maxW = Math.min(100 - s.x, (anchorBottom * aspect) / imgAspect);
      nw = Math.max(minW, Math.min(maxW, s.w + dxPct));
      nh = heightForWidth(nw);
      ny = anchorBottom - nh;
    } else if (dragMode === "nw") {
      const anchorRight = s.x + s.w;
      const anchorBottom = s.y + s.h;
      const maxW = Math.min(anchorRight, (anchorBottom * aspect) / imgAspect);
      nw = Math.max(minW, Math.min(maxW, s.w - dxPct));
      nh = heightForWidth(nw);
      nx = anchorRight - nw;
      ny = anchorBottom - nh;
    }

    setBox({ x: nx, y: ny, w: nw, h: nh });
  };

  const endDrag = () => {
    setDragMode(null);
    dragStartRef.current = null;
  };

  const handleApply = async () => {
    const img = imgRef.current;
    if (!img || !imgSize) return;
    setApplying(true);

    const centerX = Math.max(0, Math.min(100, box.x + box.w / 2));
    const centerY = Math.max(0, Math.min(100, box.y + box.h / 2));
    const zoom = Math.max(100, Math.min(300, Math.round((100 / box.w) * 100)));

    try {
      const sx = (box.x / 100) * imgSize.w;
      const sy = (box.y / 100) * imgSize.h;
      const sw = (box.w / 100) * imgSize.w;
      const sh = (box.h / 100) * imgSize.h;

      const outW = Math.min(1600, Math.max(800, Math.round(sw)));
      const outH = Math.max(200, Math.round(outW / aspect));

      const canvas = document.createElement("canvas");
      canvas.width = outW;
      canvas.height = outH;
      const ctx = canvas.getContext("2d");
      if (!ctx) throw new Error("Canvas context unavailable");

      ctx.drawImage(img, sx, sy, sw, sh, 0, 0, outW, outH);

      const blob = await new Promise<Blob | null>((resolve) =>
        canvas.toBlob((b) => resolve(b), "image/jpeg", 0.92),
      );
      if (!blob) throw new Error("Failed to export cropped image");

      const previewUrl = URL.createObjectURL(blob);
      onApply({
        blob,
        previewUrl,
        posX: 50,
        posY: 50,
        zoom: 100,
      });
    } catch {
      // Fallback for cross-origin URLs without CORS headers: preserve framing via pos/zoom
      onApply({
        previewUrl: imageSrc,
        posX: Math.round(centerX * 10) / 10,
        posY: Math.round(centerY * 10) / 10,
        zoom,
      });
    } finally {
      setApplying(false);
    }
  };

  return (
    <div className="flex flex-col gap-4 select-none">
      <div>
        <h3 className="header-font text-lg font-semibold tracking-wide">
          Crop Banner
        </h3>
        <p className="text-xs text-(--color-fg-tertiary)">
          Drag the frame to move or pull the corners to resize
        </p>
      </div>

      {/* Full Image with Darkened Scrim & Rule-of-Thirds Crop Frame */}
      <div className="flex items-center justify-center bg-black/70 rounded-(--border-radius) p-4 border border-(--color-bg-tertiary) overflow-hidden">
        <div
          className="relative inline-block max-w-full leading-none"
          onPointerMove={handlePointerMove}
          onPointerUp={endDrag}
          onPointerCancel={endDrag}
        >
          <img
            ref={imgRef}
            src={imageSrc}
            crossOrigin={imageSrc.startsWith("http") ? "anonymous" : undefined}
            onLoad={handleImageLoad}
            alt="Crop source"
            draggable={false}
            className="block max-h-[52vh] max-w-full w-auto h-auto pointer-events-none"
          />

          {imgSize && (
            <div
              onPointerDown={(e) => startDrag("move", e)}
              style={{
                left: `${box.x}%`,
                top: `${box.y}%`,
                width: `${box.w}%`,
                height: `${box.h}%`,
                boxShadow: "0 0 0 9999px rgba(0, 0, 0, 0.65)",
              }}
              className="absolute border border-white/85 cursor-move touch-none"
            >
              {/* Rule of thirds 3x3 grid */}
              <div className="absolute inset-0 pointer-events-none">
                <div className="absolute top-0 bottom-0 left-1/3 w-px bg-white/45" />
                <div className="absolute top-0 bottom-0 left-2/3 w-px bg-white/45" />
                <div className="absolute left-0 right-0 top-1/3 h-px bg-white/45" />
                <div className="absolute left-0 right-0 top-2/3 h-px bg-white/45" />
              </div>

              {/* 4 White L-shaped Corner Handles */}
              <div
                role="button"
                tabIndex={0}
                aria-label="Resize top-left"
                onPointerDown={(e) => startDrag("nw", e)}
                className="absolute -top-2 -left-2 z-20 w-7 h-7 cursor-nwse-resize touch-none"
              >
                <span className="pointer-events-none absolute top-1.5 left-1.5 w-4 h-[3px] bg-white rounded-full shadow" />
                <span className="pointer-events-none absolute top-1.5 left-1.5 h-4 w-[3px] bg-white rounded-full shadow" />
              </div>

              <div
                role="button"
                tabIndex={0}
                aria-label="Resize top-right"
                onPointerDown={(e) => startDrag("ne", e)}
                className="absolute -top-2 -right-2 z-20 w-7 h-7 cursor-nesw-resize touch-none"
              >
                <span className="pointer-events-none absolute top-1.5 right-1.5 w-4 h-[3px] bg-white rounded-full shadow" />
                <span className="pointer-events-none absolute top-1.5 right-1.5 h-4 w-[3px] bg-white rounded-full shadow" />
              </div>

              <div
                role="button"
                tabIndex={0}
                aria-label="Resize bottom-left"
                onPointerDown={(e) => startDrag("sw", e)}
                className="absolute -bottom-2 -left-2 z-20 w-7 h-7 cursor-nesw-resize touch-none"
              >
                <span className="pointer-events-none absolute bottom-1.5 left-1.5 w-4 h-[3px] bg-white rounded-full shadow" />
                <span className="pointer-events-none absolute bottom-1.5 left-1.5 h-4 w-[3px] bg-white rounded-full shadow" />
              </div>

              <div
                role="button"
                tabIndex={0}
                aria-label="Resize bottom-right"
                onPointerDown={(e) => startDrag("se", e)}
                className="absolute -bottom-2 -right-2 z-20 w-7 h-7 cursor-nwse-resize touch-none"
              >
                <span className="pointer-events-none absolute bottom-1.5 right-1.5 w-4 h-[3px] bg-white rounded-full shadow" />
                <span className="pointer-events-none absolute bottom-1.5 right-1.5 h-4 w-[3px] bg-white rounded-full shadow" />
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Footer */}
      <div className="flex items-center justify-end gap-2 pt-2 border-t border-(--color-bg-tertiary)">
        <button
          type="button"
          onClick={onCancel}
          className="inline-flex items-center gap-1.5 px-3.5 py-1.5 text-sm rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary) transition-colors hover:cursor-pointer"
        >
          <X size={14} />
          Cancel
        </button>
        <button
          type="button"
          disabled={applying || !imgSize}
          onClick={handleApply}
          className="inline-flex items-center gap-1.5 px-4 py-1.5 text-sm font-medium rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) hover:opacity-90 disabled:opacity-50 transition-opacity hover:cursor-pointer"
        >
          <Check size={14} />
          {applying ? "Cropping..." : "Apply Crop"}
        </button>
      </div>
    </div>
  );
}
