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

type noteCreateForm struct {
	Title string 
	Content string 
	Expires int
	FieldErrors map[string]string 
}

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
	data.Form = noteCreateForm{
		Expires: 365,
	} 

	app.render(w, r, http.StatusOK, "create.tmpl", data) 
}

func (app *application) noteCreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm() 
	if err != nil {
		app.clientError(w, http.StatusBadRequest) 
		return 
	}

	expires, err := strconv.Atoi(r.PostForm.Get("expires")) 
	if err != nil {
		app.clientError(w, http.StatusBadRequest) 
	}

	form := noteCreateForm{
		Title: r.PostForm.Get("title"),
		Content: r.PostForm.Get("content"),
		Expires: expires,
		FieldErrors : map[string]string{},
	}


	if strings.TrimSpace(form.Title) == "" {
		form.FieldErrors["title"] = "blank title" 
	} else if utf8.RuneCountInString(form.Title) > 100 {
		form.FieldErrors["title"] = "more than 100 chars" 
	}

	if strings.TrimSpace(form.Content) == "" {
		form.FieldErrors["content"] = "blank content" 
	} 

	if form.Expires != 1 && form.Expires != 7 && form.Expires != 365 {
		form.FieldErrors["expires"] = "expire duration should be 1 or 7 or 365 days"
	}

	if len(form.FieldErrors) > 0 {
		data := app.newTemplateData(r) 
		data.Form = form 
		app.render(w, r, http.StatusUnprocessableEntity, "create.tmpl", data) 
		return 
	}

	id, err := app.notes.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serverError(w, r, err)
		return 
	}

	http.Redirect(w, r, fmt.Sprintf("/note/view/%d", id), http.StatusSeeOther)
}

