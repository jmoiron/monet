package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jmoiron/monet/pkg/classify"
)

// allResults is where --all keeps the results of a directory, inside it, so
// that a run that is stopped goes on where it was.
const allResults = ".classify-results"

// usual are the backends that --all runs: the ones that have been tried and
// are good. The names are what the gallery knows the results by; its search
// embeds queries as "siglip2". The embedder's python and worker are those of
// pkg/classify in the source this was built from, or in $CLASSIFY_HOME.
func usual() (specs, error) {
	home := os.Getenv("CLASSIFY_HOME")
	if home == "" {
		_, file, _, _ := runtime.Caller(0)
		home = filepath.Join(filepath.Dir(file), "..", "..")
	}
	python := filepath.Join(home, ".venv", "bin", "python")
	worker := filepath.Join(home, "scripts", "worker_openclip.py")
	for _, f := range []string{python, worker} {
		if _, err := os.Stat(f); err != nil {
			return nil, fmt.Errorf("%w (run `make -C pkg/classify venv`, or set CLASSIFY_HOME to pkg/classify)", err)
		}
	}
	return specs{
		classify.Spec("siglip2=worker:" + python + " " + worker + " --model ViT-B-16-SigLIP2 --pretrained webli"),
		"gemma4=ollama:gemma4:e4b",
		"qwen3vl=ollama:qwen3-vl:4b-instruct",
	}, nil
}

// cmdAll classifies the images of a directory with every backend, and writes
// what they saw to <dirname>.json in it.
func cmdAll(ctx context.Context, args []string) error {
	fl := flag.NewFlagSet("all", flag.ExitOnError)
	var bs specs
	fl.Var(&bs, "b", "backend, instead of the usual ones (repeatable)")
	fl.Parse(args)
	if fl.NArg() != 1 {
		return errors.New("need one directory: classify --all DIR")
	}
	dir, err := filepath.Abs(fl.Arg(0))
	if err != nil {
		return err
	}
	if len(bs) == 0 {
		if bs, err = usual(); err != nil {
			return err
		}
	}
	// results are recorded by paths relative to the directory, so that they are
	// found again however it was named
	if err := os.Chdir(dir); err != nil {
		return err
	}
	photos, err := photosOf(".")
	if err != nil {
		return err
	}
	if len(photos) == 0 {
		return fmt.Errorf("no images in %s", dir)
	}
	files := make([]string, len(photos))
	for i, p := range photos {
		files[i] = filepath.FromSlash(p.File)
	}

	var failed []error
	for _, s := range bs {
		// a model that ollama still holds can leave no room for the next one
		unloadOllama(ctx, bs)
		if err := runOne(ctx, s, files, allResults); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failed = append(failed, fmt.Errorf("%s: %w", s.Name(), err))
			fmt.Fprintln(os.Stderr, "classify:", failed[len(failed)-1])
		}
	}
	unloadOllama(ctx, bs)
	if err := export(photos, ".", allResults, filepath.Base(dir)+".json", bs); err != nil {
		return err
	}
	return errors.Join(failed...)
}

// runOne runs a backend over the files, and is an error if any of them failed.
func runOne(ctx context.Context, s classify.Spec, files []string, out string) error {
	c, err := s.Open()
	if err != nil {
		return err
	}
	defer c.Close()
	fmt.Printf("== %s: %d photos\n", s.Name(), len(files))
	errs := 0
	err = classify.Run(ctx, c, files, results(out, s), classify.RunOptions{
		Progress: func(done, total int, r classify.Record) {
			if r.Error != "" {
				errs++
			}
			progress(done, total, r)
		},
	})
	if err == nil && errs > 0 {
		err = fmt.Errorf("%d photos failed; run again to retry them", errs)
	}
	return err
}

// unloadOllama has ollama let go of the models of the specs. It does what it
// can: if ollama isn't there, running the backend says so.
func unloadOllama(ctx context.Context, bs specs) {
	for _, s := range bs {
		if o, ok := s.Ollama(); ok {
			o.Unload(ctx)
		}
	}
}

// photosOf is what is to be classified in dir: what `pull` says it put there,
// so that the export goes on the gallery's photos, or else every image, known
// by its path and its sha256.
func photosOf(dir string) ([]classify.Pulled, error) {
	m, err := classify.ReadManifest(dir)
	if !errors.Is(err, fs.ErrNotExist) {
		return m, err
	}
	files, err := classify.ImageFiles(dir)
	if err != nil {
		return nil, err
	}
	var ps []classify.Pulled
	for _, f := range files {
		sum, err := sha(f)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(dir, f)
		if err != nil {
			return nil, err
		}
		ps = append(ps, classify.Pulled{ID: filepath.ToSlash(rel), SHA256: sum, File: filepath.ToSlash(rel)})
	}
	return ps, nil
}

func sha(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
