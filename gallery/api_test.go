package gallery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/monet/pkg/classify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the whole of a sync, but for the models: what is pending is listed to who has
// the token, fetched, sent back, and then no longer pending
func TestClassifyAPI(t *testing.T) {
	admin, _, svc := newTestAdmin(t)
	a := NewApp(admin.db, admin.fss)
	r := chi.NewRouter()
	a.Bind(r)
	r.Get("/i/photos/*", func(w http.ResponseWriter, req *http.Request) {
		dir, _ := admin.fss.GetPath(FSName)
		http.StripPrefix("/i/photos/", http.FileServer(http.FS(os.DirFS(dir)))).ServeHTTP(w, req)
	})
	srv := httptest.NewServer(r)
	defer srv.Close()
	ctx := context.Background()

	_, h := admin, chi.NewRouter()
	admin.Bind(h)
	code, out := post(t, h, "/gallery/upload/", "file", "a.jpg", testJPEG(t, 40, 30))
	require.Equal(t, http.StatusOK, code, out)

	remote := &classify.Remote{URL: srv.URL + "/gallery"}
	models := []string{"siglip2", "gemma4"}
	_, err := remote.Pending(ctx, models)
	assert.ErrorContains(t, err, "401")

	tokens := NewTokenService(svc.db)
	old, err := tokens.New()
	require.NoError(t, err)
	remote.Token, err = tokens.New()
	require.NoError(t, err)
	ok, err := tokens.Check(old)
	require.NoError(t, err)
	assert.False(t, ok, "a new token replaces the old")

	pending, err := remote.Pending(ctx, models)
	require.NoError(t, err)
	require.Len(t, pending, 1)
	assert.Equal(t, models, pending[0].Missing)

	got, err := remote.Fetch(ctx, pending[0], t.TempDir())
	require.NoError(t, err)

	_, err = remote.Send(ctx, classify.Export{Version: classify.ExportVersion, Items: []classify.Item{
		{ID: got.ID, SHA256: got.SHA256, Model: "gemma4", Caption: "a square"},
	}})
	require.NoError(t, err)
	pending, err = remote.Pending(ctx, models)
	require.NoError(t, err)
	require.Len(t, pending, 1)
	assert.Equal(t, []string{"siglip2"}, pending[0].Missing)

	pending, err = remote.Pending(ctx, []string{"gemma4"})
	require.NoError(t, err)
	assert.Empty(t, pending)

	require.NoError(t, tokens.Revoke())
	_, err = remote.Pending(ctx, models)
	assert.ErrorContains(t, err, "401")
}
