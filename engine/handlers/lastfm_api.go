package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/db/sqlite"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/gabehf/koito/internal/memkv"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const lfmMaxBatchScrobbles = 50

// Shared JSON/XML structs
type lfmText struct {
	Text string `json:"#text" xml:",chardata"`
}

type lfmMbidText struct {
	MBID string `json:"mbid" xml:"mbid,attr,omitempty"`
	Text string `json:"#text" xml:",chardata"`
}

type lfmImage struct {
	Size string `json:"size" xml:"size,attr"`
	Text string `json:"#text" xml:",chardata"`
}

type lfmAttr struct {
	Page       string `json:"page,omitempty" xml:"page,attr,omitempty"`
	PerPage    string `json:"perPage,omitempty" xml:"perPage,attr,omitempty"`
	Total      string `json:"total,omitempty" xml:"total,attr,omitempty"`
	TotalPages string `json:"totalPages,omitempty" xml:"totalPages,attr,omitempty"`
	User       string `json:"user,omitempty" xml:"user,attr,omitempty"`
	Rank       string `json:"rank,omitempty" xml:"rank,attr,omitempty"`
	NowPlaying string `json:"nowplaying,omitempty" xml:"nowplaying,attr,omitempty"`
}

type lfmSessionObj struct {
	Name       string `json:"name" xml:"name"`
	Key        string `json:"key" xml:"key"`
	Subscriber int    `json:"subscriber" xml:"subscriber"`
}

type lfmTokenXML struct {
	XMLName xml.Name `xml:"token"`
	Value   string   `xml:",chardata"`
}

type lfmSessionXML struct {
	XMLName    xml.Name `xml:"session"`
	Name       string   `xml:"name"`
	Key        string   `xml:"key"`
	Subscriber int      `xml:"subscriber"`
}

type lfmScrobbleItemXML struct {
	Track  string `xml:"track"`
	Artist string `xml:"artist"`
	Album  string `xml:"album,omitempty"`
}

type lfmScrobblesXML struct {
	XMLName  xml.Name             `xml:"scrobbles"`
	Accepted int                  `xml:"accepted,attr"`
	Ignored  int                  `xml:"ignored,attr"`
	Scrobble []lfmScrobbleItemXML `xml:"scrobble"`
}

type lfmNowPlayingXML struct {
	XMLName xml.Name `xml:"nowplaying"`
	Track   string   `xml:"track"`
	Artist  string   `xml:"artist"`
	Album   string   `xml:"album,omitempty"`
}

func LastFmAPIHandler(store db.DB, mbzc mbz.MusicBrainzCaller) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		method := strings.TrimSpace(r.FormValue("method"))
		if method == "" {
			writeLfmError(w, r, lfmErrInvalidMethod, "Missing method parameter")
			return
		}

		switch strings.ToLower(method) {
		case "auth.getmobilesession":
			handleLfmGetMobileSession(w, r, store)
		case "auth.gettoken":
			handleLfmGetToken(w, r, store)
		case "auth.getsession":
			handleLfmGetSession(w, r, store)
		case "track.updatenowplaying":
			handleLfmUpdateNowPlaying(w, r, store, mbzc)
		case "track.scrobble":
			handleLfmScrobble(w, r, store, mbzc)
		case "user.getinfo":
			handleLfmUserGetInfo(w, r, store)
		case "user.getrecenttracks":
			handleLfmUserGetRecentTracks(w, r, store)
		case "user.gettopartists":
			handleLfmUserGetTopArtists(w, r, store)
		case "user.gettopalbums":
			handleLfmUserGetTopAlbums(w, r, store)
		case "user.gettoptracks":
			handleLfmUserGetTopTracks(w, r, store)
		case "artist.getinfo":
			handleLfmArtistGetInfo(w, r, store)
		case "album.getinfo":
			handleLfmAlbumGetInfo(w, r, store)
		case "track.getinfo":
			handleLfmTrackGetInfo(w, r, store)
		default:
			writeLfmError(w, r, lfmErrInvalidMethod, "Invalid method")
		}
	}
}

func AuthorizeLfmTokenHandler(store db.LfmTokenStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := middleware.GetUserFromContext(r.Context())
		if u == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		body, err := utils.DecodeBody[struct {
			Token string `json:"token"`
		}](r)
		if err != nil || strings.TrimSpace(body.Token) == "" {
			utils.WriteError(w, "token is required", http.StatusBadRequest)
			return
		}
		if err := store.AuthorizeLfmToken(r.Context(), strings.TrimSpace(body.Token), u.ID); err != nil {
			if errors.Is(err, sqlite.ErrLfmTokenNotFound) {
				utils.WriteError(w, "token not found or expired", http.StatusNotFound)
				return
			}
			utils.WriteError(w, "failed to authorize token", http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "authorized"})
	}
}

func ensureLfmSessionKey(r *http.Request, store db.UserStore, userID int32) (string, error) {
	keys, err := store.GetApiKeysByUserID(r.Context(), userID)
	if err == nil {
		for _, k := range keys {
			if k.Label == "Last.fm scrobbler" && k.Key != "" {
				return k.Key, nil
			}
		}
		if len(keys) > 0 && keys[0].Key != "" {
			return keys[0].Key, nil
		}
	}
	raw, err := utils.GenerateRandomString(48)
	if err != nil {
		return "", err
	}
	saved, err := store.SaveApiKey(r.Context(), db.SaveApiKeyOpts{
		Key:    raw,
		UserID: userID,
		Label:  "Last.fm scrobbler",
	})
	if err != nil {
		return "", err
	}
	return saved.Key, nil
}

func authenticateLfmSessionKey(r *http.Request, store db.UserStore) (*models.User, bool) {
	sk := strings.TrimSpace(r.FormValue("sk"))
	if sk == "" {
		return nil, false
	}
	u, err := store.GetUserByApiKey(r.Context(), sk)
	if err != nil || u == nil {
		return nil, false
	}
	return u, true
}

func resolveLfmTargetUser(r *http.Request, store db.UserStore) (*models.User, int, string) {
	username := strings.TrimSpace(r.FormValue("user"))
	if username == "" {
		username = strings.TrimSpace(r.FormValue("username"))
	}
	if username != "" {
		u, err := store.GetUserByUsername(r.Context(), username)
		if err != nil {
			return nil, lfmErrOperationFailed, "Database error"
		}
		if u == nil {
			return nil, lfmErrInvalidParams, "User not found"
		}
		return u, 0, ""
	}
	if sk := strings.TrimSpace(r.FormValue("sk")); sk != "" {
		if u, err := store.GetUserByApiKey(r.Context(), sk); err == nil && u != nil {
			return u, 0, ""
		}
	}
	u, err := store.GetAdminUser(r.Context())
	if err != nil || u == nil {
		return nil, lfmErrInvalidParams, "User not found"
	}
	return u, 0, ""
}

func handleLfmGetMobileSession(w http.ResponseWriter, r *http.Request, store db.DB) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if username == "" || password == "" {
		writeLfmError(w, r, lfmErrInvalidParams, "username and password are required")
		return
	}
	u, err := store.GetUserByUsername(r.Context(), username)
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Database error")
		return
	}
	if u == nil {
		writeLfmError(w, r, lfmErrAuthFailed, "Invalid username or password")
		return
	}
	ok := bcrypt.CompareHashAndPassword(u.Password, []byte(password)) == nil
	if !ok {
		if keys, kErr := store.GetApiKeysByUserID(r.Context(), u.ID); kErr == nil {
			for _, k := range keys {
				if subtle.ConstantTimeCompare([]byte(k.Key), []byte(password)) == 1 {
					ok = true
					break
				}
			}
		}
	}
	if !ok {
		writeLfmError(w, r, lfmErrAuthFailed, "Invalid username or password")
		return
	}
	sk, err := ensureLfmSessionKey(r, store, u.ID)
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to issue session key")
		return
	}
	writeLfmSuccess(w, r,
		map[string]any{"session": lfmSessionObj{Name: u.Username, Key: sk, Subscriber: 0}},
		lfmSessionXML{Name: u.Username, Key: sk, Subscriber: 0},
	)
}

func handleLfmGetToken(w http.ResponseWriter, r *http.Request, store db.DB) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to generate token")
		return
	}
	tok := hex.EncodeToString(b[:])
	if err := store.CreateLfmToken(r.Context(), tok, time.Now().Add(60*time.Minute)); err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to store token")
		return
	}
	writeLfmSuccess(w, r, map[string]string{"token": tok}, lfmTokenXML{Value: tok})
}

func handleLfmGetSession(w http.ResponseWriter, r *http.Request, store db.DB) {
	tok := strings.TrimSpace(r.FormValue("token"))
	if tok == "" {
		writeLfmError(w, r, lfmErrInvalidParams, "token is required")
		return
	}
	uid, err := store.ConsumeLfmToken(r.Context(), tok)
	if err != nil {
		if errors.Is(err, sqlite.ErrLfmTokenUnauthorized) {
			writeLfmError(w, r, lfmErrUnauthorizedTok, "This token has not been authorized")
			return
		}
		if errors.Is(err, sqlite.ErrLfmTokenNotFound) {
			writeLfmError(w, r, lfmErrExpiredToken, "Token not found or expired")
			return
		}
		writeLfmError(w, r, lfmErrOperationFailed, "Database error")
		return
	}
	u, err := store.GetAdminUser(r.Context())
	if err == nil && u != nil && u.ID == uid {
		// already fetched
	} else {
		users, lErr := store.ListUsers(r.Context())
		if lErr != nil {
			writeLfmError(w, r, lfmErrOperationFailed, "Failed to load user")
			return
		}
		u = nil
		for _, candidate := range users {
			if candidate.ID == uid {
				u = candidate
				break
			}
		}
	}
	if u == nil {
		writeLfmError(w, r, lfmErrInvalidParams, "User not found")
		return
	}
	sk, err := ensureLfmSessionKey(r, store, u.ID)
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to create session key")
		return
	}
	writeLfmSuccess(w, r,
		map[string]any{"session": lfmSessionObj{Name: u.Username, Key: sk, Subscriber: 0}},
		lfmSessionXML{Name: u.Username, Key: sk, Subscriber: 0},
	)
}

func handleLfmUpdateNowPlaying(w http.ResponseWriter, r *http.Request, store db.DB, mbzc mbz.MusicBrainzCaller) {
	u, ok := authenticateLfmSessionKey(r, store)
	if !ok {
		writeLfmError(w, r, lfmErrInvalidSession, "Invalid session key")
		return
	}
	artist := strings.TrimSpace(r.FormValue("artist"))
	track := strings.TrimSpace(r.FormValue("track"))
	album := strings.TrimSpace(r.FormValue("album"))
	if artist == "" || track == "" {
		writeLfmError(w, r, lfmErrInvalidParams, "artist and track are required")
		return
	}
	var dur int32
	if d, err := strconv.Atoi(strings.TrimSpace(r.FormValue("duration"))); err == nil && d > 0 {
		dur = int32(d)
	}
	var recMbz uuid.UUID
	if m, err := uuid.Parse(strings.TrimSpace(r.FormValue("mbid"))); err == nil {
		recMbz = m
	}
	if err := catalog.SubmitListen(r.Context(), store, catalog.SubmitListenOpts{
		MbzCaller:      mbzc,
		Artist:         artist,
		TrackTitle:     track,
		ReleaseTitle:   album,
		RecordingMbzID: recMbz,
		Duration:       dur,
		Time:           time.Now(),
		UserID:         u.ID,
		Client:         "lastfm-api",
		IsNowPlaying:   true,
		SkipSaveListen: true,
	}); err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to update now playing")
		return
	}
	writeLfmSuccess(w, r,
		map[string]any{
			"nowplaying": map[string]any{
				"track":  map[string]any{"corrected": "0", "#text": track},
				"artist": map[string]any{"corrected": "0", "#text": artist},
				"album":  map[string]any{"corrected": "0", "#text": album},
			},
		},
		lfmNowPlayingXML{Track: track, Artist: artist, Album: album},
	)
}

type lfmScrobbleInput struct {
	Artist   string
	Track    string
	Album    string
	Duration int32
	TS       int64
	MBID     uuid.UUID
}

func parseLfmScrobbles(r *http.Request) []lfmScrobbleInput {
	indexed := make(map[int]*lfmScrobbleInput)
	getItem := func(idx int) *lfmScrobbleInput {
		if it, ok := indexed[idx]; ok {
			return it
		}
		it := &lfmScrobbleInput{}
		indexed[idx] = it
		return it
	}
	for k, vals := range r.Form {
		if len(vals) == 0 {
			continue
		}
		val := strings.TrimSpace(vals[0])
		open := strings.IndexByte(k, '[')
		closeIdx := strings.IndexByte(k, ']')
		if open <= 0 || closeIdx <= open+1 {
			continue
		}
		field := k[:open]
		idx, err := strconv.Atoi(k[open+1 : closeIdx])
		if err != nil || idx < 0 || idx >= lfmMaxBatchScrobbles {
			continue
		}
		it := getItem(idx)
		switch field {
		case "artist":
			it.Artist = val
		case "track":
			it.Track = val
		case "album":
			it.Album = val
		case "timestamp":
			if n, err := strconv.ParseInt(val, 10, 64); err == nil {
				it.TS = n
			}
		case "duration":
			if d, err := strconv.Atoi(val); err == nil && d > 0 {
				it.Duration = int32(d)
			}
		case "mbid":
			if m, err := uuid.Parse(val); err == nil {
				it.MBID = m
			}
		}
	}
	if len(indexed) > 0 {
		keys := make([]int, 0, len(indexed))
		for idx := range indexed {
			keys = append(keys, idx)
		}
		sort.Ints(keys)
		out := make([]lfmScrobbleInput, 0, len(keys))
		for _, idx := range keys {
			out = append(out, *indexed[idx])
		}
		return out
	}
	artist := strings.TrimSpace(r.FormValue("artist"))
	track := strings.TrimSpace(r.FormValue("track"))
	if artist == "" && track == "" {
		return nil
	}
	var ts int64
	if n, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("timestamp")), 10, 64); err == nil {
		ts = n
	}
	var dur int32
	if d, err := strconv.Atoi(strings.TrimSpace(r.FormValue("duration"))); err == nil && d > 0 {
		dur = int32(d)
	}
	var recMbz uuid.UUID
	if m, err := uuid.Parse(strings.TrimSpace(r.FormValue("mbid"))); err == nil {
		recMbz = m
	}
	return []lfmScrobbleInput{{
		Artist:   artist,
		Track:    track,
		Album:    strings.TrimSpace(r.FormValue("album")),
		Duration: dur,
		TS:       ts,
		MBID:     recMbz,
	}}
}

func handleLfmScrobble(w http.ResponseWriter, r *http.Request, store db.DB, mbzc mbz.MusicBrainzCaller) {
	u, ok := authenticateLfmSessionKey(r, store)
	if !ok {
		writeLfmError(w, r, lfmErrInvalidSession, "Invalid session key")
		return
	}
	items := parseLfmScrobbles(r)
	if len(items) == 0 {
		writeLfmError(w, r, lfmErrInvalidParams, "artist and track are required")
		return
	}
	if len(items) > lfmMaxBatchScrobbles {
		items = items[:lfmMaxBatchScrobbles]
	}
	accepted := 0
	ignored := 0
	jsonItems := make([]map[string]any, 0, len(items))
	xmlItems := make([]lfmScrobbleItemXML, 0, len(items))
	for _, it := range items {
		if it.Artist == "" || it.Track == "" {
			ignored++
			continue
		}
		ts := time.Now()
		if it.TS > 0 {
			ts = time.Unix(it.TS, 0)
		}
		err := catalog.SubmitListen(r.Context(), store, catalog.SubmitListenOpts{
			MbzCaller:      mbzc,
			Artist:         it.Artist,
			TrackTitle:     it.Track,
			ReleaseTitle:   it.Album,
			RecordingMbzID: it.MBID,
			Duration:       it.Duration,
			Time:           ts,
			UserID:         u.ID,
			Client:         "lastfm-api",
		})
		if err != nil {
			ignored++
			continue
		}
		accepted++
		jsonItems = append(jsonItems, map[string]any{
			"track":          map[string]any{"corrected": "0", "#text": it.Track},
			"artist":         map[string]any{"corrected": "0", "#text": it.Artist},
			"album":          map[string]any{"corrected": "0", "#text": it.Album},
			"timestamp":      strconv.FormatInt(ts.Unix(), 10),
			"ignoredMessage": map[string]any{"code": "0", "#text": ""},
		})
		xmlItems = append(xmlItems, lfmScrobbleItemXML{Track: it.Track, Artist: it.Artist, Album: it.Album})
	}
	writeLfmSuccess(w, r,
		map[string]any{
			"scrobbles": map[string]any{
				"@attr":    map[string]int{"accepted": accepted, "ignored": ignored},
				"scrobble": jsonItems,
			},
		},
		lfmScrobblesXML{Accepted: accepted, Ignored: ignored, Scrobble: xmlItems},
	)
}

func lfmImages(list models.ImageList) []lfmImage {
	return []lfmImage{
		{Size: "small", Text: list.XS},
		{Size: "medium", Text: list.Small},
		{Size: "large", Text: list.Medium},
		{Size: "extralarge", Text: list.Large},
	}
}

func parseLfmLimitPage(r *http.Request, defaultLimit, maxLimit int) (int, int) {
	limit := defaultLimit
	if v, err := strconv.Atoi(r.FormValue("limit")); err == nil && v > 0 {
		limit = v
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	page := 1
	if v, err := strconv.Atoi(r.FormValue("page")); err == nil && v > 0 {
		page = v
	}
	return limit, page
}

func lfmPeriodToDb(p string) db.Period {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "7day":
		return db.PeriodWeek
	case "1month":
		return db.PeriodMonth
	case "3month", "6month", "12month":
		return db.PeriodYear
	default:
		return db.PeriodAllTime
	}
}

func handleLfmUserGetInfo(w http.ResponseWriter, r *http.Request, store db.DB) {
	u, errCode, errMsg := resolveLfmTargetUser(r, store)
	if errCode != 0 {
		writeLfmError(w, r, errCode, errMsg)
		return
	}
	ctx := db.WithUserID(r.Context(), u.ID)
	tf := db.Timeframe{Period: db.PeriodAllTime}
	plays, _ := store.CountListens(ctx, tf)
	artists, _ := store.CountArtists(ctx, tf)
	albums, _ := store.CountAlbums(ctx, tf)
	tracks, _ := store.CountTracks(ctx, tf)
	firstUnix, _ := store.GetFirstListenUnix(ctx)
	realname := u.DisplayName
	if realname == "" {
		realname = u.Username
	}
	regText := strconv.FormatInt(firstUnix, 10)
	type userXML struct {
		XMLName     xml.Name   `xml:"user"`
		Name        string     `xml:"name"`
		RealName    string     `xml:"realname"`
		Playcount   int64      `xml:"playcount"`
		ArtistCount int64      `xml:"artist_count"`
		AlbumCount  int64      `xml:"album_count"`
		TrackCount  int64      `xml:"track_count"`
		Image       []lfmImage `xml:"image"`
	}
	writeLfmSuccess(w, r,
		map[string]any{
			"user": map[string]any{
				"name":         u.Username,
				"realname":     realname,
				"playcount":    strconv.FormatInt(plays, 10),
				"artist_count": strconv.FormatInt(artists, 10),
				"album_count":  strconv.FormatInt(albums, 10),
				"track_count":  strconv.FormatInt(tracks, 10),
				"registered":   map[string]string{"unixtime": regText, "#text": regText},
				"image":        lfmImages(u.Avatar),
			},
		},
		userXML{
			Name: u.Username, RealName: realname,
			Playcount: plays, ArtistCount: artists, AlbumCount: albums, TrackCount: tracks,
			Image: lfmImages(u.Avatar),
		},
	)
}

func handleLfmUserGetRecentTracks(w http.ResponseWriter, r *http.Request, store db.DB) {
	u, errCode, errMsg := resolveLfmTargetUser(r, store)
	if errCode != 0 {
		writeLfmError(w, r, errCode, errMsg)
		return
	}
	ctx := db.WithUserID(r.Context(), u.ID)
	limit, page := parseLfmLimitPage(r, 50, 200)
	var fromUnix, toUnix int64
	if v, err := strconv.ParseInt(r.FormValue("from"), 10, 64); err == nil && v > 0 {
		fromUnix = v
	}
	if v, err := strconv.ParseInt(r.FormValue("to"), 10, 64); err == nil && v > 0 {
		toUnix = v
	}
	resp, err := store.GetListensPaginated(ctx, db.GetItemsOpts{
		Limit:     limit,
		Page:      page,
		Timeframe: db.Timeframe{Period: db.PeriodAllTime, FromUnix: fromUnix, ToUnix: toUnix},
	})
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to fetch recent tracks")
		return
	}

	type trackItemJSON map[string]any
	jsonTracks := make([]trackItemJSON, 0, len(resp.Items)+1)
	type trackItemXML struct {
		Name       string      `xml:"name"`
		NowPlaying string      `xml:"nowplaying,attr,omitempty"`
		Artist     lfmMbidText `xml:"artist"`
		Album      lfmMbidText `xml:"album"`
		Image      []lfmImage  `xml:"image"`
		Date       *struct {
			UTS  string `xml:"uts,attr"`
			Text string `xml:",chardata"`
		} `xml:"date,omitempty"`
	}
	xmlTracks := make([]trackItemXML, 0, len(resp.Items)+1)

	if page == 1 {
		if idRaw, ok := memkv.Store.Get(strconv.Itoa(int(u.ID))); ok {
			if trackID, ok := idRaw.(int32); ok {
				if npTrack, tErr := store.GetTrack(ctx, db.GetTrackOpts{ID: trackID}); tErr == nil && npTrack != nil {
					artistName := ""
					if len(npTrack.Artists) > 0 {
						artistName = npTrack.Artists[0].Name
					}
					jsonTracks = append(jsonTracks, trackItemJSON{
						"name":   npTrack.Title,
						"artist": lfmMbidText{Text: artistName},
						"album":  lfmMbidText{Text: ""},
						"image":  lfmImages(npTrack.Image),
						"@attr":  lfmAttr{NowPlaying: "true"},
					})
					xmlTracks = append(xmlTracks, trackItemXML{
						Name: npTrack.Title, NowPlaying: "true",
						Artist: lfmMbidText{Text: artistName}, Image: lfmImages(npTrack.Image),
					})
				}
			}
		}
	}

	for _, li := range resp.Items {
		artistName := ""
		if len(li.Track.Artists) > 0 {
			artistName = li.Track.Artists[0].Name
		}
		uts := strconv.FormatInt(li.Time.Unix(), 10)
		formattedDate := li.Time.UTC().Format("02 Jan 2006, 15:04")
		jsonTracks = append(jsonTracks, trackItemJSON{
			"name":   li.Track.Title,
			"artist": lfmMbidText{Text: artistName},
			"album":  lfmMbidText{Text: ""},
			"image":  lfmImages(li.Track.Image),
			"date":   map[string]string{"uts": uts, "#text": formattedDate},
		})
		xmlTracks = append(xmlTracks, trackItemXML{
			Name:   li.Track.Title,
			Artist: lfmMbidText{Text: artistName},
			Image:  lfmImages(li.Track.Image),
			Date: &struct {
				UTS  string `xml:"uts,attr"`
				Text string `xml:",chardata"`
			}{UTS: uts, Text: formattedDate},
		})
	}

	totalPages := (resp.TotalCount + int64(limit) - 1) / int64(limit)
	if totalPages == 0 {
		totalPages = 1
	}
	attr := lfmAttr{
		User:       u.Username,
		Page:       strconv.Itoa(page),
		PerPage:    strconv.Itoa(limit),
		Total:      strconv.FormatInt(resp.TotalCount, 10),
		TotalPages: strconv.FormatInt(totalPages, 10),
	}
	type recentXML struct {
		XMLName    xml.Name       `xml:"recenttracks"`
		User       string         `xml:"user,attr"`
		Page       string         `xml:"page,attr"`
		PerPage    string         `xml:"perPage,attr"`
		Total      string         `xml:"total,attr"`
		TotalPages string         `xml:"totalPages,attr"`
		Tracks     []trackItemXML `xml:"track"`
	}
	writeLfmSuccess(w, r,
		map[string]any{"recenttracks": map[string]any{"@attr": attr, "track": jsonTracks}},
		recentXML{
			User: attr.User, Page: attr.Page, PerPage: attr.PerPage,
			Total: attr.Total, TotalPages: attr.TotalPages, Tracks: xmlTracks,
		},
	)
}

func handleLfmUserGetTopArtists(w http.ResponseWriter, r *http.Request, store db.DB) {
	u, errCode, errMsg := resolveLfmTargetUser(r, store)
	if errCode != 0 {
		writeLfmError(w, r, errCode, errMsg)
		return
	}
	ctx := db.WithUserID(r.Context(), u.ID)
	limit, page := parseLfmLimitPage(r, 50, 200)
	resp, err := store.GetTopArtistsPaginated(ctx, db.GetItemsOpts{
		Limit: limit, Page: page, Timeframe: db.Timeframe{Period: lfmPeriodToDb(r.FormValue("period"))},
	})
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to fetch top artists")
		return
	}
	type artistJSON struct {
		Name      string     `json:"name"`
		Playcount string     `json:"playcount"`
		MBID      string     `json:"mbid"`
		Image     []lfmImage `json:"image"`
		Attr      lfmAttr    `json:"@attr"`
	}
	type artistXML struct {
		Rank      int64      `xml:"rank,attr"`
		Name      string     `xml:"name"`
		Playcount int64      `xml:"playcount"`
		MBID      string     `xml:"mbid,omitempty"`
		Image     []lfmImage `xml:"image"`
	}
	jItems := make([]artistJSON, 0, len(resp.Items))
	xItems := make([]artistXML, 0, len(resp.Items))
	for _, it := range resp.Items {
		mbid := ""
		if it.Item.MbzID != nil {
			mbid = it.Item.MbzID.String()
		}
		jItems = append(jItems, artistJSON{
			Name:      it.Item.Name,
			Playcount: strconv.FormatInt(it.Item.ListenCount, 10),
			MBID:      mbid,
			Image:     lfmImages(it.Item.Image),
			Attr:      lfmAttr{Rank: strconv.FormatInt(it.Rank, 10)},
		})
		xItems = append(xItems, artistXML{
			Rank: it.Rank, Name: it.Item.Name, Playcount: it.Item.ListenCount, MBID: mbid, Image: lfmImages(it.Item.Image),
		})
	}
	totalPages := (resp.TotalCount + int64(limit) - 1) / int64(limit)
	attr := lfmAttr{User: u.Username, Page: strconv.Itoa(page), PerPage: strconv.Itoa(limit), Total: strconv.FormatInt(resp.TotalCount, 10), TotalPages: strconv.FormatInt(totalPages, 10)}
	type topXML struct {
		XMLName xml.Name    `xml:"topartists"`
		User    string      `xml:"user,attr"`
		Artists []artistXML `xml:"artist"`
	}
	writeLfmSuccess(w, r,
		map[string]any{"topartists": map[string]any{"@attr": attr, "artist": jItems}},
		topXML{User: u.Username, Artists: xItems},
	)
}

func handleLfmUserGetTopAlbums(w http.ResponseWriter, r *http.Request, store db.DB) {
	u, errCode, errMsg := resolveLfmTargetUser(r, store)
	if errCode != 0 {
		writeLfmError(w, r, errCode, errMsg)
		return
	}
	ctx := db.WithUserID(r.Context(), u.ID)
	limit, page := parseLfmLimitPage(r, 50, 200)
	resp, err := store.GetTopAlbumsPaginated(ctx, db.GetItemsOpts{
		Limit: limit, Page: page, Timeframe: db.Timeframe{Period: lfmPeriodToDb(r.FormValue("period"))},
	})
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to fetch top albums")
		return
	}
	type albumJSON struct {
		Name      string     `json:"name"`
		Playcount string     `json:"playcount"`
		MBID      string     `json:"mbid"`
		Artist    lfmText    `json:"artist"`
		Image     []lfmImage `json:"image"`
		Attr      lfmAttr    `json:"@attr"`
	}
	type albumXML struct {
		Rank      int64      `xml:"rank,attr"`
		Name      string     `xml:"name"`
		Playcount int64      `xml:"playcount"`
		MBID      string     `xml:"mbid,omitempty"`
		Artist    string     `xml:"artist>name"`
		Image     []lfmImage `xml:"image"`
	}
	jItems := make([]albumJSON, 0, len(resp.Items))
	xItems := make([]albumXML, 0, len(resp.Items))
	for _, it := range resp.Items {
		mbid := ""
		if it.Item.MbzID != nil {
			mbid = it.Item.MbzID.String()
		}
		artistName := ""
		if len(it.Item.Artists) > 0 {
			artistName = it.Item.Artists[0].Name
		}
		jItems = append(jItems, albumJSON{
			Name:      it.Item.Title,
			Playcount: strconv.FormatInt(it.Item.ListenCount, 10),
			MBID:      mbid,
			Artist:    lfmText{Text: artistName},
			Image:     lfmImages(it.Item.Image),
			Attr:      lfmAttr{Rank: strconv.FormatInt(it.Rank, 10)},
		})
		xItems = append(xItems, albumXML{
			Rank: it.Rank, Name: it.Item.Title, Playcount: it.Item.ListenCount, MBID: mbid, Artist: artistName, Image: lfmImages(it.Item.Image),
		})
	}
	totalPages := (resp.TotalCount + int64(limit) - 1) / int64(limit)
	attr := lfmAttr{User: u.Username, Page: strconv.Itoa(page), PerPage: strconv.Itoa(limit), Total: strconv.FormatInt(resp.TotalCount, 10), TotalPages: strconv.FormatInt(totalPages, 10)}
	type topXML struct {
		XMLName xml.Name   `xml:"topalbums"`
		User    string     `xml:"user,attr"`
		Albums  []albumXML `xml:"album"`
	}
	writeLfmSuccess(w, r,
		map[string]any{"topalbums": map[string]any{"@attr": attr, "album": jItems}},
		topXML{User: u.Username, Albums: xItems},
	)
}

func handleLfmUserGetTopTracks(w http.ResponseWriter, r *http.Request, store db.DB) {
	u, errCode, errMsg := resolveLfmTargetUser(r, store)
	if errCode != 0 {
		writeLfmError(w, r, errCode, errMsg)
		return
	}
	ctx := db.WithUserID(r.Context(), u.ID)
	limit, page := parseLfmLimitPage(r, 50, 200)
	resp, err := store.GetTopTracksPaginated(ctx, db.GetItemsOpts{
		Limit: limit, Page: page, Timeframe: db.Timeframe{Period: lfmPeriodToDb(r.FormValue("period"))},
	})
	if err != nil {
		writeLfmError(w, r, lfmErrOperationFailed, "Failed to fetch top tracks")
		return
	}
	type trackJSON struct {
		Name      string     `json:"name"`
		Duration  string     `json:"duration"`
		Playcount string     `json:"playcount"`
		MBID      string     `json:"mbid"`
		Artist    lfmText    `json:"artist"`
		Image     []lfmImage `json:"image"`
		Attr      lfmAttr    `json:"@attr"`
	}
	type trackXML struct {
		Rank      int64      `xml:"rank,attr"`
		Name      string     `xml:"name"`
		Duration  int32      `xml:"duration"`
		Playcount int64      `xml:"playcount"`
		MBID      string     `xml:"mbid,omitempty"`
		Artist    string     `xml:"artist>name"`
		Image     []lfmImage `xml:"image"`
	}
	jItems := make([]trackJSON, 0, len(resp.Items))
	xItems := make([]trackXML, 0, len(resp.Items))
	for _, it := range resp.Items {
		mbid := ""
		if it.Item.MbzID != nil {
			mbid = it.Item.MbzID.String()
		}
		artistName := ""
		if len(it.Item.Artists) > 0 {
			artistName = it.Item.Artists[0].Name
		}
		jItems = append(jItems, trackJSON{
			Name:      it.Item.Title,
			Duration:  strconv.FormatInt(int64(it.Item.Duration), 10),
			Playcount: strconv.FormatInt(it.Item.ListenCount, 10),
			MBID:      mbid,
			Artist:    lfmText{Text: artistName},
			Image:     lfmImages(it.Item.Image),
			Attr:      lfmAttr{Rank: strconv.FormatInt(it.Rank, 10)},
		})
		xItems = append(xItems, trackXML{
			Rank: it.Rank, Name: it.Item.Title, Duration: it.Item.Duration, Playcount: it.Item.ListenCount, MBID: mbid, Artist: artistName, Image: lfmImages(it.Item.Image),
		})
	}
	totalPages := (resp.TotalCount + int64(limit) - 1) / int64(limit)
	attr := lfmAttr{User: u.Username, Page: strconv.Itoa(page), PerPage: strconv.Itoa(limit), Total: strconv.FormatInt(resp.TotalCount, 10), TotalPages: strconv.FormatInt(totalPages, 10)}
	type topXML struct {
		XMLName xml.Name   `xml:"toptracks"`
		User    string     `xml:"user,attr"`
		Tracks  []trackXML `xml:"track"`
	}
	writeLfmSuccess(w, r,
		map[string]any{"toptracks": map[string]any{"@attr": attr, "track": jItems}},
		topXML{User: u.Username, Tracks: xItems},
	)
}

func handleLfmArtistGetInfo(w http.ResponseWriter, r *http.Request, store db.DB) {
	ctx := r.Context()
	if u, code, _ := resolveLfmTargetUser(r, store); code == 0 && u != nil {
		ctx = db.WithUserID(ctx, u.ID)
	}
	var opts db.GetArtistOpts
	if mbid, err := uuid.Parse(strings.TrimSpace(r.FormValue("mbid"))); err == nil {
		opts.MusicBrainzID = mbid
	}
	opts.Name = strings.TrimSpace(r.FormValue("artist"))
	if opts.Name == "" && opts.MusicBrainzID == uuid.Nil {
		writeLfmError(w, r, lfmErrInvalidParams, "artist or mbid is required")
		return
	}
	a, err := store.GetArtist(ctx, opts)
	if (err != nil || a == nil) && opts.Name != "" {
		if results, sErr := store.SearchArtists(ctx, opts.Name); sErr == nil {
			for _, c := range results {
				if strings.EqualFold(c.Name, opts.Name) {
					a = c
					err = nil
					break
				}
			}
			if a == nil && len(results) > 0 {
				a = results[0]
				err = nil
			}
		}
	}
	if err != nil || a == nil {
		writeLfmError(w, r, lfmErrInvalidParams, "Artist not found")
		return
	}
	mbid := ""
	if a.MbzID != nil {
		mbid = a.MbzID.String()
	}
	type artistInfoXML struct {
		XMLName       xml.Name   `xml:"artist"`
		Name          string     `xml:"name"`
		MBID          string     `xml:"mbid,omitempty"`
		UserPlaycount int64      `xml:"stats>userplaycount"`
		Image         []lfmImage `xml:"image"`
	}
	writeLfmSuccess(w, r,
		map[string]any{
			"artist": map[string]any{
				"name":  a.Name,
				"mbid":  mbid,
				"image": lfmImages(a.Image),
				"stats": map[string]string{
					"listeners":     "1",
					"playcount":     strconv.FormatInt(a.ListenCount, 10),
					"userplaycount": strconv.FormatInt(a.ListenCount, 10),
				},
			},
		},
		artistInfoXML{Name: a.Name, MBID: mbid, UserPlaycount: a.ListenCount, Image: lfmImages(a.Image)},
	)
}

func handleLfmAlbumGetInfo(w http.ResponseWriter, r *http.Request, store db.DB) {
	ctx := r.Context()
	if u, code, _ := resolveLfmTargetUser(r, store); code == 0 && u != nil {
		ctx = db.WithUserID(ctx, u.ID)
	}
	var opts db.GetAlbumOpts
	if mbid, err := uuid.Parse(strings.TrimSpace(r.FormValue("mbid"))); err == nil {
		opts.MusicBrainzID = mbid
	}
	opts.Title = strings.TrimSpace(r.FormValue("album"))
	artistName := strings.TrimSpace(r.FormValue("artist"))
	if artistName != "" {
		if a, err := store.GetArtist(ctx, db.GetArtistOpts{Name: artistName}); err == nil && a != nil {
			opts.ArtistID = a.ID
		}
	}
	if opts.Title == "" && opts.MusicBrainzID == uuid.Nil {
		writeLfmError(w, r, lfmErrInvalidParams, "album or mbid is required")
		return
	}
	al, err := store.GetAlbum(ctx, opts)
	if err != nil || al == nil {
		writeLfmError(w, r, lfmErrInvalidParams, "Album not found")
		return
	}
	mbid := ""
	if al.MbzID != nil {
		mbid = al.MbzID.String()
	}
	resArtist := artistName
	if resArtist == "" && len(al.Artists) > 0 {
		resArtist = al.Artists[0].Name
	}
	type albumInfoXML struct {
		XMLName       xml.Name   `xml:"album"`
		Name          string     `xml:"name"`
		Artist        string     `xml:"artist"`
		MBID          string     `xml:"mbid,omitempty"`
		UserPlaycount int64      `xml:"userplaycount"`
		Image         []lfmImage `xml:"image"`
	}
	writeLfmSuccess(w, r,
		map[string]any{
			"album": map[string]any{
				"name":          al.Title,
				"artist":        resArtist,
				"mbid":          mbid,
				"image":         lfmImages(al.Image),
				"playcount":     strconv.FormatInt(al.ListenCount, 10),
				"userplaycount": strconv.FormatInt(al.ListenCount, 10),
			},
		},
		albumInfoXML{Name: al.Title, Artist: resArtist, MBID: mbid, UserPlaycount: al.ListenCount, Image: lfmImages(al.Image)},
	)
}

func handleLfmTrackGetInfo(w http.ResponseWriter, r *http.Request, store db.DB) {
	ctx := r.Context()
	if u, code, _ := resolveLfmTargetUser(r, store); code == 0 && u != nil {
		ctx = db.WithUserID(ctx, u.ID)
	}
	var opts db.GetTrackOpts
	if mbid, err := uuid.Parse(strings.TrimSpace(r.FormValue("mbid"))); err == nil {
		opts.MusicBrainzID = mbid
	}
	opts.Title = strings.TrimSpace(r.FormValue("track"))
	artistName := strings.TrimSpace(r.FormValue("artist"))
	if artistName != "" {
		if a, err := store.GetArtist(ctx, db.GetArtistOpts{Name: artistName}); err == nil && a != nil {
			opts.ArtistIDs = []int32{a.ID}
		}
	}
	if opts.Title == "" && opts.MusicBrainzID == uuid.Nil {
		writeLfmError(w, r, lfmErrInvalidParams, "track or mbid is required")
		return
	}
	var tr *models.Track
	var err error
	if opts.MusicBrainzID != uuid.Nil {
		tr, err = store.GetTrack(ctx, opts)
	} else {
		results, sErr := store.SearchTracks(ctx, opts.Title)
		err = sErr
		if sErr == nil {
			for _, c := range results {
				if !strings.EqualFold(c.Title, opts.Title) {
					continue
				}
				if artistName == "" {
					tr = c
					break
				}
				for _, ar := range c.Artists {
					if strings.EqualFold(ar.Name, artistName) {
						tr = c
						break
					}
				}
				if tr != nil {
					break
				}
			}
			if tr == nil {
				for _, c := range results {
					if strings.EqualFold(c.Title, opts.Title) {
						tr = c
						break
					}
				}
			}
		}
	}
	if tr != nil {
		if full, fErr := store.GetTrack(ctx, db.GetTrackOpts{ID: tr.ID}); fErr == nil && full != nil {
			tr = full
		}
	}
	if err != nil || tr == nil {
		writeLfmError(w, r, lfmErrInvalidParams, "Track not found")
		return
	}
	mbid := ""
	if tr.MbzID != nil {
		mbid = tr.MbzID.String()
	}
	resArtist := artistName
	if resArtist == "" && len(tr.Artists) > 0 {
		resArtist = tr.Artists[0].Name
	}
	type trackInfoXML struct {
		XMLName       xml.Name `xml:"track"`
		Name          string   `xml:"name"`
		MBID          string   `xml:"mbid,omitempty"`
		Duration      int32    `xml:"duration"`
		UserPlaycount int64    `xml:"userplaycount"`
		Artist        string   `xml:"artist>name"`
	}
	writeLfmSuccess(w, r,
		map[string]any{
			"track": map[string]any{
				"name":          tr.Title,
				"mbid":          mbid,
				"duration":      fmt.Sprintf("%d", tr.Duration*1000),
				"playcount":     strconv.FormatInt(tr.ListenCount, 10),
				"userplaycount": strconv.FormatInt(tr.ListenCount, 10),
				"artist":        map[string]string{"name": resArtist},
			},
		},
		trackInfoXML{Name: tr.Title, MBID: mbid, Duration: tr.Duration * 1000, UserPlaycount: tr.ListenCount, Artist: resArtist},
	)
}
