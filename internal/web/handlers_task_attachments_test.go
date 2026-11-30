// SPDX-License-Identifier: Apache-2.0

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/bjblazko/kanso/internal/tasks"
)

func TestTaskAttachmentUploadAndServe(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna", false)
	ben := ts.client(t, "ben", "Ben", false)
	tk := addTask(t, ts, "anna", tasks.New{Title: "Tasche"})
	resp, out := uploadTo(t, ts, anna, taskURL(tk), "Bon.txt", "hallo")
	if resp.StatusCode != http.StatusOK || out["markdown"] == "" || out["name"] != "bon.txt" {
		t.Fatalf("upload: %d %v", resp.StatusCode, out)
	}
	if resp, body := get(t, anna, ts.URL+taskURL(tk)+"/attachments/bon.txt"); resp.StatusCode != http.StatusOK || body != "hallo\n" { // get reads line by line
		t.Fatalf("serve: %d %q", resp.StatusCode, body)
	}
	if resp, _ := get(t, ben, ts.URL+taskURL(tk)+"/attachments/bon.txt"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ben sees anna's private file: %d", resp.StatusCode)
	}
	if resp, _ := uploadTo(t, ts, ben, taskURL(tk), "x.txt", "x"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("ben uploads to anna's task: %d", resp.StatusCode)
	}
}

func TestTaskEditOffersUpload(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna", false)
	tk := addTask(t, ts, "anna", tasks.New{Title: "Tasche"})
	_, body := get(t, anna, ts.URL+taskURL(tk)+"/edit")
	if !strings.Contains(body, `data-upload-url="`+taskURL(tk)+`/attachments"`) || !strings.Contains(body, `id="file"`) {
		t.Fatalf("no upload in editor:\n%s", body)
	}
}

func TestTaskAttachmentListAndDelete(t *testing.T) {
	ts := newTestServer(t)
	anna := ts.client(t, "anna", "Anna", false)
	ben := ts.client(t, "ben", "Ben", false)
	tk := addTask(t, ts, "anna", tasks.New{Title: "Tasche"})
	uploadTo(t, ts, anna, taskURL(tk), "quittung.pdf", "%PDF")
	_, body := get(t, anna, ts.URL+taskURL(tk))
	for _, want := range []string{`href="` + taskURL(tk) + `/attachments/quittung.pdf"`, `action="` + taskURL(tk) + `/attachments/quittung.pdf/delete"`} {
		if !strings.Contains(body, want) {
			t.Errorf("task page: missing %q", want)
		}
	}
	if resp, _ := postTaskForm(t, ts, ben, taskURL(tk)+"/attachments/quittung.pdf/delete", url.Values{}, ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("ben deletes anna's file: %d", resp.StatusCode)
	}
	resp, _ := postTaskForm(t, ts, anna, taskURL(tk)+"/attachments/quittung.pdf/delete", url.Values{}, "")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != taskURL(tk) {
		t.Fatalf("delete: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, _ := get(t, anna, ts.URL+taskURL(tk)+"/attachments/quittung.pdf"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("deleted file still served: %d", resp.StatusCode)
	}
}
