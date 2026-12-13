package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/utils"
)

type ObsessionsResponse struct {
	Current    *models.Obsession   `json:"current"`
	Items      []*models.Obsession `json:"items"`
	TotalCount int64               `json:"total_count"`
}

func GetCurrentObsessionHandler(store db.ObsessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		obs, err := store.GetCurrentObsession(ctx)
		if err != nil {
			l.Error().Err(err).Msg("GetCurrentObsessionHandler: Failed to get current obsession")
			utils.WriteError(w, "failed to get current obsession", http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, http.StatusOK, obs)
	}
}

func GetObsessionsHandler(store db.ObsessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if limit <= 0 {
			limit = 50
		}

		current, err := store.GetCurrentObsession(ctx)
		if err != nil {
			l.Error().Err(err).Msg("GetObsessionsHandler: Failed to get current obsession")
			utils.WriteError(w, "failed to get obsessions", http.StatusInternalServerError)
			return
		}

		items, total, err := store.GetObsessions(ctx, limit, offset)
		if err != nil {
			l.Error().Err(err).Msg("GetObsessionsHandler: Failed to list obsessions")
			utils.WriteError(w, "failed to get obsessions", http.StatusInternalServerError)
			return
		}

		utils.WriteJSON(w, http.StatusOK, ObsessionsResponse{
			Current:    current,
			Items:      items,
			TotalCount: total,
		})
	}
}

func SetObsessionHandler(store db.ObsessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		body, err := utils.DecodeBody[struct {
			TrackID   int32  `json:"track_id"`
			Reason    string `json:"reason"`
			CreatedAt int64  `json:"created_at,omitempty"`
			ExpiresAt int64  `json:"expires_at,omitempty"`
		}](r)
		if err != nil || body.TrackID == 0 {
			utils.WriteError(w, "track_id is required", http.StatusBadRequest)
			return
		}

		opts := db.SetObsessionOpts{
			UserID:  user.ID,
			TrackID: body.TrackID,
			Reason:  body.Reason,
		}
		if body.CreatedAt > 0 {
			opts.CreatedAt = time.Unix(body.CreatedAt, 0).UTC()
		}
		if body.ExpiresAt > 0 {
			opts.ExpiresAt = time.Unix(body.ExpiresAt, 0).UTC()
		}

		obs, err := store.SetObsession(ctx, opts)
		if err != nil {
			l.Error().Err(err).Msg("SetObsessionHandler: Failed to set obsession")
			utils.WriteError(w, err.Error(), http.StatusBadRequest)
			return
		}

		utils.WriteJSON(w, http.StatusCreated, obs)
	}
}

func ClearCurrentObsessionHandler(store db.ObsessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		if middleware.GetUserFromContext(ctx) == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if err := store.ClearCurrentObsession(ctx); err != nil {
			l.Error().Err(err).Msg("ClearCurrentObsessionHandler: Failed to clear obsession")
			utils.WriteError(w, "failed to clear obsession", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func DeleteObsessionHandler(store db.ObsessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		if middleware.GetUserFromContext(ctx) == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid obsession id", http.StatusBadRequest)
			return
		}

		if err := store.DeleteObsession(ctx, id); err != nil {
			l.Error().Err(err).Msg("DeleteObsessionHandler: Failed to delete obsession")
			utils.WriteError(w, "failed to delete obsession", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type ImportObsessionItem struct {
	Artist    string `json:"artist"`
	Track     string `json:"track"`
	Album     string `json:"album,omitempty"`
	Reason    string `json:"reason,omitempty"`
	CreatedAt int64  `json:"created_at,omitempty"`
	ExpiresAt int64  `json:"expires_at,omitempty"`
}

func ImportObsessionsHandler(store db.DB, mbzc mbz.MusicBrainzCaller) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)

		user := middleware.GetUserFromContext(ctx)
		if user == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		body, err := utils.DecodeBody[struct {
			Items []ImportObsessionItem `json:"items"`
		}](r)
		if err != nil || len(body.Items) == 0 {
			utils.WriteError(w, "items array is required", http.StatusBadRequest)
			return
		}

		imported := 0
		for _, item := range body.Items {
			artistName := strings.TrimSpace(item.Artist)
			trackTitle := strings.TrimSpace(item.Track)
			if artistName == "" || trackTitle == "" {
				continue
			}

			trackID, err := resolveOrCreateTrackForObsession(ctx, store, mbzc, user.ID, artistName, trackTitle, strings.TrimSpace(item.Album))
			if err != nil || trackID == 0 {
				l.Warn().Err(err).Str("artist", artistName).Str("track", trackTitle).Msg("ImportObsessionsHandler: Skipping item")
				continue
			}

			opts := db.SetObsessionOpts{
				UserID:  user.ID,
				TrackID: trackID,
				Reason:  item.Reason,
			}
			if item.CreatedAt > 0 {
				opts.CreatedAt = time.Unix(item.CreatedAt, 0).UTC()
			}
			if item.ExpiresAt > 0 {
				opts.ExpiresAt = time.Unix(item.ExpiresAt, 0).UTC()
			}

			if _, err := store.SetObsession(ctx, opts); err != nil {
				l.Warn().Err(err).Str("track", trackTitle).Msg("ImportObsessionsHandler: Failed to save obsession")
				continue
			}
			imported++
		}

		utils.WriteJSON(w, http.StatusOK, map[string]any{
			"imported": imported,
		})
	}
}

func resolveOrCreateTrackForObsession(
	ctx context.Context,
	store db.DB,
	mbzc mbz.MusicBrainzCaller,
	userID int32,
	artistName, trackTitle, albumTitle string,
) (int32, error) {
	// 1. Try finding an existing track matching title + artist
	if tracks, err := store.SearchTracks(ctx, trackTitle); err == nil {
		for _, t := range tracks {
			if strings.EqualFold(t.Title, trackTitle) {
				for _, a := range t.Artists {
					if strings.EqualFold(a.Name, artistName) {
						return t.ID, nil
					}
				}
			}
		}
	}

	// 2. Create catalog entry without saving a listen
	if albumTitle == "" {
		albumTitle = trackTitle
	}
	_ = catalog.SubmitListen(ctx, store, catalog.SubmitListenOpts{
		MbzCaller:      mbzc,
		Artist:         artistName,
		TrackTitle:     trackTitle,
		ReleaseTitle:   albumTitle,
		UserID:         userID,
		SkipSaveListen: true,
		SkipCacheImage: true,
	})

	if tracks, err := store.SearchTracks(ctx, trackTitle); err == nil {
		for _, t := range tracks {
			if strings.EqualFold(t.Title, trackTitle) {
				for _, a := range t.Artists {
					if strings.EqualFold(a.Name, artistName) {
						return t.ID, nil
					}
				}
			}
		}
	}
	return 0, nil
}
