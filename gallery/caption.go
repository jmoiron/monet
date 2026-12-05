package gallery

import (
	"html/template"

	"github.com/jmoiron/monet/mtr"
)

// Captions are markdown, but for those that came from instagram, which weren't
// written as it: they are shown as they are.

// Markdown says if the photo's caption is markdown.
func (p Photo) Markdown() bool { return p.Source != SourceInstagram }

// CaptionHTML is a markdown caption as html.
func (p Photo) CaptionHTML() template.HTML {
	return template.HTML(mtr.RenderMarkdown(p.Caption))
}
