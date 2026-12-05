package gallery

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArrangeCollection(t *testing.T) {
	_, _, svc := newTestAdmin(t)
	albums := NewAlbumService(svc.db)
	album, err := albums.Create("Japan", "")
	require.NoError(t, err)
	for id, taken := range map[string]int{"late": 3000, "early": 1000, "middle": 2000} {
		_, err := svc.db.Exec(`INSERT INTO photo (id, source, file, taken_at) VALUES (?, 'upload', ?, ?)`, id, id+".jpg", taken)
		require.NoError(t, err)
	}
	require.NoError(t, albums.Add(album.ID, "middle", "late", "early"))
	order := func() []string {
		photos, err := albums.Photos(album.ID, false)
		require.NoError(t, err)
		var ids []string
		for _, p := range photos {
			ids = append(ids, p.ID)
		}
		return ids
	}

	require.NoError(t, albums.SortByTime(album.ID))
	assert.Equal(t, []string{"early", "middle", "late"}, order())

	require.NoError(t, albums.Reverse(album.ID))
	assert.Equal(t, []string{"late", "middle", "early"}, order())

	require.NoError(t, albums.Arrange(album.ID, []string{"late", "early", "middle"}))
	assert.Equal(t, []string{"late", "early", "middle"}, order())

	// a stranger is passed over, and what isn't named keeps its order, after
	require.NoError(t, albums.Arrange(album.ID, []string{"middle", "stranger"}))
	assert.Equal(t, []string{"middle", "late", "early"}, order())
}

func TestCollectionCover(t *testing.T) {
	_, _, svc := newTestAdmin(t)
	albums := NewAlbumService(svc.db)
	album, err := albums.Create("Japan", "")
	require.NoError(t, err)
	for _, id := range []string{"first", "second", "outside"} {
		_, err := svc.db.Exec(`INSERT INTO photo (id, source, file, published) VALUES (?, 'upload', ?, 1)`, id, id+".jpg")
		require.NoError(t, err)
	}
	require.NoError(t, albums.Add(album.ID, "first", "second"))
	album.Published = 1
	require.NoError(t, albums.Save(album))
	cover := func() string {
		s, err := albums.Summaries(true)
		require.NoError(t, err)
		return s[0].Cover()
	}
	assert.Equal(t, "first.jpg", cover())

	assert.Error(t, albums.SetCover(album.ID, "outside"))
	require.NoError(t, albums.SetCover(album.ID, "second"))
	assert.Equal(t, "second.jpg", cover())

	// a cover that isn't shown, or is gone from the collection, is passed over
	_, err = svc.db.Exec(`UPDATE photo SET published=0 WHERE id='second'`)
	require.NoError(t, err)
	assert.Equal(t, "first.jpg", cover())
	require.NoError(t, albums.Remove(album.ID, "second"))
	album, err = albums.Get(album.ID)
	require.NoError(t, err)
	assert.Empty(t, album.CoverID)
}
