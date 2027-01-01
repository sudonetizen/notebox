package main

import (
	"os"
	"flag"
	"time" 
	"log/slog"
	"net/http"
	"crypto/tls"
	"database/sql"
	"html/template"
	"notebox/internal/models"

	"github.com/joho/godotenv" 
	"github.com/alexedwards/scs/mysqlstore" 
	"github.com/alexedwards/scs/v2" 
	_"github.com/go-sql-driver/mysql"
) 


// application struct 
type application struct {
	logger *slog.Logger 
	notes models.NoteModelInterface 
	users models.UserModelInterface 
	templateCache map[string]*template.Template 
	sessionManager *scs.SessionManager 
}


func main() {
	// vars 
	godotenv.Load()
	usr := os.Getenv("USR")
	pss := os.Getenv("PSS")


	// flags
	addr := flag.String("addr", ":4000", "http network address")
	dsn := flag.String("dsn", usr+":"+pss+"@/notebox?parseTime=true", "mysql data source name")
	flag.Parse()


	// logger 
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))


	// db
	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()


	// templ cache 
	templateCache, err := newTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1) 
	}

	
	// session mngr 
	sessionManager := scs.New() 
	sessionManager.Store = mysqlstore.New(db) 
	sessionManager.Lifetime = 12 * time.Hour 
	sessionManager.Cookie.Secure = true 

	
	// int application struct 
	app := &application{
		logger: logger,
		notes: &models.NoteModel{DB: db}, 
		users: &models.UserModel{DB: db}, 
		templateCache: templateCache, 
		sessionManager: sessionManager, 
	}


	logger.Info("starting server", "addr", *addr)

	// tls config 
	tlsConfig := &tls.Config{
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256}, 
	}

	
	// server struct 
	srv := &http.Server{
		Addr: *addr,
		Handler: app.routes(), 
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelError), 
		TLSConfig: tlsConfig, 
		IdleTimeout: time.Minute,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second, 
	}


	// listen and serve 
	err = srv.ListenAndServeTLS("./tls/cert.pem", "./tls/key.pem")
	logger.Error(err.Error())
	os.Exit(1)
}


// openDB func
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err 
	}
	
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err 
	}
	
	return db, nil 
}

