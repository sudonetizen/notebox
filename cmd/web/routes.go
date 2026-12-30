package main

import (
	"net/http"
	
	"notebox/ui"
)


func (app *application) routes() http.Handler {
	// server mux and file server 
	mux := http.NewServeMux()
	//fileServer := http.FileServer(http.Dir("./ui/static/"))
	//mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))
	mux.Handle("GET /static/", http.FileServerFS(ui.Files))
	mux.HandleFunc("GET /ping", ping) 

	
	// handle and handle functions 

	// mux.HandleFunc("GET /{$}", app.home)
	// mux.HandleFunc("GET /note/view/{id}", app.noteView)
	// mux.HandleFunc("GET /note/create", app.noteCreate)
	// mux.HandleFunc("POST /note/create", app.noteCreatePost)

	// no auth required 
	mux.Handle("GET /{$}", app.sessionManager.LoadAndSave(noSurf(app.authenticate(http.HandlerFunc(app.home)))))
	mux.Handle("GET /note/view/{id}", app.sessionManager.LoadAndSave(noSurf(app.authenticate(http.HandlerFunc(app.noteView)))))

	mux.Handle("GET /user/signup", app.sessionManager.LoadAndSave(noSurf(app.authenticate(http.HandlerFunc(app.userSignup)))))
	mux.Handle("POST /user/signup", app.sessionManager.LoadAndSave(noSurf(app.authenticate(http.HandlerFunc(app.userSignupPost)))))
	mux.Handle("GET /user/login", app.sessionManager.LoadAndSave(noSurf(app.authenticate(http.HandlerFunc(app.userLogin)))))
	mux.Handle("POST /user/login", app.sessionManager.LoadAndSave(noSurf(app.authenticate(http.HandlerFunc(app.userLoginPost)))))

	// auth required 
	mux.Handle("GET /note/create/", app.sessionManager.LoadAndSave(noSurf(app.authenticate(app.requireAuthentication(http.HandlerFunc(app.noteCreate))))))
	mux.Handle("POST /note/create/", app.sessionManager.LoadAndSave(noSurf(app.authenticate(app.requireAuthentication(http.HandlerFunc(app.noteCreatePost))))))

	mux.Handle("POST /user/logout", app.sessionManager.LoadAndSave(noSurf(app.authenticate(app.requireAuthentication(http.HandlerFunc(app.userLogoutPost))))))

	return app.recoverPanic(app.logRequest(commonHeaders(mux))) 
}
