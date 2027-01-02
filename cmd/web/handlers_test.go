package main 

import (
	"io"
	"bytes"
	"testing"
	"net/http"
	"net/http/httptest"

	"notebox/internal/assert" 
)


func TestPing(t *testing.T) {
	rr := httptest.NewRecorder() 

	r, err := http.NewRequest(http.MethodGet, "/", nil) 
	if err != nil {
		t.Fatal(err) 
	}

	ping(rr, r) 

	rs := rr.Result() 

	assert.Equal(t, rs.StatusCode, http.StatusOK) 

	defer rs.Body.Close() 
	body, err := io.ReadAll(rs.Body) 
	if err != nil {
		t.Fatal(err) 
	}

	body = bytes.TrimSpace(body) 
	assert.Equal(t, string(body), "ok") 
} 

func TestPingE2E(t *testing.T) {
	app := newTestApplication(t) 

	ts := newTestServer(t, app.routes())
	defer ts.Close() 

	code, _, body := ts.get(t, "/ping")

	assert.Equal(t, code, http.StatusOK) 
	assert.Equal(t, body, "ok") 
}


func TestNoteView(t *testing.T) {
	app := newTestApplication(t) 

	ts := newTestServer(t, app.routes())
	defer ts.Close()

	tests := []struct {
		name string 
		urlPath string 
		wantCode int 
		wantBody string 
	}{ 

	{
		name: "valid id",
		urlPath: "/note/view/1", 
		wantCode: http.StatusOK, 
		wantBody: "mock content" , 
	},
	{
		name: "invalid id",
		urlPath: "/note/view/2", 
		wantCode: http.StatusNotFound, 
	},
	{
		name: "negative id",
		urlPath: "/note/view/-2", 
		wantCode: http.StatusNotFound, 
	},
	{
		name: "decimal id",
		urlPath: "/note/view/-2.12", 
		wantCode: http.StatusNotFound, 
	},
	{
		name: "string id",
		urlPath: "/note/view/one", 
		wantCode: http.StatusNotFound, 
	},
	{
		name: "empty id",
		urlPath: "/note/view/", 
		wantCode: http.StatusNotFound, 
	},

	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, body := ts.get(t, tt.urlPath) 

			assert.Equal(t, code, tt.wantCode) 

			if tt.wantBody != "" {
				assert.StringContains(t, body, tt.wantBody) 
			}
		})
	}

}
