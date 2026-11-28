package tmpl

import (
	"bufio"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// orphan matches a one-letter Polish word (or an em dash) followed by an
// ordinary space, i.e. something that may end up alone at the end of a line.
var orphan = regexp.MustCompile(`(?:^|[\s(„"«])([aiouwzAIOUWZ]|—) `)

// walkStrings calls fn for every string reachable from v (struct fields,
// slices, maps). path describes where the string lives, for error messages.
func walkStrings(v reflect.Value, path string, fn func(path, s string)) {
	switch v.Kind() {
	case reflect.String:
		fn(path, v.String())
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[time.Time]() {
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				walkStrings(v.Field(i), path+"."+v.Type().Field(i).Name, fn)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			walkStrings(v.Index(i), path+"["+strconv.Itoa(i)+"]", fn)
		}
	case reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		for _, k := range keys {
			walkStrings(v.MapIndex(k), path+"["+k.String()+"]", fn)
		}
	default:
	}
}

func TestPolishNoOrphans(t *testing.T) {
	t.Parallel()
	walkStrings(reflect.ValueOf(sitePL), "sitePL", func(path, s string) {
		if m := orphan.FindStringSubmatch(s); m != nil {
			t.Errorf("%s: %q followed by a normal space, use \u00a0: %q", path, m[1], s)
		}
	})
}

func TestOrphanRegexp(t *testing.T) {
	t.Parallel()
	bad := []string{"Ala i kot", "W górach", "teren — dalej", "(z ziemi)"}
	good := []string{"Ala i\u00a0kot", "W\u00a0górach", "teren —\u00a0dalej", "Kania jest", "EA-M1 ładunek"}
	for _, s := range bad {
		if !orphan.MatchString(s) {
			t.Errorf("expected orphan in %q", s)
		}
	}
	for _, s := range good {
		if orphan.MatchString(s) {
			t.Errorf("unexpected orphan in %q", s)
		}
	}
}

// TestNoPlaceholders fails while any "[UZUPEŁNIJ" marker is left in the
// content files, so unfinished copy cannot be deployed by accident.
func TestNoPlaceholders(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"data_pl.go", "data_en.go", "content.go"} {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		for line := 1; sc.Scan(); line++ {
			if strings.Contains(sc.Text(), "[UZUPEŁNIJ") && !strings.Contains(sc.Text(), "marks content") {
				t.Errorf("%s:%d: placeholder: %s", name, line, strings.TrimSpace(sc.Text()))
			}
		}
		_ = f.Close()
	}
}

// TestLanguageParity checks that PL and EN have the same structure: the same
// pages, nav keys, string keys, item IDs and counts, in the same order.
func TestLanguageParity(t *testing.T) {
	t.Parallel()
	shape := func(s SiteData) []string {
		var out []string
		for _, n := range s.NavItems {
			out = append(out, "nav:"+n.Key)
		}
		for _, k := range slices.Sorted(maps.Keys(s.Strings)) {
			out = append(out, "str:"+k)
		}
		for _, k := range slices.Sorted(maps.Keys(s.Meta)) {
			out = append(out, "meta:"+k)
		}
		for _, g := range s.Hangar.Groups {
			out = append(out, "group")
			for _, it := range g.Items {
				out = append(out, "item:"+it.ID+":"+it.Code+":"+it.NewUntil.String())
			}
			for _, f := range g.Families {
				out = append(out, "family:"+f.ID)
				for _, it := range f.Items {
					out = append(out, "item:"+it.ID+":"+it.Code+":"+it.NewUntil.String())
				}
			}
		}
		for _, sc := range s.Scenarios.Scenarios {
			out = append(out, "scenario")
			for _, p := range sc.Platforms {
				out = append(out, "platform:"+strings.TrimPrefix(strings.TrimPrefix(p.Href, "/pl"), "/en"))
			}
		}
		for _, e := range s.News.Entries {
			out = append(out, "news:"+e.ID+":"+isoDate(e.Date)+":"+string(e.Kind))
		}
		for _, p := range s.Programs.Programs {
			out = append(out, "program:"+p.ID+":"+p.NewUntil.String())
		}
		for _, p := range s.Projects.Items {
			out = append(out, "project:"+p.ID)
		}
		out = append(out, "concept:"+strconv.Itoa(len(s.Projects.Concept)), "topics:"+strconv.Itoa(len(s.Contact.Topics)),
			"team:"+strconv.Itoa(len(s.Crew.Team)), "highlights:"+strconv.Itoa(len(s.Home.Highlights)))
		return out
	}
	pl, en := shape(sitePL), shape(siteEN)
	if !slices.Equal(pl, en) {
		t.Fatalf("PL and EN structure differ:\nPL: %v\nEN: %v", pl, en)
	}
}

func TestFinalizeSortsNewsNewestFirst(t *testing.T) {
	t.Parallel()
	s := finalize(SiteData{News: NewsPageData{Entries: []NewsEntry{
		{ID: "old", Date: mustDate("2026-01-01")},
		{ID: "new", Date: mustDate("2026-06-01")},
		{ID: "mid", Date: mustDate("2026-03-01")},
		{ID: "older", Date: mustDate("2025-01-01")},
	}}})
	got := make([]string, 0, len(s.News.Entries))
	for _, e := range s.News.Entries {
		got = append(got, e.ID)
	}
	if want := []string{"new", "mid", "old", "older"}; !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
	if len(s.Home.Latest) != latestNewsCount || s.Home.Latest[0].ID != "new" {
		t.Errorf("latest = %v", s.Home.Latest)
	}
	if want := mustDate("2026-06-01").Add(newsNewWindow); !s.News.Entries[0].NewUntil.Equal(want) {
		t.Errorf("default NewUntil = %v, want %v", s.News.Entries[0].NewUntil, want)
	}
}

func TestIsNewAt(t *testing.T) {
	t.Parallel()
	now := mustDate("2026-12-01")
	cases := []struct {
		until time.Time
		want  bool
	}{
		{time.Time{}, false},
		{mustDate("2026-11-30"), false},
		{now, false},
		{mustDate("2026-12-02"), true},
	}
	for _, c := range cases {
		if got := isNewAt(c.until, now); got != c.want {
			t.Errorf("isNewAt(%v) = %v, want %v", c.until, got, c.want)
		}
	}
}

func TestFmtDate(t *testing.T) {
	t.Parallel()
	d := mustDate("2026-12-01")
	if got := fmtDate(LangPL, d); got != "1\u00a0grudnia 2026" {
		t.Errorf("PL = %q", got)
	}
	if got := fmtDate(LangEN, d); got != "1 December 2026" {
		t.Errorf("EN = %q", got)
	}
}
