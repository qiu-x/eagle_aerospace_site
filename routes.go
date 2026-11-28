package main

import (
	"net/http"
	"strings"

	"eagle_site_v2/page"
	"eagle_site_v2/submission"
	"eagle_site_v2/tmpl"
)

// blocks directory listings under static-asset paths.
func fileServerFilter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") && r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func addLocalizedRoutes(mux *http.ServeMux, prefix string, lang tmpl.Lang, r *tmpl.Renderer, sink *submission.Sink) {
	mux.Handle("GET "+prefix+"/{$}", page.HomeHandler(r, lang))
	mux.Handle("GET "+prefix+"/hangar", page.HangarHandler(r, lang))
	mux.Handle("GET "+prefix+"/scenarios", page.ScenariosHandler(r, lang))
	mux.Handle("GET "+prefix+"/news", page.NewsHandler(r, lang))
	mux.Handle("GET "+prefix+"/programs", page.ProgramsHandler(r, lang))
	mux.Handle("GET "+prefix+"/projects", page.ProjectsHandler(r, lang))
	// Cooperation was merged into Programs; keep old links working.
	mux.Handle("GET "+prefix+"/cooperation", http.RedirectHandler(prefix+"/programs", http.StatusMovedPermanently))
	mux.Handle("GET "+prefix+"/crew", page.CrewHandler(r, lang))
	mux.Handle("GET "+prefix+"/contact", page.ContactGetHandler(r, lang))
	mux.Handle("POST "+prefix+"/contact", page.ContactPostHandler(r, lang, sink))
}

func addRoutes(mux *http.ServeMux, r *tmpl.Renderer, sink *submission.Sink) {
	assets := http.FileServer(http.Dir("content"))
	mux.Handle("GET /content/", http.StripPrefix("/content", fileServerFilter(assets)))

	addLocalizedRoutes(mux, "/pl", tmpl.LangPL, r, sink)
	addLocalizedRoutes(mux, "/en", tmpl.LangEN, r, sink)

	// 302 REDIRECT to a localized home based on Accept-Language.
	mux.HandleFunc("GET /{$}", page.LocaleRedirect)

	for _, slug := range []string{"hangar", "scenarios", "news", "programs", "projects", "crew", "contact"} {
		mux.Handle("GET /"+slug, http.RedirectHandler("/pl/"+slug, http.StatusMovedPermanently))
	}
	mux.Handle("GET /cooperation", http.RedirectHandler("/pl/programs", http.StatusMovedPermanently))
}
