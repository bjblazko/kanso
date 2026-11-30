// SPDX-License-Identifier: Apache-2.0

package web

import (
	"strings"
	"testing"

	"github.com/bjblazko/kanso/internal/tasks"
)

func TestCardShowsClaimantAvatar(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna", false)
	ts.client(t, "ben", "Ben Becker", false)
	fam := familyBoardID(t, ts)
	c := addTask(t, ts, "anna", tasks.New{Board: fam, Title: "Hof fegen"})
	if _, err := ts.deps.Tasks.Claim(taskActor(ts, "ben"), fam, c.Meta.ID, true); err != nil {
		t.Fatal(err)
	}
	_, body := get(t, anna, ts.URL+"/tasks/b/"+fam)
	if strings.Contains(body, "face-initials") {
		t.Error("cards show no initials any more")
	}
	for _, want := range []string{`class="face" title="Ben Becker"`} {
		if !strings.Contains(body, want) {
			t.Errorf("board: missing %q", want)
		}
	}
	if _, body := get(t, anna, ts.URL+taskURL(c)); !strings.Contains(body, `title="Ben Becker"`) {
		t.Error("task page: no avatar with full name")
	}
}

func TestCardShowsAuthorAvatarWhenUnclaimed(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna Becker", false)
	tk := addTask(t, ts, "anna", tasks.New{Title: "Zählerstand melden"})
	_, body := get(t, anna, ts.URL+"/tasks/b/"+tk.Board)
	for _, want := range []string{`class="face" title="Anna Becker"`, `<span class="visually-hidden">von Anna Becker</span>`} {
		if !strings.Contains(body, want) {
			t.Errorf("board: missing %q", want)
		}
	}
	if _, body := get(t, anna, ts.URL+taskURL(tk)); !strings.Contains(body, `title="Anna Becker"`) {
		t.Error("task page: no author avatar")
	}
}
