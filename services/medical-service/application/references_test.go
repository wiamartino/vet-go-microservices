package application

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPReferences(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		switch r.URL.Path {
		case "/api/v1/pets/1", "/api/v1/veterinarians/10":
			w.WriteHeader(http.StatusOK)
		case "/api/v1/pets/500":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	refs := NewHTTPReferences(srv.URL, srv.URL)

	requireNoErr(t, refs.CheckPet(1, "Bearer abc"))
	if gotAuth != "Bearer abc" || gotPath != "/api/v1/pets/1" {
		t.Fatalf("forwarded auth %q to %q", gotAuth, gotPath)
	}
	requireNoErr(t, refs.CheckVeterinarian(10, ""))
	if gotPath != "/api/v1/veterinarians/10" {
		t.Fatalf("veterinarian looked up at %q", gotPath)
	}

	requireStatus(t, refs.CheckPet(2, ""), http.StatusBadRequest)
	requireStatus(t, refs.CheckVeterinarian(2, ""), http.StatusBadRequest)
	requireStatus(t, refs.CheckPet(500, ""), http.StatusBadGateway)

	srv.Close()
	requireStatus(t, refs.CheckPet(1, ""), http.StatusBadGateway)
}
