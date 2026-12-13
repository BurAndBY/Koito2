package handlers

import (
	"net/http"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/summary"
	"github.com/gabehf/koito/internal/utils"
)

type summaryHandlerStore interface {
	db.ArtistStore
	db.AlbumStore
	db.TrackStore
	db.ListenStore
}

func SummaryHandler(store summaryHandlerStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		l := logger.FromContext(ctx)
		l.Debug().Msg("SummaryHandler: Received request to retrieve summary")
		timeframe := TimeframeFromRequest(r)

		uid := db.UserIDFromContext(ctx)
		if uid == 0 {
			uid = 1
		}
		summary, err := summary.GenerateSummary(ctx, store, uid, timeframe, "")
		if err != nil {
			l.Err(err).Int32("userid", uid).Any("timeframe", timeframe).Msgf("SummaryHandler: Failed to generate summary")
			utils.WriteError(w, "failed to generate summary", http.StatusInternalServerError)
			return
		}

		utils.WriteJSON(w, http.StatusOK, summary)
	}
}
