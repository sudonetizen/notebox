package main

import (
	"fmt"
	"errors"
	"strconv"
	"strings"
	"net/http"
	"unicode/utf8"
	"notebox/internal/models"
) 


func (app *application) home(w http.ResponseWriter, r *http.Request) {
	notes, err := app.notes.Latest() 
	if err != nil {
		app.serverError(w, r, err)
		return 
	}

	data := app.newTemplateData(r) 
	data.Notes = notes 

	app.render(w, r, http.StatusOK, "home.tmpl", data)
}

func (app *application) noteView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return 
	}	

	note, err := app.notes.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.NotFound(w, r)
		} else {
			app.serverError(w, r, err)
		}
		return 
	}

	data := app.newTemplateData(r) 
	data.Note = note 

	app.render(w, r, http.StatusOK, "view.tmpl", data)
}

func (app *application) noteCreate(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r) 

	app.render(w, r, http.StatusOK, "create.tmpl", data) 
}

func (app *application) noteCreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm() 
	if err != nil {
		app.clientError(w, http.StatusBadRequest) 
		return 
	}

	title := r.PostForm.Get("title") 
	content := r.PostForm.Get("content") 

	expires, err := strconv.Atoi(r.PostForm.Get("expires")) 
	if err != nil {
		app.clientError(w, http.StatusBadRequest) 
	}

	fieldErrors := map[string]string{} 

	if strings.TrimSpace(title) == "" {
		fieldErrors["title"] = "blank title" 
	} else if utf8.RuneCountInString(title) > 100 {
		fieldErrors["title"] = "more than 100 chars" 
	}

	if strings.TrimSpace(content) == "" {
		fieldErrors["content"] = "blank content" 
	} 

	if expires != 1 && expires != 7 && expires != 365 {
		fieldErrors["expires"] = "expire duration should be 1 or 7 or 365 days"
	}

	if len(fieldErrors) > 0 {
		fmt.Fprint(w, fieldErrors) 
		return 
	}

	id, err := app.notes.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, r, err)
		return 
	}

	http.Redirect(w, r, fmt.Sprintf("/note/view/%d", id), http.StatusSeeOther)
}

