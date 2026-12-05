package gallery

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a collection's map has its own photos that have a place, and no others
func TestCollectionSpots(t *testing.T) {
	admin, _, svc := newTestAdmin(t)
	albums := NewAlbumService(svc.db)
	album, err := albums.Create("Japan", "")
	require.NoError(t, err)

	for _, id := range []string{"inPlaced1", "inNowhere", "outPlaced"} {
		_, err := svc.db.Exec(`INSERT INTO photo (id, source, file, published) VALUES (?, 'upload', ?, 1)`, id, id+".jpg")
		require.NoError(t, err)
	}
	_, err = svc.db.Exec(`UPDATE photo SET latitude=35.6, longitude=139.7 WHERE id != 'inNowhere'`)
	require.NoError(t, err)
	_, err = svc.db.Exec(`INSERT INTO album_photo (album_id, photo_id) VALUES (?, 'inPlaced1'), (?, 'inNowhere')`, album.ID, album.ID)
	require.NoError(t, err)

	r := chi.NewRouter()
	NewApp(admin.db, admin.fss).Bind(r)
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/gallery/collections/"+album.Slug+"/map.json", nil))
		return w
	}

	album.Published = 0
	require.NoError(t, albums.Save(album))
	assert.Equal(t, http.StatusNotFound, get().Code)

	album.Published = 1
	require.NoError(t, albums.Save(album))
	var spots []Spot
	require.NoError(t, json.Unmarshal(get().Body.Bytes(), &spots))
	require.Len(t, spots, 1)
	assert.Equal(t, "inPlaced1", spots[0].ID)
}
