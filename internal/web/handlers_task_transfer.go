// SPDX-License-Identifier: Apache-2.0

package web

import (
	"errors"
	"net/http"

	"github.com/bjblazko/kanso/internal/tasks"
)

type taskTransfer struct {
	Task   tasks.Task
	Boards []boardTab
}

// seesBoards counts the boards the person sees: their own and their groups'.
func (s *Server) seesBoards(r *http.Request) int {
	bs, err := s.Tasks.Boards(s.actor(r))
	if err != nil {
		return 0
	}
	return len(bs)
}

// transferForm asks which board a task should move to; only boards the person sees are offered.
func (s *Server) transferForm(w http.ResponseWriter, r *http.Request) {
	t, ok := s.taskFor(w, r)
	if !ok {
		return
	}
	bs, err := s.Tasks.Boards(s.actor(r))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	v := s.newView(r, "", nil)
	d := taskTransfer{Task: t}
	for _, b := range bs {
		d.Boards = append(d.Boards, boardTab{ID: b.ID, Name: boardName(v, b), Current: b.ID == t.Board})
	}
	v.Title, v.Data, v.Here = v.T("tasks.transfer_title", t.Meta.Title), d, tasksHere
	s.render(w, r, http.StatusOK, "task_transfer", v)
}

// transferTask moves a task, its attachments with it, to another board the person sees.
func (s *Server) transferTask(w http.ResponseWriter, r *http.Request) {
	t, ok := s.taskFor(w, r)
	if !ok {
		return
	}
	moved, err := s.Tasks.Move(s.actor(r), t.Board, t.Meta.ID, r.PostFormValue("board"))
	switch {
	case errors.Is(err, tasks.ErrNotFound):
		s.notFound(w, r)
	case err != nil:
		s.serverError(w, r, err)
	default:
		http.Redirect(w, r, taskPath(moved), http.StatusSeeOther)
	}
}
