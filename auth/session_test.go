package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// someone who isn't logged in is sent away, and what they asked for is not done
func TestRequireAuthenticatedStopsStrangers(t *testing.T) {
	sm := NewSessionManager("test-secret")
	for name, mw := range map[string]func(http.Handler) http.Handler{
		"redirect": sm.RequireAuthenticatedRedirect("/admin/"),
		"plain":    sm.RequireAuthenticated,
	} {
		ran := false
		h := mw(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { ran = true }))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/admin/gallery/upload/", nil))
		assert.Equal(t, http.StatusFound, w.Code, name)
		assert.False(t, ran, name)
	}
}
