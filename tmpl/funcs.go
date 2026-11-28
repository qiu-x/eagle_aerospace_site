package tmpl

import (
	"fmt"
	"time"
)

// mustDate parses a YYYY-MM-DD literal used in the content files.
// A malformed date panics at startup, so a typo can never ship silently.
func mustDate(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(fmt.Sprintf("tmpl: bad content date %q: %v", s, err))
	}
	return t
}

// isNewAt reports whether a badge with the given expiry is still active at now.
func isNewAt(until, now time.Time) bool {
	return !until.IsZero() && now.Before(until)
}

// isNew is the template helper: badges expire on their own, no redeploy needed.
func isNew(until time.Time) bool {
	return isNewAt(until, time.Now())
}

var monthsPL = [...]string{
	"stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca",
	"lipca", "sierpnia", "września", "października", "listopada", "grudnia",
}

// fmtDate renders a human date: "1 grudnia 2026" (PL) or "1 December 2026" (EN).
func fmtDate(l Lang, t time.Time) string {
	if l == LangEN {
		return t.Format("2 January 2006")
	}
	return fmt.Sprintf("%d\u00a0%s %d", t.Day(), monthsPL[t.Month()-1], t.Year())
}

// isoDate renders the machine-readable value for <time datetime>.
func isoDate(t time.Time) string {
	return t.Format(time.DateOnly)
}

// NewsView bundles one entry with the page chrome a partial needs, because
// html/template passes a single argument to {{template}}.
type NewsView struct {
	Entry   NewsEntry
	Strings map[string]string
	Lang    Lang
}

func newsView(base BasePageData, e NewsEntry) NewsView {
	return NewsView{Entry: e, Strings: base.Strings, Lang: base.Lang}
}

// CatalogView is one hangar card plus chrome. Level is the heading level of the
// platform name (3 directly under a class, 4 inside a family).
type CatalogView struct {
	Item    CatalogItem
	Strings map[string]string
	Level   int
}

func catalogView(base BasePageData, it CatalogItem, level int) CatalogView {
	return CatalogView{Item: it, Strings: base.Strings, Level: level}
}
