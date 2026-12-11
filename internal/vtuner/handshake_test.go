package vtuner

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer() *Server {
	return &Server{
		BaseURL: "http://denon.vtuner.com",
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	testServer().Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// The receiver opens the Internet Radio menu with ?token=0 and expects an
// <EncryptedToken> grant. Answering with a directory page leaves the menu
// empty - this is the regression the handshake exists for.
func TestLoginHandshakeReturnsEncryptedToken(t *testing.T) {
	rec := get(t, "/setupapp/denon/asp/BrowseXML/loginXML.asp?token=0")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<EncryptedToken>") {
		t.Fatalf("missing EncryptedToken grant, body = %q", body)
	}
	if strings.Contains(body, "<ListOfItems>") {
		t.Fatalf("handshake must not answer with a directory page, body = %q", body)
	}
}

// Every other /setupapp browse path is directory navigation and must still get
// the menu, not the grant.
func TestSetupAppBrowseReturnsDirectory(t *testing.T) {
	for _, path := range []string{
		"/setupapp/denon/asp/BrowseXML/loginXML.asp",
		"/setupapp/denon/asp/BrowseXML/loginXML.asp?token=1794308737",
		"/setupapp/Yamaha/asp/BrowseXML/navXML.asp?token=0ab",
	} {
		rec := get(t, path)
		body := rec.Body.String()
		if !strings.Contains(body, "<ListOfItems>") {
			t.Errorf("%s: missing ListOfItems, body = %q", path, body)
		}
		if strings.Contains(body, "<EncryptedToken>") {
			t.Errorf("%s: answered with the login grant instead of a directory", path)
		}
	}
}
