package classify

import (
	"fmt"
	"regexp"
	"strings"
)

// A Spec names a backend and its settings in a string, so that one can be
// given on a command line and its results kept in a file of the same name:
//
//	ollama:qwen2.5vl:7b             a model in ollama (at localhost)
//	ollama:gemma3:4b@box:11434      ...or an ollama on another machine
//	worker:python3 scripts/worker_openclip.py --model ViT-B-16-SigLIP2
//	onnx:pkg/classify/onnx/siglip2  a text tower exported to ONNX (it embeds queries
//	                                only), run by ONNX Runtime; "onnx:DIR@LIBDIR" if
//	                                libonnxruntime.so isn't in /usr/lib. Needs --tags=ORT.
//
// A spec can be prefixed with a name and "=", which is then what the results
// file is called: "siglip2=worker:python3 ...".
type Spec string

var unsafe = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// Name is what the spec's results are called.
func (s Spec) Name() string {
	if name, rest, ok := strings.Cut(string(s), "="); ok && !strings.ContainsAny(name, ": ") {
		_ = rest
		return unsafe.ReplaceAllString(name, "_")
	}
	n := strings.Trim(unsafe.ReplaceAllString(string(s), "_"), "_")
	if len(n) > 80 {
		n = n[:80]
	}
	return n
}

// parse splits a spec into its kind and the rest, without the name.
func (s Spec) parse() (kind, rest string) {
	spec := string(s)
	if name, r, ok := strings.Cut(spec, "="); ok && !strings.ContainsAny(name, ": ") {
		spec = r
	}
	kind, rest, _ = strings.Cut(spec, ":")
	return kind, rest
}

// Ollama is the ollama backend of a spec, if that is what it is of.
func (s Spec) Ollama() (*OllamaVLM, bool) {
	kind, rest := s.parse()
	model, host, _ := strings.Cut(rest, "@")
	if kind != "ollama" || model == "" {
		return nil, false
	}
	o := &OllamaVLM{Model: model}
	if host != "" {
		if !strings.Contains(host, "://") {
			host = "http://" + host
		}
		o.Host = host
	}
	return o, true
}

// Open makes the backend the spec describes.
func (s Spec) Open() (Classifier, error) {
	kind, rest := s.parse()
	switch kind {
	case "ollama":
		o, ok := s.Ollama()
		if !ok {
			return nil, fmt.Errorf("%q: no model", s)
		}
		return o, nil
	case "onnx":
		dir, lib, _ := strings.Cut(rest, "@")
		return openONNX(s.Name(), dir, lib)
	case "worker":
		argv := strings.Fields(rest)
		return StartWorker(s.Name(), argv...)
	}
	return nil, fmt.Errorf("%q: unknown backend (ollama:MODEL, worker:COMMAND or onnx:DIR)", s)
}
