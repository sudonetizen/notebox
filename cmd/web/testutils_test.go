package main 

import (
	"io"
	"time"
	"bytes"
	"testing"
	"log/slog"
	"net/http" 
	"net/http/httptest" 
	"net/http/cookiejar" 

	"github.com/alexedwards/scs/v2" 
	"notebox/internal/models/mocks"
)

type testServer struct {
	*httptest.Server 
}


func newTestApplication(t *testing.T) *application {
	templateCache, err := newTemplateCache()
	if err != nil {
		t.Fatal(err) 
	}

	sessionManager := scs.New() 
	sessionManager.Lifetime = 12 * time.Hour 
	sessionManager.Cookie.Secure = true 

	return &application{
		logger: slog.New(slog.DiscardHandler),
		notes: &mocks.NoteModel{},
		users: &mocks.UserModel{},
		templateCache: templateCache, 
		sessionManager: sessionManager, 
	}
}


func newTestServer(t *testing.T, h http.Handler) *testServer {
	ts := httptest.NewTLSServer(h) 

	jar, err := cookiejar.New(nil) 
	if err != nil {
		t.Fatal(err) 
	}

	ts.Client().Jar = jar 

	ts.Client().CheckRedirect = func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse } 

	return &testServer{ts} 
}


func (ts *testServer) get(t *testing.T, urlPath string) (int, http.Header, string) {
	rs, err := ts.Client().Get(ts.URL + urlPath) 
	if err != nil {
		t.Fatal(err) 
	}

	defer rs.Body.Close() 
	body, err := io.ReadAll(rs.Body) 
	if err != nil {
		t.Fatal(err) 
	}
	body = bytes.TrimSpace(body) 

	return rs.StatusCode, rs.Header, string(body) 

}
