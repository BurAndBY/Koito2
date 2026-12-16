package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/imagecache"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/db/sqlite"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/utils"
)

func handlePlaylistErr(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, db.ErrNotFound) {
		utils.WriteError(w, "playlist or item not found", http.StatusNotFound)
		return true
	}
	if errors.Is(err, sqlite.ErrPlaylistForbidden) {
		utils.WriteError(w, "forbidden", http.StatusForbidden)
		return true
	}
	return false
}

func GetPlaylistsHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		viewer := middleware.GetUserFromContext(ctx)
		targetUID := db.UserIDFromContext(ctx)
		includePrivate := viewer != nil && (targetUID == 0 || viewer.ID == targetUID)

		playlists, err := store.GetPlaylists(ctx, includePrivate)
		if err != nil {
			l.Error().Err(err).Msg("GetPlaylistsHandler: Failed to get playlists")
			utils.WriteError(w, "failed to get playlists", http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, http.StatusOK, playlists)
	}
}

func GetPlaylistHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		p, err := store.GetPlaylist(ctx, id)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			l.Error().Err(err).Msg("GetPlaylistHandler: Failed to get playlist")
			utils.WriteError(w, "failed to get playlist", http.StatusInternalServerError)
			return
		}

		viewer := middleware.GetUserFromContext(ctx)
		if !p.IsPublic && (viewer == nil || viewer.ID != p.UserID) {
			utils.WriteError(w, "playlist not found", http.StatusNotFound)
			return
		}

		utils.WriteJSON(w, http.StatusOK, p)
	}
}

func GetPlaylistJSPFHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		p, err := store.GetPlaylist(ctx, id)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			l.Error().Err(err).Msg("GetPlaylistJSPFHandler: Failed to get playlist")
			utils.WriteError(w, "failed to get playlist", http.StatusInternalServerError)
			return
		}

		viewer := middleware.GetUserFromContext(ctx)
		if !p.IsPublic && (viewer == nil || viewer.ID != p.UserID) {
			utils.WriteError(w, "playlist not found", http.StatusNotFound)
			return
		}

		type jspfTrack struct {
			Title    string `json:"title"`
			Creator  string `json:"creator"`
			Album    string `json:"album,omitempty"`
			Duration int32  `json:"duration,omitempty"`
		}
		jspfTracks := make([]jspfTrack, 0, len(p.Tracks))
		for _, pt := range p.Tracks {
			creators := make([]string, 0, len(pt.Track.Artists))
			for _, a := range pt.Track.Artists {
				creators = append(creators, a.Name)
			}
			creatorStr := ""
			for i, name := range creators {
				if i > 0 {
					creatorStr += ", "
				}
				creatorStr += name
			}
			jspfTracks = append(jspfTracks, jspfTrack{
				Title:    pt.Track.Title,
				Creator:  creatorStr,
				Album:    pt.AlbumTitle,
				Duration: pt.Duration * 1000, // JSPF duration is milliseconds
			})
		}

		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="playlist_%d.jspf"`, p.ID))
		utils.WriteJSON(w, http.StatusOK, map[string]any{
			"playlist": map[string]any{
				"title":      p.Title,
				"creator":    p.Username,
				"annotation": p.Description,
				"date":       p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
				"track":      jspfTracks,
			},
		})
	}
}

func CreatePlaylistHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		body, err := utils.DecodeBody[struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			IsPublic    *bool  `json:"is_public"`
		}](r)
		if err != nil {
			utils.WriteError(w, "invalid request body", http.StatusBadRequest)
			return
		}

		isPub := true
		if body.IsPublic != nil {
			isPub = *body.IsPublic
		}

		p, err := store.CreatePlaylist(ctx, db.CreatePlaylistOpts{
			UserID:      user.ID,
			Title:       body.Title,
			Description: body.Description,
			IsPublic:    isPub,
		})
		if err != nil {
			utils.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		utils.WriteJSON(w, http.StatusCreated, p)
	}
}

func UpdatePlaylistHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		body, err := utils.DecodeBody[struct {
			Title       *string `json:"title"`
			Description *string `json:"description"`
			IsPublic    *bool   `json:"is_public"`
		}](r)
		if err != nil {
			utils.WriteError(w, "invalid request body", http.StatusBadRequest)
			return
		}

		err = store.UpdatePlaylist(ctx, db.UpdatePlaylistOpts{
			ID:          id,
			UserID:      user.ID,
			Title:       body.Title,
			Description: body.Description,
			IsPublic:    body.IsPublic,
		})
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			utils.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		p, err := store.GetPlaylist(ctx, id)
		if err != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		utils.WriteJSON(w, http.StatusOK, p)
	}
}

func ReplacePlaylistImageHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		existing, err := store.GetPlaylist(ctx, id)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			utils.WriteError(w, "failed to load playlist", http.StatusInternalServerError)
			return
		}
		if existing.UserID != user.ID {
			utils.WriteError(w, "forbidden", http.StatusForbidden)
			return
		}

		imgID, imgSrc, err := resolveImage(r, l)
		if err != nil {
			utils.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := store.UpdatePlaylist(ctx, db.UpdatePlaylistOpts{
			ID:       id,
			UserID:   user.ID,
			Image:    &imgID,
			ImageSrc: imgSrc,
		}); err != nil {
			_ = imagecache.DeleteImage(imgID)
			if handlePlaylistErr(w, err) {
				return
			}
			utils.WriteError(w, "failed to update playlist image", http.StatusInternalServerError)
			return
		}

		if existing.ImageID != nil {
			_ = imagecache.DeleteImage(*existing.ImageID)
		}

		utils.WriteJSON(w, http.StatusOK, ReplaceImageResponse{Success: true, Image: imgID.String()})
	}
}

func DeletePlaylistImageHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		existing, err := store.GetPlaylist(ctx, id)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			utils.WriteError(w, "failed to load playlist", http.StatusInternalServerError)
			return
		}
		if existing.UserID != user.ID {
			utils.WriteError(w, "forbidden", http.StatusForbidden)
			return
		}

		if err := store.UpdatePlaylist(ctx, db.UpdatePlaylistOpts{
			ID:         id,
			UserID:     user.ID,
			ClearImage: true,
		}); err != nil {
			if handlePlaylistErr(w, err) {
				return
			}
			utils.WriteError(w, "failed to remove playlist image", http.StatusInternalServerError)
			return
		}

		if existing.ImageID != nil {
			_ = imagecache.DeleteImage(*existing.ImageID)
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func DeletePlaylistHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		existing, err := store.GetPlaylist(ctx, id)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			utils.WriteError(w, "failed to load playlist", http.StatusInternalServerError)
			return
		}
		if existing.UserID != user.ID {
			utils.WriteError(w, "forbidden", http.StatusForbidden)
			return
		}

		if err := store.DeletePlaylist(ctx, id, user.ID); err != nil {
			if handlePlaylistErr(w, err) {
				return
			}
			utils.WriteError(w, "failed to delete playlist", http.StatusInternalServerError)
			return
		}

		if existing.ImageID != nil {
			_ = imagecache.DeleteImage(*existing.ImageID)
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func AddTrackToPlaylistHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		playlistID, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		body, err := utils.DecodeBody[struct {
			TrackID  int32   `json:"track_id"`
			TrackIDs []int32 `json:"track_ids"`
		}](r)
		if err != nil || (body.TrackID == 0 && len(body.TrackIDs) == 0) {
			utils.WriteError(w, "track_id or track_ids is required", http.StatusBadRequest)
			return
		}

		ids := body.TrackIDs
		if body.TrackID != 0 {
			ids = append([]int32{body.TrackID}, ids...)
		}

		var added []any
		for _, tid := range ids {
			if tid == 0 {
				continue
			}
			item, err := store.AddTrackToPlaylist(ctx, playlistID, tid, user.ID)
			if handlePlaylistErr(w, err) {
				return
			}
			if err != nil {
				utils.WriteError(w, err.Error(), http.StatusBadRequest)
				return
			}
			added = append(added, item)
		}

		if len(added) == 1 {
			utils.WriteJSON(w, http.StatusCreated, added[0])
			return
		}
		utils.WriteJSON(w, http.StatusCreated, map[string]any{"added": added})
	}
}

func RemoveTrackFromPlaylistHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		playlistID, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}
		itemID, err := utils.ParseIDParam(r, "item_id")
		if err != nil {
			utils.WriteError(w, "invalid item id", http.StatusBadRequest)
			return
		}

		err = store.RemoveTrackFromPlaylist(ctx, playlistID, itemID, user.ID)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			utils.WriteError(w, "failed to remove track from playlist", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func ReorderPlaylistTracksHandler(store db.PlaylistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		playlistID, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid playlist id", http.StatusBadRequest)
			return
		}

		body, err := utils.DecodeBody[struct {
			ItemIDs []int32 `json:"item_ids"`
		}](r)
		if err != nil || len(body.ItemIDs) == 0 {
			utils.WriteError(w, "item_ids array is required", http.StatusBadRequest)
			return
		}

		err = store.ReorderPlaylistTracks(ctx, playlistID, body.ItemIDs, user.ID)
		if handlePlaylistErr(w, err) {
			return
		}
		if err != nil {
			utils.WriteError(w, "failed to reorder playlist tracks", http.StatusInternalServerError)
			return
		}

		p, err := store.GetPlaylist(ctx, playlistID)
		if err != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		utils.WriteJSON(w, http.StatusOK, p)
	}
}
