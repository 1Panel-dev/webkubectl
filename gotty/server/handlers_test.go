package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestKubeAPIErrorResponses(t *testing.T) {
	server := &Server{}
	tests := []struct {
		name    string
		handler http.HandlerFunc
		method  string
		body    string
		status  int
		message string
	}{
		{"config method", server.handleKubeConfigApi, http.MethodGet, "", http.StatusMethodNotAllowed, "Method Not Allowed"},
		{"config malformed JSON", server.handleKubeConfigApi, http.MethodPost, `{`, http.StatusNotAcceptable, "Invalid Request Body"},
		{"config missing value", server.handleKubeConfigApi, http.MethodPost, `{}`, http.StatusNotAcceptable, "Invalid Kube Config"},
		{"config invalid base64", server.handleKubeConfigApi, http.MethodPost, `{"kubeConfig":"not base64!"}`, http.StatusNotAcceptable, "Invalid Base64 Content"},
		{"token method", server.handleKubeTokenApi, http.MethodGet, "", http.StatusMethodNotAllowed, "Method Not Allowed"},
		{"token malformed JSON", server.handleKubeTokenApi, http.MethodPost, `{`, http.StatusNotAcceptable, "Invalid Request Body"},
		{"token missing server", server.handleKubeTokenApi, http.MethodPost, `{}`, http.StatusNotAcceptable, "Invalid ApiServer"},
		{"token missing value", server.handleKubeTokenApi, http.MethodPost, `{"apiServer":"https://example.invalid"}`, http.StatusNotAcceptable, "Invalid Bearer Token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/", strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			tt.handler.ServeHTTP(w, r)

			response := w.Result()
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.status == http.StatusMethodNotAllowed && response.Header.Get("Allow") != http.MethodPost {
				t.Errorf("Allow = %q, want %q", response.Header.Get("Allow"), http.MethodPost)
			}
			var got ApiResponse
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if want := (ApiResponse{Message: tt.message}); got != want {
				t.Errorf("response = %+v, want %+v", got, want)
			}
		})
	}
}
