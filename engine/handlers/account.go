package handlers

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gabehf/koito/imagecache"
	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/images"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/utils"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// GetAccountHandler returns the public profile for the requested ?user=<username>,
// or the active account (logged-in user if authenticated, otherwise the primary admin account).
func GetAccountHandler(store db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		if targetUsername := strings.TrimSpace(r.URL.Query().Get("user")); targetUsername != "" {
			target, err := store.GetUserByUsername(ctx, targetUsername)
			if err != nil {
				l.Error().Err(err).Msg("GetAccountHandler: Failed to fetch requested user")
				utils.WriteError(w, "failed to load account", http.StatusInternalServerError)
				return
			}
			if target == nil {
				utils.WriteError(w, "account not found", http.StatusNotFound)
				return
			}
			utils.WriteJSON(w, http.StatusOK, target)
			return
		}

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			if cookie, err := r.Cookie("koito_session"); err == nil {
				if sid, err := uuid.Parse(cookie.Value); err == nil {
					if sessionUser, err := store.GetUserBySession(ctx, sid); err == nil && sessionUser != nil {
						user = sessionUser
					}
				}
			}
		}
		if user == nil {
			var err error
			user, err = store.GetAdminUser(ctx)
			if err != nil {
				l.Error().Err(err).Msg("GetAccountHandler: Failed to fetch admin user")
				utils.WriteError(w, "failed to load account", http.StatusInternalServerError)
				return
			}
		}
		if user == nil {
			utils.WriteError(w, "account not found", http.StatusNotFound)
			return
		}

		utils.WriteJSON(w, http.StatusOK, user)
	}
}

// ListUsersHandler returns all public user profiles for browsing.
func ListUsersHandler(store db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		users, err := store.ListUsers(ctx)
		if err != nil {
			l.Error().Err(err).Msg("ListUsersHandler: Failed to list users")
			utils.WriteError(w, "failed to list users", http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, http.StatusOK, users)
	}
}

// ReplaceUserAvatarHandler replaces the logged-in user's avatar image from a file upload or URL.
func ReplaceUserAvatarHandler(store db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, imgsrc, err := resolveImage(r, l)
		if err != nil {
			utils.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		oldAvatar := user.AvatarID
		if err = store.UpdateUser(ctx, db.UpdateUserOpts{
			ID:             user.ID,
			AvatarImage:    &id,
			AvatarImageSrc: imgsrc,
		}); err != nil {
			l.Err(err).Msg("ReplaceUserAvatarHandler: Failed to update user avatar")
			utils.WriteError(w, "avatar could not be updated", http.StatusInternalServerError)
			return
		}

		if oldAvatar != nil {
			if err = imagecache.DeleteImage(*oldAvatar); err != nil {
				l.Err(err).Msg("ReplaceUserAvatarHandler: Failed to delete old avatar image")
			}
		}

		utils.WriteJSON(w, http.StatusOK, ReplaceImageResponse{Success: true, Image: id.String()})
	}
}

// DeleteUserAvatarHandler clears the logged-in user's custom avatar.
func DeleteUserAvatarHandler(store db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		oldAvatar := user.AvatarID
		if err := store.UpdateUser(ctx, db.UpdateUserOpts{
			ID:          user.ID,
			ClearAvatar: true,
		}); err != nil {
			l.Err(err).Msg("DeleteUserAvatarHandler: Failed to clear user avatar")
			utils.WriteError(w, "failed to remove avatar", http.StatusInternalServerError)
			return
		}

		if oldAvatar != nil {
			if err := imagecache.DeleteImage(*oldAvatar); err != nil {
				l.Err(err).Msg("DeleteUserAvatarHandler: Failed to delete old avatar image")
			}
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// ReplaceUserBannerHandler replaces the logged-in user's banner background image.
func ReplaceUserBannerHandler(store db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, imgsrc, err := resolveBannerImage(r, l)
		if err != nil {
			utils.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		oldBanner := user.BannerID
		if err = store.UpdateUser(ctx, db.UpdateUserOpts{
			ID:             user.ID,
			BannerImage:    &id,
			BannerImageSrc: imgsrc,
		}); err != nil {
			l.Err(err).Msg("ReplaceUserBannerHandler: Failed to update user banner")
			utils.WriteError(w, "banner could not be updated", http.StatusInternalServerError)
			return
		}

		if oldBanner != nil {
			if err = imagecache.DeleteImage(*oldBanner); err != nil {
				l.Err(err).Msg("ReplaceUserBannerHandler: Failed to delete old banner image")
			}
		}

		utils.WriteJSON(w, http.StatusOK, ReplaceImageResponse{Success: true, Image: id.String()})
	}
}

// DeleteUserBannerHandler clears the logged-in user's custom banner background.
func DeleteUserBannerHandler(store db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		oldBanner := user.BannerID
		if err := store.UpdateUser(ctx, db.UpdateUserOpts{
			ID:          user.ID,
			ClearBanner: true,
		}); err != nil {
			l.Err(err).Msg("DeleteUserBannerHandler: Failed to clear user banner")
			utils.WriteError(w, "failed to remove banner", http.StatusInternalServerError)
			return
		}

		if oldBanner != nil {
			if err := imagecache.DeleteImage(*oldBanner); err != nil {
				l.Err(err).Msg("DeleteUserBannerHandler: Failed to delete old banner image")
			}
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func resolveBannerImage(r *http.Request, l *zerolog.Logger) (uuid.UUID, string, error) {
	id := uuid.New()

	fileUrl := r.FormValue("image_url")
	if fileUrl != "" {
		l.Debug().Msg("resolveBannerImage: Image identified as remote file")
		if err := images.ValidateImageURL(fileUrl); err != nil {
			l.Debug().AnErr("error", err).Msg("resolveBannerImage: Invalid image URL")
			return uuid.UUID{}, "", fmt.Errorf("url is invalid or not an image file")
		}
		if err := imagecache.DownloadBannerImage(id, fileUrl); err != nil {
			l.Err(err).Msg("resolveBannerImage: Failed to cache banner image")
			return uuid.UUID{}, "", fmt.Errorf("failed to cache banner image")
		}
		return id, fileUrl, nil
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		l.Err(err).Msg("resolveBannerImage: Invalid file upload")
		return uuid.UUID{}, "", fmt.Errorf("invalid file")
	}
	defer file.Close()

	buf := make([]byte, 512)
	if _, err := file.Read(buf); err != nil {
		l.Err(err).Msg("resolveBannerImage: Could not read file")
		return uuid.UUID{}, "", fmt.Errorf("could not read file")
	}
	if !strings.HasPrefix(http.DetectContentType(buf), "image/") {
		l.Debug().Msg("resolveBannerImage: Uploaded file is not an image")
		return uuid.UUID{}, "", fmt.Errorf("only image uploads are allowed")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		l.Err(err).Msg("resolveBannerImage: Could not seek file")
		return uuid.UUID{}, "", fmt.Errorf("could not seek file")
	}

	if err := imagecache.SaveBannerImage(id, file); err != nil {
		l.Err(err).Msg("resolveBannerImage: Could not save banner file")
		return uuid.UUID{}, "", fmt.Errorf("could not save file")
	}
	return id, catalog.ImageSourceUserUpload, nil
}
