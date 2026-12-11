import { useEffect, useRef, useState } from "react";
import { Modal } from "./Modal";
import { AsyncButton } from "../AsyncButton";
import { useAppContext } from "~/providers/AppProvider";
import {
  deleteAvatar,
  deleteBanner,
  updateUserProfile,
  uploadAvatar,
  uploadBanner,
} from "api/api";
import {
  Camera,
  Crop,
  ImageIcon,
  Link2,
  Trash2,
  Upload,
  X,
} from "lucide-react";
import BannerCropper, { type CropResult } from "./BannerCropper";

interface Props {
  open: boolean;
  setOpen: (open: boolean) => void;
}

type PendingImage =
  | { kind: "none" }
  | { kind: "remove" }
  | { kind: "file"; file: File | Blob; previewUrl: string }
  | { kind: "url"; url: string };

export default function AccountProfileModal({ open, setOpen }: Props) {
  const { user, account, refreshAccount } = useAppContext();
  const profile = user || account;

  const [displayName, setDisplayName] = useState("");
  const [bio, setBio] = useState("");
  const [posX, setPosX] = useState(50);
  const [posY, setPosY] = useState(50);
  const [zoom, setZoom] = useState(100);

  // Staged changes — NOTHING is persisted until "Save Changes" is clicked!
  const [pendingAvatar, setPendingAvatar] = useState<PendingImage>({
    kind: "none",
  });
  const [pendingBanner, setPendingBanner] = useState<PendingImage>({
    kind: "none",
  });

  // Sub-views / popovers (no ugly extra strips below the preview!)
  const [cropSource, setCropSource] = useState<string | null>(null);
  const [urlPrompt, setUrlPrompt] = useState<"none" | "banner" | "avatar">(
    "none",
  );
  const [urlInput, setUrlInput] = useState("");
  const [avatarMenuOpen, setAvatarMenuOpen] = useState(false);

  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const avatarInputRef = useRef<HTMLInputElement>(null);
  const bannerInputRef = useRef<HTMLInputElement>(null);

  const resetDraft = () => {
    if (pendingAvatar.kind === "file") {
      URL.revokeObjectURL(pendingAvatar.previewUrl);
    }
    if (pendingBanner.kind === "file") {
      URL.revokeObjectURL(pendingBanner.previewUrl);
    }
    if (cropSource && cropSource.startsWith("blob:")) {
      URL.revokeObjectURL(cropSource);
    }
    setPendingAvatar({ kind: "none" });
    setPendingBanner({ kind: "none" });
    setCropSource(null);
    setUrlPrompt("none");
    setUrlInput("");
    setAvatarMenuOpen(false);
    setError("");
  };

  useEffect(() => {
    if (open && profile) {
      setDisplayName(profile.display_name || "");
      setBio(profile.bio || "");
      setPosX(profile.banner_pos_x ?? 50);
      setPosY(profile.banner_pos_y ?? 50);
      setZoom(profile.banner_zoom ?? 100);
      setPendingAvatar({ kind: "none" });
      setPendingBanner({ kind: "none" });
      setCropSource(null);
      setUrlPrompt("none");
      setUrlInput("");
      setAvatarMenuOpen(false);
      setError("");
    }
  }, [open, profile?.id]);

  const handleClose = () => {
    resetDraft();
    setOpen(false);
  };

  // Resolved preview URLs (staged draft takes priority over saved profile)
  const effectiveAvatar =
    pendingAvatar.kind === "remove"
      ? ""
      : pendingAvatar.kind === "file"
        ? pendingAvatar.previewUrl
        : pendingAvatar.kind === "url"
          ? pendingAvatar.url
          : profile?.avatar?.medium || "";

  const effectiveBanner =
    pendingBanner.kind === "remove"
      ? ""
      : pendingBanner.kind === "file"
        ? pendingBanner.previewUrl
        : pendingBanner.kind === "url"
          ? pendingBanner.url
          : profile?.banner || "";

  const previewName = displayName.trim() || profile?.username || "Koito";
  const initial = previewName.charAt(0).toUpperCase();

  const handleBannerFileSelected = (file: File) => {
    const url = URL.createObjectURL(file);
    setCropSource(url);
  };

  const handleAvatarFileSelected = (file: File) => {
    if (pendingAvatar.kind === "file") {
      URL.revokeObjectURL(pendingAvatar.previewUrl);
    }
    const url = URL.createObjectURL(file);
    setPendingAvatar({ kind: "file", file, previewUrl: url });
    setAvatarMenuOpen(false);
  };

  const handleUrlPromptSubmit = () => {
    const trimmed = urlInput.trim();
    if (!trimmed) return;
    if (urlPrompt === "banner") {
      setUrlPrompt("none");
      setUrlInput("");
      setCropSource(trimmed);
    } else if (urlPrompt === "avatar") {
      if (pendingAvatar.kind === "file") {
        URL.revokeObjectURL(pendingAvatar.previewUrl);
      }
      setPendingAvatar({ kind: "url", url: trimmed });
      setUrlPrompt("none");
      setUrlInput("");
    }
  };

  const handleCropApply = (result: CropResult) => {
    if (pendingBanner.kind === "file") {
      URL.revokeObjectURL(pendingBanner.previewUrl);
    }
    if (result.blob) {
      setPendingBanner({
        kind: "file",
        file: result.blob,
        previewUrl: result.previewUrl,
      });
    } else {
      setPendingBanner({
        kind: "url",
        url: result.previewUrl,
      });
    }
    setPosX(result.posX);
    setPosY(result.posY);
    setZoom(result.zoom);
    if (cropSource && cropSource.startsWith("blob:")) {
      URL.revokeObjectURL(cropSource);
    }
    setCropSource(null);
  };

  const handleSave = async () => {
    setSaving(true);
    setError("");
    try {
      // 1. Commit staged avatar change
      if (pendingAvatar.kind === "remove") {
        const r = await deleteAvatar();
        if (!r.ok) {
          const d = await r.json().catch(() => ({}));
          throw new Error(d.error || "Failed to remove avatar");
        }
      } else if (pendingAvatar.kind === "file") {
        const form = new FormData();
        form.set("image", pendingAvatar.file, "avatar.png");
        const r = await uploadAvatar(form);
        if (!r.ok) {
          const d = await r.json().catch(() => ({}));
          throw new Error(d.error || "Failed to upload avatar");
        }
      } else if (pendingAvatar.kind === "url") {
        const form = new FormData();
        form.set("image_url", pendingAvatar.url);
        const r = await uploadAvatar(form);
        if (!r.ok) {
          const d = await r.json().catch(() => ({}));
          throw new Error(d.error || "Failed to set avatar from URL");
        }
      }

      // 2. Commit staged banner change
      if (pendingBanner.kind === "remove") {
        const r = await deleteBanner();
        if (!r.ok) {
          const d = await r.json().catch(() => ({}));
          throw new Error(d.error || "Failed to remove banner");
        }
      } else if (pendingBanner.kind === "file") {
        const form = new FormData();
        form.set("image", pendingBanner.file, "banner.jpg");
        const r = await uploadBanner(form);
        if (!r.ok) {
          const d = await r.json().catch(() => ({}));
          throw new Error(d.error || "Failed to upload banner");
        }
      } else if (pendingBanner.kind === "url") {
        const form = new FormData();
        form.set("image_url", pendingBanner.url);
        const r = await uploadBanner(form);
        if (!r.ok) {
          const d = await r.json().catch(() => ({}));
          throw new Error(d.error || "Failed to set banner from URL");
        }
      }

      // 3. Commit profile text + banner framing
      const r = await updateUserProfile({
        display_name: displayName,
        bio: bio,
        banner_pos_x: posX,
        banner_pos_y: posY,
        banner_zoom: zoom,
      });
      if (!r.ok) {
        const d = await r.json().catch(() => ({}));
        throw new Error(d.error || "Failed to update profile");
      }

      await refreshAccount();
      resetDraft();
      setOpen(false);
    } catch (e: any) {
      setError(e?.message || String(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Modal isOpen={open} onClose={handleClose} maxW={680}>
      {cropSource ? (
        <BannerCropper
          imageSrc={cropSource}
          aspect={4}
          onCancel={() => {
            if (cropSource.startsWith("blob:")) {
              URL.revokeObjectURL(cropSource);
            }
            setCropSource(null);
          }}
          onApply={handleCropApply}
        />
      ) : (
        <div
          className="flex flex-col gap-5 max-h-[85vh] overflow-y-auto"
          onClick={() => {
            if (avatarMenuOpen) setAvatarMenuOpen(false);
          }}
        >
          {/* Header */}
          <div>
            <h3 className="header-font text-lg font-semibold tracking-wide">
              Edit Profile
            </h3>
            <p className="text-xs text-(--color-fg-tertiary)">
              Changes are previewed live and only applied when you click Save
            </p>
          </div>

          {/* Hidden file inputs */}
          <input
            ref={bannerInputRef}
            type="file"
            accept="image/*"
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) handleBannerFileSelected(file);
              e.target.value = "";
            }}
          />
          <input
            ref={avatarInputRef}
            type="file"
            accept="image/*"
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) handleAvatarFileSelected(file);
              e.target.value = "";
            }}
          />

          {/* Live Banner + Avatar Preview */}
          <div className="relative h-44 sm:h-48 w-full rounded-(--border-radius) overflow-hidden bg-(--color-bg) border border-(--color-bg-tertiary) select-none">
            {effectiveBanner ? (
              <img
                src={effectiveBanner}
                alt="Banner preview"
                draggable={false}
                className="absolute inset-0 w-full h-full object-cover pointer-events-none"
                style={{
                  objectPosition: `${posX}% ${posY}%`,
                  transform: `scale(${zoom / 100})`,
                  transformOrigin: `${posX}% ${posY}%`,
                }}
              />
            ) : (
              <div
                className="absolute inset-0 flex items-center justify-center"
                style={{
                  background:
                    "radial-gradient(ellipse at 20% 0%, color-mix(in srgb, var(--color-primary) 20%, var(--color-bg-secondary)) 0%, var(--color-bg-secondary) 55%, var(--color-bg) 100%)",
                }}
              >
                <div className="flex items-center gap-2 text-xs text-(--color-fg-tertiary) opacity-80">
                  <ImageIcon size={15} />
                  <span>Upload a banner image to personalize your header</span>
                </div>
              </div>
            )}

            {/* Smooth gradient fade into theme bg */}
            <div
              className="absolute inset-0 pointer-events-none"
              style={{
                background: effectiveBanner
                  ? "linear-gradient(to bottom, color-mix(in srgb, var(--color-bg) 25%, transparent) 0%, color-mix(in srgb, var(--color-bg) 68%, transparent) 58%, var(--color-bg) 100%)"
                  : "linear-gradient(to bottom, transparent 0%, color-mix(in srgb, var(--color-bg) 60%, transparent) 70%, var(--color-bg) 100%)",
              }}
            />

            {/* Floating URL overlay right inside the banner preview (zero layout jump) */}
            {urlPrompt !== "none" && (
              <div
                className="absolute inset-0 z-30 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4"
                onClick={(e) => e.stopPropagation()}
              >
                <div className="w-full max-w-md flex flex-col gap-2.5 bg-(--color-bg-secondary) border border-(--color-bg-tertiary) rounded-(--border-radius) p-3.5 shadow-xl">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-medium uppercase tracking-wider text-(--color-fg-secondary)">
                      {urlPrompt === "banner"
                        ? "Banner Image URL"
                        : "Avatar Image URL"}
                    </span>
                    <button
                      type="button"
                      onClick={() => {
                        setUrlPrompt("none");
                        setUrlInput("");
                      }}
                      className="text-(--color-fg-secondary) hover:text-(--color-fg) hover:cursor-pointer"
                    >
                      <X size={14} />
                    </button>
                  </div>
                  <div className="flex gap-2">
                    <input
                      type="url"
                      autoFocus
                      placeholder="https://example.com/image.jpg"
                      className="flex-1 bg-(--color-bg) text-sm text-(--color-fg) rounded-(--border-radius) px-3 py-1.5 border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none"
                      value={urlInput}
                      onChange={(e) => setUrlInput(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") {
                          e.preventDefault();
                          handleUrlPromptSubmit();
                        }
                      }}
                    />
                    <button
                      type="button"
                      disabled={!urlInput.trim()}
                      onClick={handleUrlPromptSubmit}
                      className="px-3.5 py-1.5 text-xs font-medium rounded-(--border-radius) bg-(--color-primary) text-(--color-bg) hover:opacity-90 disabled:opacity-40 hover:cursor-pointer"
                    >
                      {urlPrompt === "banner" ? "Crop" : "Use"}
                    </button>
                  </div>
                </div>
              </div>
            )}

            {/* Top-right Banner Controls */}
            <div className="absolute top-3 right-3 z-20 flex items-center gap-1.5">
              <button
                type="button"
                onClick={() => bannerInputRef.current?.click()}
                title="Upload banner image"
                className="inline-flex items-center gap-1.5 px-2.5 py-1.5 text-xs font-medium rounded-(--border-radius) bg-black/60 hover:bg-black/80 text-white backdrop-blur-sm transition-colors hover:cursor-pointer"
              >
                <Upload size={12} />
                Upload
              </button>
              <button
                type="button"
                onClick={() => {
                  setUrlPrompt("banner");
                  setUrlInput("");
                }}
                title="Set banner from URL"
                className="p-1.5 rounded-(--border-radius) bg-black/60 hover:bg-black/80 text-white backdrop-blur-sm transition-colors hover:cursor-pointer"
              >
                <Link2 size={13} />
              </button>
              {effectiveBanner && (
                <>
                  <button
                    type="button"
                    onClick={() => setCropSource(effectiveBanner)}
                    title="Crop banner"
                    className="inline-flex items-center gap-1 px-2.5 py-1.5 text-xs font-medium rounded-(--border-radius) bg-black/60 hover:bg-black/80 text-white backdrop-blur-sm transition-colors hover:cursor-pointer"
                  >
                    <Crop size={12} />
                    Crop
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      if (pendingBanner.kind === "file") {
                        URL.revokeObjectURL(pendingBanner.previewUrl);
                      }
                      setPendingBanner({ kind: "remove" });
                      setPosX(50);
                      setPosY(50);
                      setZoom(100);
                    }}
                    title="Remove banner"
                    className="p-1.5 rounded-(--border-radius) bg-black/60 hover:bg-red-600/80 text-white backdrop-blur-sm transition-colors hover:cursor-pointer"
                  >
                    <Trash2 size={13} />
                  </button>
                </>
              )}
            </div>

            {/* Bottom preview row: Interactive Avatar + Live Name & Bio */}
            <div className="absolute bottom-3.5 left-4 right-4 z-10 flex items-center gap-4 pointer-events-none">
              <div
                className="relative pointer-events-auto shrink-0"
                onClick={(e) => e.stopPropagation()}
              >
                <button
                  type="button"
                  onClick={() => setAvatarMenuOpen((v) => !v)}
                  title="Change avatar"
                  className="relative w-16 h-16 sm:w-18 sm:h-18 rounded-full overflow-hidden border-2 border-(--color-bg-tertiary) hover:border-(--color-primary) bg-(--color-bg-secondary) shadow-lg flex items-center justify-center group hover:cursor-pointer transition-colors"
                >
                  {effectiveAvatar ? (
                    <img
                      src={effectiveAvatar}
                      alt="Avatar preview"
                      className="w-full h-full object-cover"
                    />
                  ) : (
                    <span className="header-font text-2xl font-bold leading-none pt-0.5 text-(--color-primary)">
                      {initial}
                    </span>
                  )}
                  <div className="absolute inset-0 bg-black/55 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
                    <Camera size={18} className="text-white" />
                  </div>
                </button>

                {/* Compact Avatar Popover Menu */}
                {avatarMenuOpen && (
                  <div className="absolute left-full bottom-0 ml-2 z-30 w-40 rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) shadow-xl p-1 flex flex-col gap-0.5">
                    <button
                      type="button"
                      onClick={() => {
                        setAvatarMenuOpen(false);
                        avatarInputRef.current?.click();
                      }}
                      className="flex items-center gap-2 px-2.5 py-1.5 text-xs rounded hover:bg-(--color-bg-tertiary) text-(--color-fg) text-left hover:cursor-pointer"
                    >
                      <Upload size={12} />
                      Upload image
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setAvatarMenuOpen(false);
                        setUrlPrompt("avatar");
                        setUrlInput("");
                      }}
                      className="flex items-center gap-2 px-2.5 py-1.5 text-xs rounded hover:bg-(--color-bg-tertiary) text-(--color-fg) text-left hover:cursor-pointer"
                    >
                      <Link2 size={12} />
                      From URL
                    </button>
                    {effectiveAvatar && (
                      <button
                        type="button"
                        onClick={() => {
                          if (pendingAvatar.kind === "file") {
                            URL.revokeObjectURL(pendingAvatar.previewUrl);
                          }
                          setPendingAvatar({ kind: "remove" });
                          setAvatarMenuOpen(false);
                        }}
                        className="flex items-center gap-2 px-2.5 py-1.5 text-xs rounded hover:bg-(--color-bg-tertiary) text-(--color-error) text-left hover:cursor-pointer"
                      >
                        <Trash2 size={12} />
                        Remove avatar
                      </button>
                    )}
                  </div>
                )}
              </div>

              <div className="flex flex-col min-w-0">
                <span className="header-font text-xl sm:text-2xl font-bold leading-tight truncate text-(--color-fg)">
                  {previewName}
                </span>
                <span className="text-xs text-(--color-fg-tertiary)">
                  @{profile?.username}
                </span>
                {bio.trim() && (
                  <span className="text-xs text-(--color-fg) mt-1 pl-2 border-l-2 border-(--color-primary)/70 truncate max-w-sm">
                    {bio.trim()}
                  </span>
                )}
              </div>
            </div>
          </div>

          {/* Profile Fields */}
          <form
            action="#"
            onSubmit={(e) => {
              e.preventDefault();
              handleSave();
            }}
            className="flex flex-col gap-4"
          >
            <div className="flex flex-col gap-1.5">
              <div className="flex items-center justify-between">
                <label className="text-xs uppercase tracking-wider text-(--color-fg-secondary)">
                  Display Name
                </label>
                <span className="text-[11px] text-(--color-fg-tertiary)">
                  {displayName.length}/64
                </span>
              </div>
              <input
                type="text"
                placeholder={profile?.username || "Display name"}
                maxLength={64}
                className="w-full fg bg rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none transition-colors"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
              />
            </div>

            <div className="flex flex-col gap-1.5">
              <div className="flex items-center justify-between">
                <label className="text-xs uppercase tracking-wider text-(--color-fg-secondary)">
                  Bio
                </label>
                <span className="text-[11px] text-(--color-fg-tertiary)">
                  {bio.length}/280
                </span>
              </div>
              <textarea
                rows={2}
                placeholder="Write a short bio or favorite lyric..."
                maxLength={280}
                className="w-full fg bg rounded-(--border-radius) px-3 py-2 text-sm border border-(--color-bg-tertiary) focus:border-(--color-primary) outline-none transition-colors resize-none"
                value={bio}
                onChange={(e) => setBio(e.target.value)}
              />
            </div>

            <div className="flex items-center justify-between pt-2 border-t border-(--color-bg-tertiary)">
              <div className="text-sm">
                {error && <span className="error">{error}</span>}
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={handleClose}
                  className="px-3.5 py-1.5 text-sm rounded-(--border-radius) text-(--color-fg-secondary) hover:text-(--color-fg) hover:bg-(--color-bg-tertiary) transition-colors hover:cursor-pointer"
                >
                  Cancel
                </button>
                <AsyncButton loading={saving} onClick={handleSave}>
                  Save Changes
                </AsyncButton>
              </div>
            </div>
          </form>
        </div>
      )}
    </Modal>
  );
}
