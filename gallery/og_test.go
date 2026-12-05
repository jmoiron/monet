package gallery

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollectionSummary(t *testing.T) {
	for desc, want := range map[string]string{
		"":                                   "2 photos - Japan",
		"Two weeks in **Japan**. Then home.": "2 photos - Japan - Two weeks in Japan.",
		"# A heading\n\nWe walked 3.5 km\nin [Kyoto](/x)! Far.": "2 photos - Japan - We walked 3.5 km in Kyoto!",
		"no stop at all": "2 photos - Japan - no stop at all",
		"京都に行きました。また行きたい。": "2 photos - Japan - 京都に行きました。",
	} {
		assert.Equal(t, want, collectionSummary(&Album{Title: "Japan", Description: desc}, 2), desc)
	}

	req := httptest.NewRequest("GET", "http://example.com/gallery/collections/japan", nil)
	assert.Equal(t, "http://example.com/i/photos/a.jpg", absoluteURL(req, "/i/photos/a.jpg"))
	req.TLS = &tls.ConnectionState{}
	assert.Equal(t, "https://example.com/i/photos/a.jpg", absoluteURL(req, "/i/photos/a.jpg"))
	assert.Equal(t, "https://cdn.example.net/a.jpg", absoluteURL(req, "https://cdn.example.net/a.jpg"))
}

func TestPreviewOf(t *testing.T) {
	album := &Album{CoverID: "b"}
	photos := []Photo{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	assert.Equal(t, "c", previewOf(album, photos, "c").ID)
	assert.Equal(t, "b", previewOf(album, photos, "").ID)
	assert.Equal(t, "b", previewOf(album, photos, "elsewhere").ID)
	assert.Nil(t, previewOf(album, nil, "a"))
}
