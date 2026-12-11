package importer

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/google/uuid"
)

type LastFMExportPage struct {
	Track []LastFMTrack `json:"track"`
}
type LastFMTrack struct {
	Artist LastFMItem    `json:"artist"`
	Images []LastFMImage `json:"image"`
	MBID   string        `json:"mbid"`
	Album  LastFMItem    `json:"album"`
	Name   string        `json:"name"`
	Date   LastFMDate    `json:"date"`
}
type LastFMItem struct {
	MBID string `json:"mbid"`
	Text string `json:"#text"`
}
type LastFMDate struct {
	Unix string `json:"uts"`
	Text string `json:"#text"`
}
type LastFMImage struct {
	Size string `json:"size"`
	Url  string `json:"#text"`
}

func ImportLastFMFile(ctx context.Context, store importStore, mbzc mbz.MusicBrainzCaller, filename string) error {
	l := logger.FromContext(ctx)
	l.Info().Msgf("Beginning LastFM import on file: %s", filename)
	file, err := os.Open(filepath.Join(cfg.ConfigDir(), "import", filename))
	if err != nil {
		l.Err(err).Msgf("Failed to read import file: %s", filename)
		return fmt.Errorf("ImportLastFMFile: %w", err)
	}
	defer file.Close()
	var throttleFunc = func() {}
	if ms := cfg.ThrottleImportMs(); ms > 0 {
		throttleFunc = func() {
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
	}
	if strings.HasSuffix(strings.ToLower(filename), ".csv") {
		count, err := importLastFMCSV(ctx, store, mbzc, file, filename, throttleFunc)
		file.Close()
		if err != nil {
			return err
		}
		return finishImport(ctx, filename, count)
	}
	export := make([]LastFMExportPage, 0)
	err = json.NewDecoder(file).Decode(&export)
	if err != nil {
		return fmt.Errorf("ImportLastFMFile: %w", err)
	}
	count := 0
	for _, item := range export {
		for _, track := range item.Track {
			album := track.Album.Text
			if album == "" {
				album = track.Name
			}
			if track.Name == "" || track.Artist.Text == "" {
				l.Debug().Msg("Skipping invalid LastFM import item")
				continue
			}
			albumMbzID, err := uuid.Parse(track.Album.MBID)
			if err != nil {
				albumMbzID = uuid.Nil
			}
			artistMbzID, err := uuid.Parse(track.Artist.MBID)
			if err != nil {
				artistMbzID = uuid.Nil
			}
			trackMbzID, err := uuid.Parse(track.MBID)
			if err != nil {
				trackMbzID = uuid.Nil
			}
			var ts time.Time
			unix, err := strconv.ParseInt(track.Date.Unix, 10, 64)
			if err != nil {
				ts, err = time.Parse("02 Jan 2006, 15:04", track.Date.Text)
				if err != nil {
					l.Err(err).Msg("Could not parse time from listen activity, skipping...")
					continue
				}
			} else {
				ts = time.Unix(unix, 0).UTC()
			}
			if !inImportTimeWindow(ts) {
				l.Debug().Msgf("Skipping import due to import time rules")
				continue
			}

			var artistMbidMap []catalog.ArtistMbidMap
			if artistMbzID != uuid.Nil {
				artistMbidMap = append(artistMbidMap, catalog.ArtistMbidMap{Artist: track.Artist.Text, Mbid: artistMbzID})
			}

			opts := catalog.SubmitListenOpts{
				MbzCaller:          mbzc,
				Artist:             track.Artist.Text,
				ArtistMbzIDs:       []uuid.UUID{artistMbzID},
				TrackTitle:         track.Name,
				RecordingMbzID:     trackMbzID,
				ReleaseTitle:       album,
				ReleaseMbzID:       albumMbzID,
				ArtistMbidMappings: artistMbidMap,
				Client:             "lastfm",
				Time:               ts,
				UserID:             1,
				SkipCacheImage:     !cfg.FetchImagesDuringImport(),
			}
			err = catalog.SubmitListen(ctx, store, opts)
			if err != nil {
				l.Err(err).Msg("Failed to import LastFM playback item")
				return fmt.Errorf("ImportLastFMFile: %w", err)
			}
			count++
			throttleFunc()
		}
	}
	file.Close()
	return finishImport(ctx, filename, count)
}

func importLastFMCSV(ctx context.Context, store importStore, mbzc mbz.MusicBrainzCaller, file io.Reader, filename string, throttleFunc func()) (int, error) {
	l := logger.FromContext(ctx)
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	header, err := reader.Read()
	if err != nil {
		return 0, fmt.Errorf("importLastFMCSV: reading header: %w", err)
	}

	colIdx := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		colIdx[key] = i
	}

	getField := func(row []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := colIdx[k]; ok && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
		}
		return ""
	}

	count := 0
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			l.Err(err).Msg("importLastFMCSV: skipping malformed CSV row")
			continue
		}

		artist := getField(row, "artist", "artist_name")
		track := getField(row, "track", "track_name", "name")
		album := getField(row, "album", "album_name")
		if track == "" || artist == "" {
			continue
		}
		if album == "" {
			album = track
		}

		var ts time.Time
		utsStr := getField(row, "uts", "timestamp")
		utcStr := getField(row, "utc_time", "date", "time")
		if unix, err := strconv.ParseInt(utsStr, 10, 64); err == nil && unix > 0 {
			ts = time.Unix(unix, 0).UTC()
		} else if parsed, err := time.Parse("02 Jan 2006, 15:04", utcStr); err == nil {
			ts = parsed.UTC()
		} else {
			l.Debug().Str("uts", utsStr).Str("utc_time", utcStr).Msg("importLastFMCSV: could not parse timestamp, skipping")
			continue
		}

		if !inImportTimeWindow(ts) {
			continue
		}

		artistMbzID, _ := uuid.Parse(getField(row, "artist_mbid"))
		albumMbzID, _ := uuid.Parse(getField(row, "album_mbid"))
		trackMbzID, _ := uuid.Parse(getField(row, "track_mbid"))

		var artistMbidMap []catalog.ArtistMbidMap
		if artistMbzID != uuid.Nil {
			artistMbidMap = append(artistMbidMap, catalog.ArtistMbidMap{Artist: artist, Mbid: artistMbzID})
		}

		opts := catalog.SubmitListenOpts{
			MbzCaller:          mbzc,
			Artist:             artist,
			ArtistMbzIDs:       []uuid.UUID{artistMbzID},
			TrackTitle:         track,
			RecordingMbzID:     trackMbzID,
			ReleaseTitle:       album,
			ReleaseMbzID:       albumMbzID,
			ArtistMbidMappings: artistMbidMap,
			Client:             "lastfm",
			Time:               ts,
			UserID:             1,
			SkipCacheImage:     !cfg.FetchImagesDuringImport(),
		}
		if err := catalog.SubmitListen(ctx, store, opts); err != nil {
			l.Err(err).Str("artist", artist).Str("track", track).Msg("importLastFMCSV: failed to import row")
			continue
		}
		count++
		if count%1000 == 0 {
			l.Info().Msgf("importLastFMCSV: imported %d listens from %s...", count, filename)
		}
		throttleFunc()
	}

	return count, nil
}
