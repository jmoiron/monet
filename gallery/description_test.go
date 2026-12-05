package gallery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollectionDescriptionIsMarkdown(t *testing.T) {
	h := string(Album{Description: "Two weeks in **Japan**, [notes](/blog/japan)."}.DescriptionHTML())
	assert.Contains(t, h, "<strong>Japan</strong>")
	assert.Contains(t, h, `<a href="/blog/japan">notes</a>`)
}
