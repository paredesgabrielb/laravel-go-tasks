package tasks

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPRequestSetup(t *testing.T) {
	body := bytes.NewBufferString(`{"title":"Probar handler"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	if req.Method != http.MethodPost {
		t.Fatalf("Esperaba el metodo POST, obtuve %s", req.Method)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Esperaba el codigo de estado 200, obtuve %d", rec.Code)
	}

}
