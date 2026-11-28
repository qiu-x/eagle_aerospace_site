package tmpl

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// newsNewWindow is how long a news entry carries the "new" badge when its
// NewUntil is left empty.
const newsNewWindow = 60 * 24 * time.Hour

// latestNewsCount is how many entries the home page "Latest" block shows.
const latestNewsCount = 3

type SiteData struct {
	NavItems  []NavItem
	Strings   map[string]string
	Meta      map[string]PageMeta
	Home      HomePageData
	Hangar    HangarPageData
	Scenarios ScenariosPageData
	News      NewsPageData
	Programs  ProgramsPageData
	Projects  ProjectsPageData
	Crew      CrewPageData
	Contact   ContactPageData
}

// finalize derives computed content once at package load: it sorts news and
// projects newest first, fills default badge windows and the home "Latest" block.
func finalize(s SiteData) SiteData {
	newestFirst := func(a, b time.Time) int { return b.Compare(a) }

	entries := slices.Clone(s.News.Entries)
	for i := range entries {
		if entries[i].NewUntil.IsZero() {
			entries[i].NewUntil = entries[i].Date.Add(newsNewWindow)
		}
	}
	slices.SortStableFunc(entries, func(a, b NewsEntry) int {
		return cmp.Or(newestFirst(a.Date, b.Date), strings.Compare(a.ID, b.ID))
	})
	s.News.Entries = entries
	s.Home.Latest = entries[:min(latestNewsCount, len(entries))]

	items := slices.Clone(s.Projects.Items)
	slices.SortStableFunc(items, func(a, b Project) int {
		return cmp.Or(newestFirst(a.Date, b.Date), strings.Compare(a.ID, b.ID))
	})
	s.Projects.Items = items

	return s
}

// Returns the SiteData for the given language. PL is the fallback.
func SiteFor(l Lang) SiteData {
	if l == LangEN {
		return siteEN
	}
	return sitePL
}

// Localized site root, e.g. "/pl/" or "/en/".
func HomeHref(l Lang) string {
	return "/" + string(l) + "/"
}

func SwitchPath(path string, to Lang) string {
	for _, p := range []string{"/" + string(LangPL), "/" + string(LangEN)} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return "/" + string(to) + path[len(p):]
		}
	}
	return HomeHref(to)
}

func BuildLangLinks(path string, current Lang) []LangLink {
	return []LangLink{
		{Code: LangPL, Label: "PL", Href: SwitchPath(path, LangPL), Active: current == LangPL},
		{Code: LangEN, Label: "EN", Href: SwitchPath(path, LangEN), Active: current == LangEN},
	}
}
