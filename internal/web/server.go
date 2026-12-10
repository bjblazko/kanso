// SPDX-License-Identifier: Apache-2.0

// Package web serves Kanso's pages.
package web

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/bjblazko/kanso/internal/ai"
	"github.com/bjblazko/kanso/internal/buildinfo"
	"github.com/bjblazko/kanso/internal/selfcare"
	"html/template"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/bjblazko/kanso/internal/auth"
	"github.com/bjblazko/kanso/internal/config"
	"github.com/bjblazko/kanso/internal/i18n"
	"github.com/bjblazko/kanso/internal/markdown"
	"github.com/bjblazko/kanso/internal/mealplan"
	"github.com/bjblazko/kanso/internal/notes"
	"github.com/bjblazko/kanso/internal/recipeimport"
	"github.com/bjblazko/kanso/internal/search"
	"github.com/bjblazko/kanso/internal/shopping"
	"github.com/bjblazko/kanso/internal/spaces"
	"github.com/bjblazko/kanso/internal/store"
	"github.com/bjblazko/kanso/internal/tasks"
	"github.com/bjblazko/kanso/internal/todos"
	"github.com/bjblazko/kanso/internal/users"
	"github.com/bjblazko/kanso/internal/wiki"
	assets "github.com/bjblazko/kanso/web"
)

// Deps are the services the web layer uses.
type Deps struct {
	Cfg    config.Config
	Auth   *auth.Auth
	I18n   *i18n.Bundle
	Users  *users.Store
	Repo   *store.Repo
	Spaces *spaces.Service
	Wiki   *wiki.Wiki
	Notes  *notes.Store
	Todos  *todos.Store
	Tasks  *tasks.Store
	// SelfCare keeps each person's own first-aid ideas.
	SelfCare *selfcare.Store
	// MealPlans are the groups' cooking plans (ADR-012).
	MealPlans *mealplan.Store
	// AI is the registered language model (ADR-013); Fetch loads recipe pages.
	AI     *ai.Store
	Fetch  *recipeimport.Fetcher
	MD     *markdown.Renderer
	Locks  *wiki.Locks
	Search *search.Index
}

// Server renders pages and routes requests.
type Server struct {
	Deps
	pages    map[string]*template.Template
	static   fs.FS
	version  string
	licenses []license
	// scanRepo reads the Git history for reports; reports keeps the result per HEAD.
	scanRepo func() (store.Scan, error)
	reports  reportCache
	started  time.Time // for the server tile of the reports
}

// New parses templates and prepares static files.
func New(d Deps) (*Server, error) {
	static, err := fs.Sub(assets.Files, "static")
	if err != nil {
		return nil, err
	}
	s := &Server{Deps: d, static: static, started: time.Now()}
	if d.Repo != nil {
		s.scanRepo = d.Repo.Scan
	}
	if d.Spaces != nil && d.Wiki != nil {
		s.adoptCookbook()
	}
	if d.Todos != nil { // a moved shopping item adds up with a like one (ADR-011)
		d.Todos.Join = func(dst *todos.List, it todos.Item, lang string) bool {
			return shopping.Join(dst, it, lang, time.Now())
		}
	}
	if s.version, err = hashFS(static, buildinfo.Version); err != nil {
		return nil, err
	}
	if s.pages, err = parsePages(); err != nil {
		return nil, err
	}
	if s.licenses, err = loadLicenses(static); err != nil {
		return nil, err
	}
	return s, nil
}

var pageNames = []string{"start", "wiki", "error", "licenses", "space", "space_new", "space_settings", "space_delete", "admin_groups", "me_shared", "me_menu", "focus", "task_transfer", "care", "care_sos", "care_me", "care_settings", "care_exercise", "care_sounds", "care_between", "care_meditation", "reports", "admin_spaces", "page_view", "page_new", "page_delete", "page_edit", "page_history", "page_revision", "search",
	"notes", "note_new", "note_view", "note_delete", "note_edit", "note_promote", "todos", "todo_share", "todo_delete", "tasks_board", "task_view", "task_edit", "task_delete", "task_new", "admin_boards", "note_task", "page_share", "page_move_confirm", "page_move", "recipe_parsed", "recipe_cook", "recipes", "recipe_new", "recipe_shop", "mealplan", "mealplan_add", "mealplan_remove", "admin_mealplans", "mealplan_shop", "admin_ai", "recipe_import", "recipe_import_preview", "recipe_generate", "recipe_generate_preview"}

func parsePages() (map[string]*template.Template, error) {
	pages := map[string]*template.Template{}
	for _, name := range pageNames {
		t, err := template.New(name).Funcs(templateFuncs).ParseFS(assets.Files,
			"templates/layout.html", "templates/icons.html", "templates/tree.html", "templates/charts.html", "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", name, err)
		}
		pages[name] = t
	}
	return pages, nil
}

type treeArgs struct {
	Nodes   []*wiki.Node
	Current string
}

var templateFuncs = template.FuncMap{
	"treeArgs":  func(nodes []*wiki.Node, current string) treeArgs { return treeArgs{nodes, current} },
	"cardArgs":  func(c card, v view) cardArgs { return cardArgs{c, v} },
	"hasPrefix": strings.HasPrefix,
	"aiMark":    func(t *aiTarget, v view) aiMarkArgs { return aiMarkArgs{T: t, V: v} },
	"genRadios": func(name, legend string, c []genChoice, v view) genRadiosArgs {
		return genRadiosArgs{Name: name, Legend: legend, Choices: c, V: v}
	},
	// placeKind and placeStep split a photo place like "step-3" for its label.
	"placeKind":      func(p string) string { k, _, _ := strings.Cut(p, "-"); return k },
	"placeStep":      func(p string) string { _, n, _ := strings.Cut(p, "-"); return n },
	"stars":          starRow,
	"starsArgs":      func(n int, v view) starsArgs { return starsArgs{N: n, V: v} },
	"starFilterArgs": func(l []starLink, v view) starFilterArgs { return starFilterArgs{Links: l, V: v} },
	"tagFilterArgs":  func(l []tagLink, v view) tagFilterArgs { return tagFilterArgs{Links: l, V: v} },
}

type tagFilterArgs struct {
	Links []tagLink
	V     view
}

type starFilterArgs struct {
	Links []starLink
	V     view
}

type starsArgs struct {
	N int
	V view
}

// star is one of a rating's five stars; On when it is filled.
type star struct {
	N  int
	On bool
}

// starRow is the five stars of a rating.
func starRow(rating int) []star {
	row := make([]star, maxStars)
	for i := range row {
		row[i] = star{N: i + 1, On: i < rating}
	}
	return row
}

// hashFS names the assets of a release: the release and every static file,
// so a new release gets new URLs even where only the server changed how it
// serves them.
func hashFS(fsys fs.FS, release string) (string, error) {
	h := sha256.New()
	h.Write([]byte(release + "\n"))
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		h.Write([]byte(p))
		h.Write(b)
		return err
	})
	return hex.EncodeToString(h.Sum(nil))[:12], err
}

// Handler returns the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.Auth.Routes(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, "ok") })
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheForever(s.staticFiles())))
	mux.HandleFunc("GET /sw.js", s.serviceWorker)
	mux.HandleFunc("GET /manifest.webmanifest", s.manifest)
	app := http.NewServeMux()
	s.routes(app)
	mux.Handle("/", s.Auth.RequireUser(app))
	return securityHeaders(mux)
}

func (s *Server) routes(mux *http.ServeMux) {
	s.shellRoutes(mux)
	s.wikiRoutes(mux)
	s.notesRoutes(mux)
	s.todoRoutes(mux)
	s.taskRoutes(mux)
	s.kitchenRoutes(mux)
	s.adminRoutes(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { s.notFound(w, r) })
}

const csp = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; " +
	"object-src 'none'; base-uri 'none'; frame-ancestors 'none'"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// moduleImport is a relative import between Kanso's own scripts.
var moduleImport = regexp.MustCompile(`from '\./([A-Za-z0-9_-]+\.js)'`)

// staticFiles serves the static files; scripts get their imports versioned
// like the page's own links, so a cached module never outlives its release.
func (s *Server) staticFiles() http.Handler {
	files := http.FileServerFS(s.static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".js") {
			files.ServeHTTP(w, r)
			return
		}
		src, err := fs.ReadFile(s.static, r.URL.Path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(moduleImport.ReplaceAll(src, []byte("from './$1?v="+s.version+"'")))
	})
}

// cacheForever serves files with a long cache lifetime and hides directories.
func cacheForever(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		next.ServeHTTP(w, r)
	})
}
