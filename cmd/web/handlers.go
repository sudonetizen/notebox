package main

import (
	"fmt"
	"errors"
	"strconv"
	"net/http"

	"notebox/internal/models"
	"notebox/internal/validator"
) 

type noteCreateForm struct {
	Title string 
	Content string 
	Expires int
	validator.Validator
}

type userSignupForm struct {
	Name string `form:"name"`
	Email string `form:"email"` 
	Password string `form:"password"`
	validator.Validator `form:"-"`
}

type userLoginForm struct {
	Email string  
	Password string 
	validator.Validator 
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
	}

	form.CheckField(validator.NotBlank(form.Title), "title", "blank title") 
	form.CheckField(validator.MaxChars(form.Title, 100), "title", "more than 100 chars") 
	form.CheckField(validator.NotBlank(form.Content), "content", "blank content") 
	form.CheckField(validator.PermittedValue(form.Expires, 1, 7, 365), "expires", "expire duration should be 1 or 7 or 365 days") 

	if !form.Valid() {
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

	app.sessionManager.Put(r.Context(), "yesnote", "note created") 

	http.Redirect(w, r, fmt.Sprintf("/note/view/%d", id), http.StatusSeeOther)
}


func (app *application) userSignup(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r) 
	data.Form = userSignupForm{} 
	app.render(w, r, http.StatusOK, "signup.tmpl", data) 
}


func (app *application) userSignupPost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm() 
	if err != nil {
		app.clientError(w, http.StatusBadRequest) 
		return 
	}

	form := userSignupForm{
		Name: r.PostForm.Get("name"),
		Email: r.PostForm.Get("email"),
		Password: r.PostForm.Get("password"),
	}

	form.CheckField(validator.NotBlank(form.Name), "name", "blank name")
	form.CheckField(validator.NotBlank(form.Email), "email", "blank email")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "invalid email") 
	form.CheckField(validator.NotBlank(form.Password), "password", "blank password")
	form.CheckField(validator.MinChars(form.Password, 8), "password", "less than 8 chars")

	if !form.Valid() {
		data := app.newTemplateData(r) 
		data.Form = form 
		app.render(w, r, http.StatusUnprocessableEntity, "signup.tmpl", data) 
	}

	err = app.users.Insert(form.Name, form.Email, form.Password) 
	if err != nil {
		if errors.Is(err, models.ErrDupEmail) {
			form.AddFieldError("email", "used email") 			
			data := app.newTemplateData(r) 
			data.Form = form 
			app.render(w, r, http.StatusUnprocessableEntity, "signup.tmpl", data) 
		} else {
			app.serverError(w, r, err) 
		}

		return 
	}

	app.sessionManager.Put(r.Context(), "yesnote", "sign up success") 

	http.Redirect(w, r, "/user/login", http.StatusSeeOther) 
}


func (app *application) userLogin (w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r) 
	data.Form = userLoginForm{} 
	app.render(w, r, http.StatusOK, "login.tmpl", data) 
}


func (app *application) userLoginPost (w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm() 
	if err != nil {
		app.clientError(w, http.StatusBadRequest) 
		return 
	}

	form := userLoginForm{
		Email: r.PostForm.Get("email"),
		Password: r.PostForm.Get("password"),
	} 

	form.CheckField(validator.NotBlank(form.Email), "email", "blank email")	
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "invalid email") 
	form.CheckField(validator.NotBlank(form.Password), "password", "blank password")

	if !form.Valid() {
		data := app.newTemplateData(r) 
		data.Form = form 
		app.render(w, r, http.StatusUnprocessableEntity, "login.tmpl", data) 
		return 
	}	

	id, err := app.users.Authenticate(form.Email, form.Password) 
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError("incorrect email or password") 
			data := app.newTemplateData(r) 	
			data.Form = form 
			app.render(w, r, http.StatusUnprocessableEntity, "login.tmpl", data) 
		} else {
			app.serverError(w, r, err) 	
		}
		return 
	}

	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err) 
		return 
	}

	app.sessionManager.Put(r.Context(), "authenticatedUserId", id) 
	http.Redirect(w, r, "/note/create", http.StatusSeeOther) 
}


func (app *application) userLogoutPost (w http.ResponseWriter, r *http.Request) {
	err := app.sessionManager.RenewToken(r.Context()) 
	if err != nil {
		app.serverError(w, r, err) 
		return 
	}

	app.sessionManager.Remove(r.Context(), "authenticatedUserId") 
	app.sessionManager.Put(r.Context(), "yesnote", "logged out") 

	http.Redirect(w, r, "/", http.StatusSeeOther) 
}


func (app *application) isAuthenticated(r *http.Request) bool {
	return app.sessionManager.Exists(r.Context(), "authenticatedUserId") 
}
