package engine_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/mbz"
	"github.com/gabehf/koito/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loginClient(t *testing.T, username, password string) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	c := &http.Client{Jar: jar, Timeout: 5 * time.Second}

	body, _ := json.Marshal(map[string]any{"username": username, "password": password})
	resp, err := c.Post(host()+"/apis/web/v1/login", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	return c
}

func doJSONReq(t *testing.T, c *http.Client, method, url string, payload any) *http.Response {
	t.Helper()
	var bodyReader *bytes.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	require.NoError(t, err)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	require.NoError(t, err)
	return resp
}

func TestPlaylistsLifecycleAndIsolation(t *testing.T) {
	ctx := context.Background()

	// Ensure second non-admin user exists
	u2, err := store.GetUserByUsername(ctx, "pluser2")
	require.NoError(t, err)
	if u2 == nil {
		u2, err = store.SaveUser(ctx, db.SaveUserOpts{
			Username: "pluser2",
			Password: "password123",
			Role:     models.UserRoleUser,
		})
		require.NoError(t, err)
	}

	// Seed two tracks in catalog
	err = catalog.SubmitListen(ctx, store, catalog.SubmitListenOpts{
		MbzCaller:      &mbz.MbzErrorCaller{},
		Artist:         "Playlist Artist",
		TrackTitle:     "Playlist Track One",
		ReleaseTitle:   "Playlist Album",
		Duration:       180,
		UserID:         1,
		SkipCacheImage: true,
		Time:           time.Now().Add(-2 * time.Minute),
	})
	require.NoError(t, err)
	err = catalog.SubmitListen(ctx, store, catalog.SubmitListenOpts{
		MbzCaller:      &mbz.MbzErrorCaller{},
		Artist:         "Playlist Artist",
		TrackTitle:     "Playlist Track Two",
		ReleaseTitle:   "Playlist Album",
		Duration:       210,
		UserID:         1,
		SkipCacheImage: true,
		Time:           time.Now().Add(-1 * time.Minute),
	})
	require.NoError(t, err)

	tracks1, err := store.SearchTracks(ctx, "Playlist Track One")
	require.NoError(t, err)
	require.NotEmpty(t, tracks1)
	t1 := tracks1[0]

	tracks2, err := store.SearchTracks(ctx, "Playlist Track Two")
	require.NoError(t, err)
	require.NotEmpty(t, tracks2)
	t2 := tracks2[0]

	cAdmin := loginClient(t, "test", "testuser123")
	cUser2 := loginClient(t, "pluser2", "password123")
	cAnon := &http.Client{Timeout: 5 * time.Second}

	// Create public and private playlists as admin
	resp := doJSONReq(t, cAdmin, http.MethodPost, host()+"/apis/web/v1/playlists", map[string]any{
		"title":       "Public Mix",
		"description": "Best tracks",
		"is_public":   true,
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var pub models.Playlist
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&pub))
	resp.Body.Close()

	resp = doJSONReq(t, cAdmin, http.MethodPost, host()+"/apis/web/v1/playlists", map[string]any{
		"title":     "Secret Mix",
		"is_public": false,
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var priv models.Playlist
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&priv))
	resp.Body.Close()

	// Add two tracks to public playlist
	resp = doJSONReq(t, cAdmin, http.MethodPost, fmt.Sprintf("%s/apis/web/v1/playlists/%d/tracks", host(), pub.ID), map[string]any{
		"track_ids": []int32{t1.ID, t2.ID},
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	resp.Body.Close()

	// Get full playlist & verify order + duration
	resp = doJSONReq(t, cAdmin, http.MethodGet, fmt.Sprintf("%s/apis/web/v1/playlists/%d", host(), pub.ID), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&pub))
	resp.Body.Close()
	require.Len(t, pub.Tracks, 2)
	assert.Equal(t, t1.ID, pub.Tracks[0].Track.ID)
	assert.Equal(t, t2.ID, pub.Tracks[1].Track.ID)
	assert.EqualValues(t, 390, pub.TotalDuration)

	// Reorder tracks
	resp = doJSONReq(t, cAdmin, http.MethodPatch, fmt.Sprintf("%s/apis/web/v1/playlists/%d/reorder", host(), pub.ID), map[string]any{
		"item_ids": []int32{pub.Tracks[1].ID, pub.Tracks[0].ID},
	})
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&pub))
	resp.Body.Close()
	require.Len(t, pub.Tracks, 2)
	assert.Equal(t, t2.ID, pub.Tracks[0].Track.ID)
	assert.Equal(t, t1.ID, pub.Tracks[1].Track.ID)

	// JSPF export works for public playlist
	resp = doJSONReq(t, cAnon, http.MethodGet, fmt.Sprintf("%s/apis/web/v1/playlists/%d/jspf", host(), pub.ID), nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var jspf struct {
		Playlist struct {
			Title string `json:"title"`
			Track []struct {
				Title string `json:"title"`
			} `json:"track"`
		} `json:"playlist"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&jspf))
	resp.Body.Close()
	assert.Equal(t, "Public Mix", jspf.Playlist.Title)
	require.Len(t, jspf.Playlist.Track, 2)
	assert.Equal(t, "Playlist Track Two", jspf.Playlist.Track[0].Title)

	// Visibility isolation: user2 sees only public playlist for ?user=test, and gets 404 on private
	resp = doJSONReq(t, cUser2, http.MethodGet, host()+"/apis/web/v1/playlists?user=test", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var listed []*models.Playlist
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&listed))
	resp.Body.Close()
	for _, item := range listed {
		assert.NotEqual(t, priv.ID, item.ID)
	}

	resp = doJSONReq(t, cUser2, http.MethodGet, fmt.Sprintf("%s/apis/web/v1/playlists/%d", host(), priv.ID), nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()

	// Cross-user mutation blocked with 403
	resp = doJSONReq(t, cUser2, http.MethodPatch, fmt.Sprintf("%s/apis/web/v1/playlists/%d", host(), pub.ID), map[string]any{
		"title": "Hijacked",
	})
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	resp.Body.Close()

	resp = doJSONReq(t, cUser2, http.MethodDelete, fmt.Sprintf("%s/apis/web/v1/playlists/%d", host(), pub.ID), nil)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	resp.Body.Close()

	// Remove track and delete playlists as owner
	resp = doJSONReq(t, cAdmin, http.MethodDelete, fmt.Sprintf("%s/apis/web/v1/playlists/%d/tracks/%d", host(), pub.ID, pub.Tracks[0].ID), nil)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	resp.Body.Close()

	resp = doJSONReq(t, cAdmin, http.MethodDelete, fmt.Sprintf("%s/apis/web/v1/playlists/%d", host(), pub.ID), nil)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	resp.Body.Close()

	resp = doJSONReq(t, cAdmin, http.MethodDelete, fmt.Sprintf("%s/apis/web/v1/playlists/%d", host(), priv.ID), nil)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	resp.Body.Close()
}
