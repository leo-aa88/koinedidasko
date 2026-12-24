package seo

import "strings"

const siteName = "Koine Didasko"

// Page is a public page: anyone may open it and search engines may list it.
type Page struct {
	Path string
	// Title is the page's own title. It must be what the page passes to
	// usePageTitle, or the tab title changes while the page loads.
	Title       string
	Description string
}

// Pages are the public pages. This list is the sitemap; a page that is not in
// it is served with noindex.
var Pages = []Page{
	{"/", "Learn Koine Greek verbs", "Learn to read New Testament Greek with a free course: 60 verbs in six indicative tenses, each form built from its pieces and practised in real verses."},
	{"/sources", "Sources", "Where the Greek text, the word counts and the translations in Koine Didasko come from, under which licences, and whether the content has been reviewed."},
	{"/privacy", "Privacy notice", "What the Koine Greek course Koine Didasko stores about you, why, for how long, and how to delete it."},
	{"/terms", "Terms of use", "The terms for using Koine Didasko, a free course on the indicative verbs of New Testament Greek."},
}

// appRoutes are the other client routes of frontend/src/app/router.tsx, which
// are real pages but not for search engines. TestRoutesMatchTheRouter keeps
// this list and Pages in step with the router.
var appRoutes = []string{
	"/auth/check-email", "/auth/confirm",
	"/learn", "/learn/lesson/:id", "/session/:id",
	"/review", "/progress", "/verbs", "/verbs/:id", "/settings",
}

// lookup finds what the client router shows for a path: a public page, another
// known route, or (page nil, known false) the "not found" page.
func lookup(path string) (page *Page, known bool) {
	for i := range Pages {
		if matches(Pages[i].Path, path) {
			return &Pages[i], true
		}
	}
	for _, r := range appRoutes {
		if matches(r, path) {
			return nil, true
		}
	}
	return nil, false
}

// matches compares a path with a route the way React Router does: letter case
// and trailing slashes do not matter, and ":id" is any one segment.
func matches(route, path string) bool {
	want := strings.Split(strings.TrimRight(route, "/"), "/")
	have := strings.Split(strings.TrimRight(path, "/"), "/")
	if len(want) != len(have) {
		return false
	}
	for i := range want {
		if strings.HasPrefix(want[i], ":") {
			if have[i] == "" {
				return false
			}
		} else if !strings.EqualFold(want[i], have[i]) {
			return false
		}
	}
	return true
}
