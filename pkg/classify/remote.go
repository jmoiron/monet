package classify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// A Remote is a gallery's classification API: what `classify sync` talks to.
type Remote struct {
	URL    string // the gallery's, eg. https://example.com/gallery
	Token  string // made in the gallery's admin
	Client *http.Client
}

// A PendingPhoto is a photo that lacks what some models would say of it.
type PendingPhoto struct {
	ID      string   `json:"id"`
	SHA256  string   `json:"sha256"`
	URL     string   `json:"url"`
	Missing []string `json:"missing"` // the models
}

// A PendingPage is a page of them, in id order; Next is where the following one
// starts, and is empty on the last.
type PendingPage struct {
	Photos []PendingPhoto `json:"photos"`
	Next   string         `json:"next,omitempty"`
}

func (r *Remote) client() *http.Client {
	if r.Client != nil {
		return r.Client
	}
	return http.DefaultClient
}

func (r *Remote) endpoint(p string) (*url.URL, error) {
	return url.Parse(strings.TrimRight(r.URL, "/") + "/api/" + p)
}

func (r *Remote) do(ctx context.Context, method string, u *url.URL, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("%s: %s: %s", u.Path, resp.Status, strings.TrimSpace(string(msg)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Pending is every photo of the gallery that lacks one of the models.
func (r *Remote) Pending(ctx context.Context, models []string) ([]PendingPhoto, error) {
	u, err := r.endpoint("pending")
	if err != nil {
		return nil, err
	}
	var all []PendingPhoto
	for after := ""; ; {
		u.RawQuery = url.Values{"model": models, "after": {after}}.Encode()
		var page PendingPage
		if err := r.do(ctx, http.MethodGet, u, nil, &page); err != nil {
			return nil, err
		}
		for _, p := range page.Photos {
			// ids and hashes name files here, so they can't be paths
			if p.ID == "" || p.URL == "" || strings.ContainsAny(p.ID+p.SHA256, `/\.`) {
				return nil, fmt.Errorf("the gallery listed a photo that can't be: %q", p.ID)
			}
			all = append(all, p)
		}
		if page.Next == "" {
			return all, nil
		}
		after = page.Next
	}
}

// Fetch saves a pending photo in dir, unless it is there, and says what it is
// there. The file is named by the photo's hash as well as its id, so that what
// was said of an image is not taken for what would be said of its replacement.
func (r *Remote) Fetch(ctx context.Context, p PendingPhoto, dir string) (Pulled, error) {
	base, err := r.endpoint("pending")
	if err != nil {
		return Pulled{}, err
	}
	src, err := base.Parse(p.URL)
	if err != nil {
		return Pulled{}, err
	}
	got := Pulled{ID: p.ID, SHA256: p.SHA256, File: fmt.Sprintf("%s-%.12s%s", p.ID, p.SHA256, strings.ToLower(path.Ext(src.Path)))}
	return got, download(ctx, r.client(), src.String(), filepath.Join(dir, got.File))
}

// Send gives the gallery an export, and says what it made of it.
func (r *Remote) Send(ctx context.Context, ex Export) (string, error) {
	u, err := r.endpoint("classifications")
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(ex)
	if err != nil {
		return "", err
	}
	var out struct {
		Message string `json:"message"`
	}
	err = r.do(ctx, http.MethodPost, u, body, &out)
	return out.Message, err
}
