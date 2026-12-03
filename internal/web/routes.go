// SPDX-License-Identifier: Apache-2.0

package web

import "net/http"

// shellRoutes registers the start page, search, licenses and the person's own settings.
func (s *Server) shellRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /wiki", s.wikiHome)
	mux.HandleFunc("GET /about", s.showAbout)
	mux.HandleFunc("GET /about/licenses", s.showAbout) // older links: the licenses are part of "Über Kanso"
	mux.HandleFunc("POST /me/lang", s.setLang)
	mux.HandleFunc("GET /me/shared", s.sharedPage)
	mux.HandleFunc("GET /me/menu", s.menuPage)
	mux.HandleFunc("GET /focus", s.focusPage)
	mux.HandleFunc("POST /focus/note", s.focusNote)
	mux.HandleFunc("GET /care", s.carePage)
	mux.HandleFunc("GET /care/between", s.careBetween)
	mux.HandleFunc("GET /care/sos", s.careSOS)
	mux.HandleFunc("GET /care/me", s.careMe)
	mux.HandleFunc("GET /care/settings", s.careSettings)
	mux.HandleFunc("GET /care/sounds", s.careSounds)
	mux.HandleFunc("POST /care/between/note", s.careBetweenNote)
	mux.HandleFunc("GET /care/{id}", s.careExercise)
	mux.HandleFunc("GET /care/m/{id}", s.careMeditation)
	mux.HandleFunc("GET /care/m/{id}/clips", s.careMeditationClips)
	mux.HandleFunc("POST /care/own", s.careOwnAdd)
	mux.HandleFunc("POST /care/own/{id}/delete", s.careOwnDelete)
	mux.HandleFunc("POST /care/{id}/note", s.careNote)
	mux.HandleFunc("GET /reports", s.reportsIndex)
	mux.HandleFunc("GET /reports/{tab}", s.reportsPage)
	mux.HandleFunc("GET /avatar/{sub}", s.avatar)
	mux.HandleFunc("GET /search", s.search)
}

// wikiRoutes registers spaces and their pages.
func (s *Server) wikiRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /s/{space}", s.showSpace)
	mux.HandleFunc("GET /s/{space}/settings", s.spaceSettings)
	mux.HandleFunc("POST /s/{space}/settings", s.updateSpaceSettings)
	mux.HandleFunc("GET /s/{space}/delete", s.deleteSpaceForm)
	mux.HandleFunc("POST /s/{space}/delete", s.deleteSpace)
	mux.HandleFunc("GET /s/{space}/new", s.newPageForm)
	mux.HandleFunc("POST /s/{space}/new", s.createPage)
	mux.HandleFunc("GET /p/{id}", s.showPage)
	mux.HandleFunc("POST /api/preview", s.preview)
	mux.HandleFunc("GET /p/{id}/edit", s.editPage)
	mux.HandleFunc("POST /p/{id}", s.savePage)
	mux.HandleFunc("POST /p/{id}/lock/heartbeat", s.heartbeat)
	mux.HandleFunc("POST /p/{id}/lock/break", s.breakLock)
	mux.HandleFunc("GET /p/{id}/history", s.showHistory)
	mux.HandleFunc("GET /p/{id}/history/{hash}", s.showRevision)
	mux.HandleFunc("POST /p/{id}/history/{hash}/restore", s.restoreRevision)
	mux.HandleFunc("POST /p/{id}/attachments", s.uploadAttachment)
	mux.HandleFunc("GET /p/{id}/attachments/{name}", s.serveAttachment)
	mux.HandleFunc("POST /p/{id}/attachments/{name}/delete", s.deleteAttachment)
	mux.HandleFunc("GET /p/{id}/move", s.movePageForm)
	mux.HandleFunc("POST /p/{id}/move", s.movePage)
	mux.HandleFunc("GET /p/{id}/share", s.pageShare)
	mux.HandleFunc("POST /p/{id}/share", s.updatePageShare)
	mux.HandleFunc("GET /p/{id}/delete", s.confirmDeletePage)
	mux.HandleFunc("POST /p/{id}/delete", s.deletePage)
}

// notesRoutes registers private notes.
func (s *Server) notesRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /notes", s.listNotes)
	mux.HandleFunc("GET /notes/new", s.newNoteForm)
	mux.HandleFunc("GET /notes/token", s.noteToken)
	mux.HandleFunc("POST /notes", s.createNote)
	mux.HandleFunc("GET /notes/{id}", s.showNote)
	mux.HandleFunc("GET /notes/{id}/edit", s.editNote)
	mux.HandleFunc("POST /notes/{id}", s.saveNote)
	mux.HandleFunc("POST /notes/{id}/attachments", s.uploadNoteAttachment)
	mux.HandleFunc("GET /notes/{id}/attachments/{name}", s.serveNoteAttachment)
	mux.HandleFunc("GET /notes/{id}/promote", s.promoteNoteForm)
	mux.HandleFunc("POST /notes/{id}/promote", s.promoteNote)
	mux.HandleFunc("GET /notes/{id}/task", s.noteTaskForm)
	mux.HandleFunc("POST /notes/{id}/task", s.noteToTask)
	mux.HandleFunc("GET /notes/{id}/delete", s.confirmDeleteNote)
	mux.HandleFunc("POST /notes/{id}/delete", s.deleteNote)
}

// todoRoutes registers to-do lists.
func (s *Server) todoRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", s.todosPage)
	mux.HandleFunc("GET /todos/{id}", s.todosPage)
	mux.HandleFunc("GET /todos/{id}/share", s.shareTodoForm)
	mux.HandleFunc("POST /todos/{id}/share", s.shareTodo)
	mux.HandleFunc("GET /todos/{id}/delete", s.confirmDeleteTodo)
	mux.HandleFunc("POST /todos/{id}/delete", s.deleteTodo)
	mux.HandleFunc("GET /api/todos", s.apiTodos)
	mux.HandleFunc("POST /api/todos/sync", s.syncTodos)
}

// taskRoutes registers boards and tasks.
func (s *Server) taskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /tasks", s.tasksHome)
	mux.HandleFunc("GET /tasks/new", s.newTaskForm)
	mux.HandleFunc("POST /tasks", s.createTask)
	mux.HandleFunc("GET /tasks/b/{board}", s.showBoard)
	mux.HandleFunc("GET /tasks/t/{task}", s.findTaskByID)
	mux.HandleFunc("GET /tasks/b/{board}/{task}", s.showTask)
	mux.HandleFunc("GET /tasks/b/{board}/{task}/edit", s.editTask)
	mux.HandleFunc("POST /tasks/b/{board}/{task}", s.saveTask)
	mux.HandleFunc("POST /tasks/b/{board}/{task}/claim", s.claimTask)
	mux.HandleFunc("POST /tasks/b/{board}/{task}/move", s.moveTask)
	mux.HandleFunc("GET /tasks/b/{board}/{task}/transfer", s.transferForm)
	mux.HandleFunc("POST /tasks/b/{board}/{task}/transfer", s.transferTask)
	mux.HandleFunc("POST /tasks/b/{board}/{task}/attachments", s.uploadTaskAttachment)
	mux.HandleFunc("GET /tasks/b/{board}/{task}/attachments/{name}", s.serveTaskAttachment)
	mux.HandleFunc("POST /tasks/b/{board}/{task}/attachments/{name}/delete", s.deleteTaskAttachment)
	mux.HandleFunc("GET /tasks/b/{board}/{task}/delete", s.confirmDeleteTask)
	mux.HandleFunc("POST /tasks/b/{board}/{task}/delete", s.deleteTask)
}

// adminRoutes registers administration (admins only, checked in the handlers).
func (s *Server) adminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/spaces/new", s.newSpaceForm)
	mux.HandleFunc("POST /admin/spaces/new", s.createSpace)
	mux.HandleFunc("GET /admin/spaces", s.adminSpaces)
	mux.HandleFunc("POST /admin/spaces", s.claimSpace)
	mux.HandleFunc("GET /admin/groups", s.groupsPage)
	mux.HandleFunc("POST /admin/groups", s.updateGroups)
	mux.HandleFunc("GET /admin/boards", s.boardsPage)
	mux.HandleFunc("POST /admin/boards", s.updateBoards)
	mux.HandleFunc("GET /admin/mealplans", s.mealplansAdmin)
	mux.HandleFunc("POST /admin/mealplans", s.updateMealplans)
	mux.HandleFunc("GET /admin/ai", s.aiAdmin)
	mux.HandleFunc("POST /admin/ai", s.updateAI)
}

// kitchenRoutes registers recipes: the kitchen and the cook view (ADR-010).
func (s *Server) kitchenRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /recipes", s.kitchen)
	mux.HandleFunc("GET /recipes/new", s.newRecipeForm)
	mux.HandleFunc("GET /recipes/import", s.importForm)
	mux.HandleFunc("POST /recipes/import", s.importRecipe)
	mux.HandleFunc("POST /recipes/import/create", s.createImported)
	mux.HandleFunc("GET /recipes/generate", s.generateForm)
	mux.HandleFunc("POST /recipes/generate", s.generateRecipe)
	mux.HandleFunc("POST /recipes/new", s.createRecipe)
	mux.HandleFunc("POST /recipes/cookbook", s.createCookbook)
	mux.HandleFunc("GET /recipes/{id}/cook", s.cookRecipe)
	mux.HandleFunc("POST /recipes/{id}/cooked", s.markCooked)
	mux.HandleFunc("POST /recipes/{id}/rating", s.rateRecipe)
	mux.HandleFunc("GET /recipes/{id}/shop", s.shopRecipe)
	mux.HandleFunc("POST /recipes/{id}/shop", s.addToList)
	mux.HandleFunc("GET /recipes/{id}/plan", s.planRecipeForm)
	mux.HandleFunc("POST /recipes/{id}/plan", s.planRecipe)
	mux.HandleFunc("GET /mealplan", s.mealplanHome)
	mux.HandleFunc("GET /mealplan/{plan}", s.mealplanWeek)
	mux.HandleFunc("GET /mealplan/{plan}/add", s.addMealForm)
	mux.HandleFunc("POST /mealplan/{plan}/add", s.addMeal)
	mux.HandleFunc("GET /mealplan/{plan}/shop", s.planShop)
	mux.HandleFunc("POST /mealplan/{plan}/shop", s.addPlanToList)
	mux.HandleFunc("GET /mealplan/{plan}/remove", s.removeMealForm)
	mux.HandleFunc("POST /mealplan/{plan}/remove", s.removeMeal)
}
