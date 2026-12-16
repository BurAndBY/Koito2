package engine_test

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lfmPost(t *testing.T, path string, form url.Values) (int, []byte) {
	t.Helper()
	resp, err := http.PostForm(host()+path, form)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, body
}

func lfmGet(t *testing.T, query url.Values) (int, []byte) {
	t.Helper()
	resp, err := http.Get(host() + "/2.0/?" + query.Encode())
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, body
}

func TestLastFmAPI20LifecycleAndIsolation(t *testing.T) {
	// Register two dedicated users so global admin user's API key indexes stay clean for TestAuth
	regClient := &http.Client{Timeout: 5 * time.Second}
	regResp1 := doJSONReq(t, regClient, http.MethodPost, host()+"/apis/web/v1/register", map[string]any{
		"username": "lfmuser1",
		"password": "password123",
	})
	regResp1.Body.Close()

	// 1. Mobile session with lfmuser1 (password)
	_, body := lfmPost(t, "/2.0", url.Values{
		"method":   {"auth.getMobileSession"},
		"username": {"lfmuser1"},
		"password": {"password123"},
		"format":   {"json"},
	})
	var mob struct {
		Session struct {
			Name string `json:"name"`
			Key  string `json:"key"`
		} `json:"session"`
	}
	require.NoError(t, json.Unmarshal(body, &mob))
	assert.Equal(t, "lfmuser1", mob.Session.Name)
	require.NotEmpty(t, mob.Session.Key)
	sk1 := mob.Session.Key

	// 2. Web token flow: getToken -> getSession (14 unauthorized) -> web authorize -> getSession (ok)
	_, tokBody := lfmGet(t, url.Values{"method": {"auth.getToken"}, "format": {"json"}})
	var tokResp struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(tokBody, &tokResp))
	require.Len(t, tokResp.Token, 32)

	_, unauthBody := lfmGet(t, url.Values{"method": {"auth.getSession"}, "token": {tokResp.Token}, "format": {"json"}})
	var errResp struct {
		Error int `json:"error"`
	}
	require.NoError(t, json.Unmarshal(unauthBody, &errResp))
	assert.Equal(t, 14, errResp.Error)

	client1 := loginClient(t, "lfmuser1", "password123")
	authResp := doJSONReq(t, client1, http.MethodPost, host()+"/apis/web/v1/auth/lastfm/authorize", map[string]string{
		"token": tokResp.Token,
	})
	authResp.Body.Close()
	require.Equal(t, http.StatusOK, authResp.StatusCode)

	_, authSessBody := lfmGet(t, url.Values{"method": {"auth.getSession"}, "token": {tokResp.Token}, "format": {"json"}})
	var webSess struct {
		Session struct {
			Name string `json:"name"`
			Key  string `json:"key"`
		} `json:"session"`
	}
	require.NoError(t, json.Unmarshal(authSessBody, &webSess))
	assert.Equal(t, "lfmuser1", webSess.Session.Name)
	assert.Equal(t, sk1, webSess.Session.Key)

	// 3. Invalid session key returns code 9 in JSON & XML
	_, badJSON := lfmPost(t, "/2.0/", url.Values{
		"method": {"track.scrobble"},
		"sk":     {"invalid-sk"},
		"artist": {"A"},
		"track":  {"T"},
		"format": {"json"},
	})
	require.NoError(t, json.Unmarshal(badJSON, &errResp))
	assert.Equal(t, 9, errResp.Error)

	_, badXML := lfmPost(t, "/2.0/", url.Values{
		"method": {"track.scrobble"},
		"sk":     {"invalid-sk"},
		"artist": {"A"},
		"track":  {"T"},
	})
	var xmlErr struct {
		XMLName xml.Name `xml:"lfm"`
		Status  string   `xml:"status,attr"`
		Error   struct {
			Code int `xml:"code,attr"`
		} `xml:"error"`
	}
	require.NoError(t, xml.Unmarshal(badXML, &xmlErr))
	assert.Equal(t, "failed", xmlErr.Status)
	assert.Equal(t, 9, xmlErr.Error.Code)

	// 4. Register second isolated user
	client2 := &http.Client{Timeout: 5 * time.Second}
	regResp := doJSONReq(t, client2, http.MethodPost, host()+"/apis/web/v1/register", map[string]any{
		"username": "lfmuser2",
		"password": "password123",
	})
	regResp.Body.Close()
	_, mob2Body := lfmPost(t, "/2.0", url.Values{
		"method":   {"auth.getMobileSession"},
		"username": {"lfmuser2"},
		"password": {"password123"},
		"format":   {"json"},
	})
	var mob2 struct {
		Session struct {
			Key string `json:"key"`
		} `json:"session"`
	}
	require.NoError(t, json.Unmarshal(mob2Body, &mob2))
	sk2 := mob2.Session.Key
	require.NotEmpty(t, sk2)
	assert.NotEqual(t, sk1, sk2)

	// 5. NowPlaying on lfmuser2 + recentTracks XML & JSON
	_, npBody := lfmPost(t, "/2.0/", url.Values{
		"method": {"track.updateNowPlaying"},
		"sk":     {sk2},
		"artist": {"LfmIsoArtist"},
		"track":  {"LfmNowPlayingTrack"},
		"album":  {"LfmIsoAlbum"},
		"format": {"json"},
	})
	assert.Contains(t, string(npBody), "LfmNowPlayingTrack")

	_, rtBody := lfmGet(t, url.Values{
		"method": {"user.getRecentTracks"},
		"user":   {"lfmuser2"},
		"format": {"json"},
	})
	assert.Contains(t, string(rtBody), "LfmNowPlayingTrack")
	assert.Contains(t, string(rtBody), `"nowplaying":"true"`)

	// 6. Batch scrobble on lfmuser2 (XML default response)
	tsNow := fmt.Sprintf("%d", time.Now().Unix())
	_, scrobbleXML := lfmPost(t, "/2.0/", url.Values{
		"method":       {"track.scrobble"},
		"sk":           {sk2},
		"artist[0]":    {"LfmIsoArtist"},
		"track[0]":     {"LfmTrackOne"},
		"album[0]":     {"LfmIsoAlbum"},
		"timestamp[0]": {tsNow},
		"artist[1]":    {"LfmIsoArtist"},
		"track[1]":     {"LfmTrackTwo"},
		"album[1]":     {"LfmIsoAlbum"},
		"timestamp[1]": {tsNow},
	})
	assert.True(t, strings.Contains(string(scrobbleXML), `status="ok"`), string(scrobbleXML))
	assert.Contains(t, string(scrobbleXML), `accepted="2"`)

	// 7. Read methods isolated per user
	_, info2 := lfmGet(t, url.Values{"method": {"user.getInfo"}, "user": {"lfmuser2"}, "format": {"json"}})
	assert.Contains(t, string(info2), `"playcount":"2"`)

	_, topArtists := lfmGet(t, url.Values{"method": {"user.getTopArtists"}, "user": {"lfmuser2"}, "period": {"overall"}, "format": {"json"}})
	assert.Contains(t, string(topArtists), "LfmIsoArtist")

	_, topAlbums := lfmGet(t, url.Values{"method": {"user.getTopAlbums"}, "user": {"lfmuser2"}, "period": {"7day"}, "format": {"json"}})
	assert.Contains(t, string(topAlbums), "LfmIsoAlbum")

	_, topTracks := lfmGet(t, url.Values{"method": {"user.getTopTracks"}, "user": {"lfmuser2"}, "period": {"1month"}, "format": {"json"}})
	assert.Contains(t, string(topTracks), "LfmTrackOne")

	_, artistInfo := lfmGet(t, url.Values{"method": {"artist.getInfo"}, "artist": {"LfmIsoArtist"}, "username": {"lfmuser2"}, "format": {"json"}})
	assert.Contains(t, string(artistInfo), `"userplaycount":"2"`)

	_, albumInfo := lfmGet(t, url.Values{"method": {"album.getInfo"}, "artist": {"LfmIsoArtist"}, "album": {"LfmIsoAlbum"}, "username": {"lfmuser2"}, "format": {"json"}})
	assert.Contains(t, string(albumInfo), `"userplaycount":"2"`)

	_, trackInfo := lfmGet(t, url.Values{"method": {"track.getInfo"}, "artist": {"LfmIsoArtist"}, "track": {"LfmTrackOne"}, "username": {"lfmuser2"}, "format": {"json"}})
	assert.Contains(t, string(trackInfo), `"userplaycount":"1"`)
}
