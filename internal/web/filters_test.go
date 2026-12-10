// SPDX-License-Identifier: Apache-2.0

package web

import (
	"net/http/httptest"
	"testing"
)

func TestFiltersRoundTrip(t *testing.T) {
	r := httptest.NewRequest("GET", "/search?q=+curry+&tag=Scharf&tag=schnell&type=recipe&stars=4", nil)
	f := filtersFrom(r)
	if f.Query != "curry" || len(f.Tags) != 2 || f.Tags[0] != "scharf" || !f.OnlyRecipes || f.Stars != 4 {
		t.Fatalf("%+v", f)
	}
	if got := f.searchURL(); got != "/search?q=curry&stars=4&tag=scharf&tag=schnell&type=recipe" {
		t.Errorf("search %s", got)
	}
	if got := f.kitchenURL(); got != "/recipes?q=curry&stars=4&tag=scharf&tag=schnell" {
		t.Errorf("kitchen %s", got)
	}
	if got := (filters{}).kitchenURL(); got != "/recipes" {
		t.Errorf("empty kitchen %s", got)
	}
}

func TestFiltersStars(t *testing.T) {
	for _, raw := range []string{"0", "6", "-1", "x", ""} {
		if f := filtersFrom(httptest.NewRequest("GET", "/recipes?stars="+raw, nil)); f.Stars != 0 {
			t.Errorf("%q gave %d", raw, f.Stars)
		}
	}
	f := filters{Tags: []string{"scharf"}, Stars: 4}
	if !f.accepts([]string{"scharf", "rot"}, 5) || f.accepts([]string{"scharf"}, 3) || f.accepts(nil, 5) {
		t.Error("accepts")
	}
	links := starLinks(f, filters.kitchenURL)
	if len(links) != 3 || links[0].N != 3 || links[0].Href != "/recipes?stars=3&tag=scharf" {
		t.Fatalf("%+v", links)
	}
	if !links[1].Pressed || links[1].Href != "/recipes?tag=scharf" { // pressing the chosen one clears it
		t.Errorf("%+v", links[1])
	}
}

func TestFiltersWithout(t *testing.T) {
	r := httptest.NewRequest("GET", "/recipes?tag=schnell&not=Backen&not=s%C3%BC%C3%9F", nil)
	f := filtersFrom(r)
	if len(f.Without) != 2 || f.Without[0] != "backen" {
		t.Fatalf("%+v", f)
	}
	if got := f.kitchenURL(); got != "/recipes?not=backen&not=s%C3%BC%C3%9F&tag=schnell" {
		t.Errorf("kitchen %s", got)
	}
	if !f.accepts([]string{"schnell"}, 0) || f.accepts([]string{"schnell", "backen"}, 0) || f.accepts([]string{"backen"}, 0) {
		t.Error("accepts")
	}
}

func TestFilterLinksIncludeAndExclude(t *testing.T) {
	f := filters{Tags: []string{"schnell"}, Without: []string{"backen"}}
	links := filterLinks([]string{"schnell", "backen", "deftig", "schnell"}, f, filters.kitchenURL)
	byName := map[string]tagLink{}
	for _, l := range links {
		byName[l.Name] = l
	}
	if len(links) != 3 {
		t.Fatalf("%+v", links)
	}
	want := map[string]tagLink{
		// name: switches "with" on or off; "ohne" switches "without" on or off; never both
		"backen":  {Name: "backen", Excluded: true, Href: "/recipes?tag=schnell&tag=backen", NotHref: "/recipes?tag=schnell"},
		"deftig":  {Name: "deftig", Href: "/recipes?not=backen&tag=schnell&tag=deftig", NotHref: "/recipes?not=backen&not=deftig&tag=schnell"},
		"schnell": {Name: "schnell", Pressed: true, Href: "/recipes?not=backen", NotHref: "/recipes?not=backen&not=schnell"},
	}
	for n, w := range want {
		if byName[n] != w {
			t.Errorf("%s:\n got %+v\nwant %+v", n, byName[n], w)
		}
	}
}
