package gallery

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/jmoiron/monet/mtr"
)

// What a link to a page of photos shows where it is shared.

var (
	htmlTags  = regexp.MustCompile(`<[^>]*>`)
	paragraph = regexp.MustCompile(`(?s)<p>(.*?)</p>`)
	// up to the first stop that a space or the end follows; the stops of
	// Japanese and Chinese need neither
	sentence = regexp.MustCompile(`^.*?(?:[.!?…]+["'”’)\]]*(?: |$)|[。！？])`)
)

// firstSentence is the first sentence of some markdown, as words alone; ""
// if it has no paragraph of them.
func firstSentence(markdown string) string {
	for _, p := range paragraph.FindAllStringSubmatch(mtr.RenderMarkdown(markdown), -1) {
		text := strings.Join(strings.Fields(html.UnescapeString(htmlTags.ReplaceAllString(p[1], ""))), " ")
		if text == "" {
			continue // a picture, say
		}
		if s := sentence.FindString(text); s != "" {
			return strings.TrimSpace(s)
		}
		return text
	}
	return ""
}

func collectionSummary(a *Album, count int) string {
	parts := []string{strconv.Itoa(count) + " photo" + plural(count), a.Title}
	if s := firstSentence(a.Description); s != "" {
		parts = append(parts, s)
	}
	return strings.Join(parts, " - ")
}

// previewOf is the photo that stands for a link to a collection: the one the
// link opens, if it is among those shown, and otherwise the cover.
func previewOf(a *Album, photos []Photo, id string) *Photo {
	for i := range photos {
		if photos[i].ID == id {
			return &photos[i]
		}
	}
	return a.CoverOf(photos)
}

// absoluteURL is ref as someone elsewhere would have to ask for it: on the host
// this request was made to, by the scheme the proxy in front says it came by.
func absoluteURL(req *http.Request, ref string) string {
	u, err := url.Parse(ref)
	if err != nil || ref == "" {
		return ""
	}
	base := url.URL{Scheme: "http", Host: req.Host, Path: "/"}
	if req.TLS != nil || strings.EqualFold(req.Header.Get("X-Forwarded-Proto"), "https") {
		base.Scheme = "https"
	}
	return base.ResolveReference(u).String()
}
