package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/jmoiron/monet/pkg/classify"
)

// cmdSync classifies the photos of a running gallery that haven't been, and
// sends it what was seen, a model at a time.
func cmdSync(ctx context.Context, args []string) error {
	fl := flag.NewFlagSet("sync", flag.ExitOnError)
	var bs specs
	fl.Var(&bs, "b", "backend, instead of the usual ones (repeatable)")
	base := fl.String("url", os.Getenv("CLASSIFY_URL"), "the gallery's url, eg. https://example.com/gallery ($CLASSIFY_URL)")
	fl.Parse(args)
	// not a flag, so that it isn't in the list of processes or the shell's history
	token := os.Getenv("CLASSIFY_TOKEN")
	if *base == "" || token == "" {
		return errors.New("need -url (or $CLASSIFY_URL) and $CLASSIFY_TOKEN")
	}
	if len(bs) == 0 {
		var err error
		if bs, err = usual(); err != nil {
			return err
		}
	}
	models := make([]string, len(bs))
	for i, s := range bs {
		models[i] = s.Name()
	}
	remote := &classify.Remote{URL: *base, Token: token}
	pending, err := remote.Pending(ctx, models)
	if err != nil {
		return err
	}
	fmt.Printf("%d photos to classify\n", len(pending))
	if len(pending) == 0 {
		return nil
	}

	// kept until all of it is sent, so that a run that fails goes on from where
	// it was
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(cache, "monet-classify", fmt.Sprintf("%.8x", sha256.Sum256([]byte(*base))))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var failed []error
	pulled := map[string]classify.Pulled{}
	for _, p := range pending {
		got, err := remote.Fetch(ctx, p, dir)
		if err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", p.ID, err))
			continue
		}
		pulled[p.ID] = got
	}

	for _, s := range bs {
		var photos []classify.Pulled
		var files []string
		for _, p := range pending {
			if got, ok := pulled[p.ID]; ok && slices.Contains(p.Missing, s.Name()) {
				photos = append(photos, got)
				files = append(files, filepath.Join(dir, got.File))
			}
		}
		if len(photos) == 0 {
			continue
		}
		unloadOllama(ctx, bs)
		if err := runOne(ctx, s, files, dir); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failed = append(failed, fmt.Errorf("%s: %w", s.Name(), err))
			fmt.Fprintln(os.Stderr, "classify:", failed[len(failed)-1])
		}
		// what did work is sent, whatever else didn't
		recs, err := classify.ReadRecords(results(dir, s))
		if err != nil {
			return err
		}
		items := classify.Items(photos, dir, s.Name(), recs)
		if len(items) == 0 {
			continue
		}
		msg, err := remote.Send(ctx, classify.Export{Version: classify.ExportVersion, Created: time.Now().UTC(), Items: items})
		if err != nil {
			return errors.Join(append(failed, fmt.Errorf("sending %s: %w", s.Name(), err))...)
		}
		fmt.Printf("%s: %s\n", s.Name(), msg)
	}
	unloadOllama(ctx, bs)
	if len(failed) > 0 {
		return errors.Join(failed...)
	}
	return os.RemoveAll(dir)
}
