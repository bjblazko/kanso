// SPDX-License-Identifier: Apache-2.0

package web

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/bjblazko/kanso/internal/access"
	"github.com/bjblazko/kanso/internal/auth"
	"github.com/bjblazko/kanso/internal/recipes"
	"github.com/bjblazko/kanso/internal/search"
	"github.com/bjblazko/kanso/internal/wiki"
)

// firstPhoto finds the first attached photo in a page's text.
var firstPhoto = regexp.MustCompile(`!\[[^\]]*\]\(attachments/([^)\s]+)\)`)

// recipePhoto is the attachment name of a recipe's photo: its image, else
// the first photo in its text (recipes typed by hand); "" = none.
func recipePhoto(p wiki.Page) string {
	if p.Meta.Image != "" {
		return p.Meta.Image
	}
	if m := firstPhoto.FindStringSubmatch(p.Body); m != nil {
		return m[1]
	}
	return ""
}

// newRecipeServings is what a new recipe starts with.
const newRecipeServings = 4

// recipeRow is one recipe in the kitchen.
type recipeRow struct {
	ID, Title, Space string
	Image            string // attachment name of its photo; "" = none
	Tags             []string
	Time             int
	Rating           int
}

// tagLink is a tag filter with two click fields: Href switches "with this tag"
// on or off, NotHref "without this tag"; Pressed and Excluded say which is on.
type tagLink struct {
	Name, Href, NotHref string
	Pressed, Excluded   bool
}

type kitchenPage struct {
	Rows    []recipeRow
	Tags    []tagLink
	Stars   []starLink // offered once any recipe has stars
	Filters filters
	Any     bool // the person can read at least one recipe
	AI      bool // an AI connection is on: recipes can be generated
}

// visibleRecipes lists every recipe page the person may read, by title.
func (s *Server) visibleRecipes(who access.Principal) []recipeRow {
	g := s.groups()
	var rows []recipeRow
	for _, id := range s.Wiki.IDs() {
		p, ok := s.Wiki.ByID(id)
		if !ok || !p.Meta.IsRecipe() || !access.Can(s.pageRole(who, p.Space, id, g), access.Read) {
			continue
		}
		rows = append(rows, s.rowOf(p))
	}
	sort.Slice(rows, func(i, j int) bool { return strings.ToLower(rows[i].Title) < strings.ToLower(rows[j].Title) })
	return rows
}

func (s *Server) rowOf(p wiki.Page) recipeRow {
	tags := recipes.NormalizeTags(strings.Join(p.Meta.Tags, ",")) // files edited outside Kanso may say "Deftig"
	row := recipeRow{ID: p.Meta.ID, Title: p.Meta.Title, Tags: tags, Time: p.Meta.Time, Space: p.Space, Image: recipePhoto(p), Rating: p.Meta.Rating}
	if sp, ok := s.Spaces.Get(p.Space); ok {
		row.Space = sp.Name
	}
	return row
}

// kitchen lists the recipes; its search is the one search, limited to recipes.
func (s *Server) kitchen(w http.ResponseWriter, r *http.Request) {
	_, who := auth.UserFrom(r.Context())
	all := s.visibleRecipes(who)
	f := filtersFrom(r)
	f.OnlyRecipes = false // the kitchen holds recipes only anyway
	kp := kitchenPage{Filters: f, Any: len(all) > 0, Tags: tagLinks(all, f), AI: s.AI.Load().Ready()}
	if anyRated(all) || f.Stars > 0 {
		kp.Stars = starLinks(f, filters.kitchenURL)
	}
	found := s.recipeMatches(f.Query)
	for _, row := range all {
		if f.accepts(row.Tags, row.Rating) && (found == nil || found[row.ID]) {
			kp.Rows = append(kp.Rows, row)
		}
	}
	v := s.newView(r, "", kp)
	v.Title = v.T("nav.kitchen")
	if cb, ok := s.Spaces.Cookbook(); ok { // who sees the recipes, and for managers where to change it
		a := s.spaceAudience(v, cb)
		if v.Admin || access.Can(s.Spaces.RoleOf(who, cb.Slug, s.groups()), access.ManageSpace) {
			a = a.changeAt(v, "/s/"+cb.Slug+"/settings")
		}
		v.Audience = &a
	}
	s.render(w, r, http.StatusOK, "recipes", v)
}

func anyRated(rows []recipeRow) bool {
	return slices.ContainsFunc(rows, func(r recipeRow) bool { return r.Rating > 0 })
}

// recipeMatches are the recipes the search finds for q; nil means no words, all match.
func (s *Server) recipeMatches(q string) map[string]bool {
	if q == "" {
		return nil
	}
	found := map[string]bool{}
	for _, h := range s.Search.Search(q, func(d search.Doc) bool { return d.Kind == search.KindRecipe }, 1000) {
		found[h.ID] = true
	}
	return found
}

// tagLinks offers every tag of the visible recipes as a link that switches it on or off.
func tagLinks(rows []recipeRow, f filters) []tagLink {
	var names []string
	for _, row := range rows {
		names = append(names, row.Tags...)
	}
	return filterLinks(append(names, f.Without...), f, filters.kitchenURL)
}

// filterLinks makes one tag filter per name (each once, sorted); switching a
// tag on one side takes it off the other. href builds the address.
func filterLinks(names []string, f filters, href func(filters) string) []tagLink {
	names = slices.Compact(slices.Sorted(slices.Values(names)))
	links := make([]tagLink, 0, len(names))
	for _, n := range names {
		with, without := slices.Contains(f.Tags, n), slices.Contains(f.Without, n)
		links = append(links, tagLink{Name: n, Pressed: with, Excluded: without,
			Href:    href(f.withTags(toggle(f.Tags, n, with), drop(f.Without, n))),
			NotHref: href(f.withTags(drop(f.Tags, n), toggle(f.Without, n, without)))})
	}
	return links
}

func toggle(tags []string, t string, on bool) []string {
	if on {
		return drop(tags, t)
	}
	return append(slices.Clone(tags), t)
}

func drop(tags []string, t string) []string {
	return slices.DeleteFunc(slices.Clone(tags), func(x string) bool { return x == t })
}

type newRecipeForm struct {
	Space   string // the cookbook's slug
	Problem string // i18n key of why no recipe can be created here
	Admin   bool   // may create the cookbook when there is none
	Title   string
	Error   string
}

// recipeForm is the form for who, with the cookbook or why it cannot be used.
func (s *Server) recipeForm(who access.Principal) newRecipeForm {
	cb, problem := s.cookbookFor(who)
	return newRecipeForm{Space: cb.Slug, Problem: problem, Admin: who.Admin && problem == "recipe.no_cookbook"}
}

func (s *Server) newRecipeForm(w http.ResponseWriter, r *http.Request) {
	_, who := auth.UserFrom(r.Context())
	v := s.newView(r, "", s.recipeForm(who))
	v.Title = v.T("recipe.new")
	s.render(w, r, http.StatusOK, "recipe_new", v)
}

// createRecipe makes a recipe page from the skeleton and opens its editor.
func (s *Server) createRecipe(w http.ResponseWriter, r *http.Request) {
	u, who := auth.UserFrom(r.Context())
	cb, problem := s.cookbookFor(who) // recipes go to the cookbook, whatever was posted
	if problem != "" {
		s.forbidden(w, r)
		return
	}
	v := s.newView(r, "", nil)
	p, err := s.Wiki.Create(u.Author(), cb.Slug, "", r.PostFormValue("title"))
	if err == nil {
		err = s.Wiki.SaveWith(u.Author(), p.Meta.ID, p.Meta.Title, v.T("recipe.skeleton")+"\n", func(m *wiki.PageMeta) {
			m.Type, m.Servings = wiki.TypeRecipe, newRecipeServings
		})
	}
	switch {
	case errors.Is(err, wiki.ErrNoTitle):
		form := s.recipeForm(who)
		form.Error = v.T(pageErrorKey(err))
		v.Title, v.Data = v.T("recipe.new"), form
		s.render(w, r, http.StatusBadRequest, "recipe_new", v)
	case err != nil:
		s.serverError(w, r, err)
	default:
		http.Redirect(w, r, "/p/"+p.Meta.ID+"/edit", http.StatusSeeOther)
	}
}
