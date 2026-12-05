package gallery

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/monet/app"
	"github.com/jmoiron/monet/pkg/classify"
)

// The API is how a classifier elsewhere (`classify sync`) finds the photos that
// haven't been classified, and sends back what it saw. It needs the token that
// the admin makes, as a bearer token.

func (a *App) bindAPI(r chi.Router) {
	r.Route("/api", func(r chi.Router) {
		r.Use(a.requireToken)
		r.Get("/pending", a.pending)
		r.Post("/classifications", a.receiveClassifications)
	})
}

func (a *App) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		ok := false
		if bearer {
			var err error
			if ok, err = NewTokenService(a.db).Check(token); err != nil {
				slog.Error("checking an api token", "err", err)
				writeJSON(w, http.StatusInternalServerError, jsonMap{"success": false, "error": "can't check the token"})
				return
			}
		}
		if !ok {
			writeJSON(w, http.StatusUnauthorized, jsonMap{"success": false, "error": "not a valid token"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// pending lists the photos, published or not, that lack what one of the models
// named (?model=, repeated) would say, in id order, a page at a time.
func (a *App) pending(w http.ResponseWriter, req *http.Request) {
	svc, err := a.service()
	if err != nil {
		app.Http500("gallery not configured", w, err)
		return
	}
	q := req.URL.Query()
	models := q["model"]
	if len(models) == 0 || len(models) > 20 {
		writeJSON(w, http.StatusBadRequest, jsonMap{"success": false, "error": "name 1 to 20 models"})
		return
	}
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit <= 0 {
		limit = defaultManifestSize
	}
	limit = min(limit, maxManifestSize)

	marks := strings.TrimSuffix(strings.Repeat("?,", len(models)), ",")
	args := []any{q.Get("after")}
	for _, m := range models {
		args = append(args, m)
	}
	args = append(args, len(models), limit+1)
	// the models are distinct in the table, so fewer rows than names is a lack
	photos, err := svc.Select(`WHERE id > ? AND (SELECT count(*) FROM photo_class c
		WHERE c.photo_id = photo.id AND c.model IN (`+marks+`)) < ? ORDER BY id LIMIT ?`, args...)
	if err != nil {
		app.Http500("loading photos", w, err)
		return
	}
	var page classify.PendingPage
	if len(photos) > limit {
		photos = photos[:limit]
		page.Next = photos[limit-1].ID
	}
	classes := NewClassService(a.db)
	url := photoURLFunc(a.fss)
	for _, p := range photos {
		have, err := classes.For(p.ID)
		if err != nil {
			app.Http500("loading classifications", w, err)
			return
		}
		done := map[string]bool{}
		for _, c := range have {
			done[c.Model] = true
		}
		pp := classify.PendingPhoto{ID: p.ID, SHA256: p.SHA256, URL: url(p.DisplayFile())}
		for _, m := range models {
			if !done[m] {
				pp.Missing = append(pp.Missing, m)
			}
		}
		page.Photos = append(page.Photos, pp)
	}
	writeJSON(w, http.StatusOK, page)
}

// receiveClassifications stores an export sent as the body of the request.
func (a *App) receiveClassifications(w http.ResponseWriter, r *http.Request) {
	storeExport(w, a.db, http.MaxBytesReader(w, r.Body, maxClassifyBytes))
}
