package gallery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCaptions(t *testing.T) {
	own := Photo{Source: SourceUpload, Caption: "The **old** [bridge](/blog/) & \"river\""}
	assert.True(t, own.Markdown())
	assert.Contains(t, string(own.CaptionHTML()), "<strong>old</strong>")

	insta := Photo{Source: SourceInstagram, Caption: "snow_day *again*\n#winter"}
	assert.False(t, insta.Markdown())
}
