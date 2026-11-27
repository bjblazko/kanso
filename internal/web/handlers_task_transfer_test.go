// SPDX-License-Identifier: Apache-2.0

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/bjblazko/kanso/internal/tasks"
)

func TestTaskTransfer(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna", false)
	fam := familyBoardID(t, ts)
	tk := addTask(t, ts, "anna", tasks.New{Title: "Fenster putzen"})
	if _, body := get(t, anna, ts.URL+taskURL(tk)); !strings.Contains(body, `href="`+taskURL(tk)+`/transfer"`) {
		t.Fatal("no Verschieben in the toolbar")
	}
	_, page := get(t, anna, ts.URL+taskURL(tk)+"/transfer")
	for _, want := range []string{`name="board" value="` + fam + `"`, `value="` + tk.Board + `" checked`, "Familie"} {
		if !strings.Contains(page, want) {
			t.Errorf("transfer page: missing %q", want)
		}
	}
	resp, _ := postTaskForm(t, ts, anna, taskURL(tk)+"/transfer", url.Values{"board": {fam}}, "")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/tasks/b/"+fam+"/"+tk.Meta.ID {
		t.Fatalf("transfer: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if got, err := ts.deps.Tasks.Get(taskActor(ts, "anna"), fam, tk.Meta.ID); err != nil || got.Meta.Title != "Fenster putzen" {
		t.Fatalf("not on the family board: %v", err)
	}
}

func TestTaskTransferRefused(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna", false)
	carla := ts.client(t, "carla", "Carla", false)
	tk := addTask(t, ts, "anna", tasks.New{Title: "Privat"})
	_, _ = get(t, carla, ts.URL+"/tasks") // carla's own board exists now
	bs, _ := ts.deps.Tasks.Boards(taskActor(ts, "carla"))
	if resp, _ := postTaskForm(t, ts, anna, taskURL(tk)+"/transfer", url.Values{"board": {bs[0].ID}}, ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("onto someone else's private board: %d", resp.StatusCode)
	}
	if resp, _ := get(t, carla, ts.URL+taskURL(tk)+"/transfer"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("carla opens anna's transfer page: %d", resp.StatusCode)
	}
}
