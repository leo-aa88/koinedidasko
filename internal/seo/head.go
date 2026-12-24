package seo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
)

var (
	titleTag       = regexp.MustCompile(`<title>[^<]*</title>`)
	descriptionTag = regexp.MustCompile(`<meta name="description"[^>]*>`)
	headEnd        = []byte("</head>")
)

// head is what one public page puts in the HTML shell.
type head struct{ title, description, extra []byte }

func newHead(p Page, origin string) head {
	esc := html.EscapeString
	title, url, image := p.Title+" · "+siteName, origin+p.Path, origin+"/og.png"
	var b strings.Builder
	fmt.Fprintf(&b, "<link rel=\"canonical\" href=\"%s\" />\n", esc(url))
	for _, m := range [][2]string{
		{"og:type", "website"}, {"og:site_name", siteName}, {"og:title", title}, {"og:description", p.Description}, {"og:url", url},
		{"og:image", image}, {"og:image:width", "1200"}, {"og:image:height", "630"}, {"og:image:alt", siteName + ": learn to read New Testament Greek"},
	} {
		fmt.Fprintf(&b, "    <meta property=\"%s\" content=\"%s\" />\n", m[0], esc(m[1]))
	}
	// X reads the og: tags for everything but the kind of card.
	b.WriteString("    <meta name=\"twitter:card\" content=\"summary_large_image\" />\n")
	if p.Path == "/" {
		// Structured data is a data block, not a script the browser runs, so
		// the page's script-src 'self' policy stays as strict as it is.
		fmt.Fprintf(&b, "    <script type=\"application/ld+json\">%s</script>\n", structuredData(p, origin))
	}
	return head{
		title:       []byte("<title>" + esc(title) + "</title>"),
		description: []byte(`<meta name="description" content="` + esc(p.Description) + `" />`),
		extra:       []byte("  " + b.String() + "  "),
	}
}

func structuredData(p Page, origin string) []byte {
	home := origin + "/"
	org := map[string]any{"@type": "Organization", "name": siteName, "url": home, "logo": origin + "/favicon-192.png"}
	// json.Marshal escapes <, > and &, so the block cannot be closed early.
	raw, err := json.Marshal(map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{"@type": "WebSite", "name": siteName, "url": home, "inLanguage": "en"},
			map[string]any{
				"@type": "Course", "name": "Koine Greek indicative verbs", "description": p.Description, "url": home,
				"inLanguage": "en", "isAccessibleForFree": true, "teaches": "The indicative verbs of New Testament Greek", "provider": org,
			},
		},
	})
	if err != nil {
		panic(err) // strings and booleans always marshal
	}
	return raw
}

// apply puts the page's tags into the shell.
func (h head) apply(shell []byte) []byte {
	shell = titleTag.ReplaceAllLiteral(shell, h.title)
	shell = descriptionTag.ReplaceAllLiteral(shell, h.description)
	return bytes.Replace(shell, headEnd, append(append([]byte{}, h.extra...), headEnd...), 1)
}
