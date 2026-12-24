package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLandingAndPasteFlow(t *testing.T) {
	pastes := testStore(t)
	handler, err := newHandler(pastes, site)
	if err != nil {
		t.Fatal(err)
	}

	landing := httptest.NewRecorder()
	handler.ServeHTTP(landing, httptest.NewRequest(http.MethodGet, "/", nil))
	if landing.Code != http.StatusOK || !strings.Contains(landing.Body.String(), "a pastebin that dies") {
		t.Fatalf("landing response = %d, want the functional paste page", landing.Code)
	}
	if strings.Contains(landing.Body.String(), `id="paste-body"`) {
		t.Fatal("landing should not contain the paste box; it lives on /new")
	}

	newPage := httptest.NewRecorder()
	handler.ServeHTTP(newPage, httptest.NewRequest(http.MethodGet, "/new", nil))
	if newPage.Code != http.StatusOK || !strings.Contains(newPage.Body.String(), "create link") {
		t.Fatalf("new page response = %d, want the paste form", newPage.Code)
	}

	requestBody, err := json.Marshal(createRequest{
		Body:       "hello from the landing page",
		TTLSeconds: 300,
	})
	if err != nil {
		t.Fatal(err)
	}
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/api/pastes", bytes.NewReader(requestBody)))
	if created.Code != http.StatusCreated {
		t.Fatalf("create response = %d: %s", created.Code, created.Body.String())
	}
	var result struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(result.URL, "/l/") {
		t.Fatalf("created URL = %q, want /l/{id}", result.URL)
	}

	link := httptest.NewRecorder()
	handler.ServeHTTP(link, httptest.NewRequest(http.MethodGet, result.URL, nil))
	if link.Code != http.StatusOK || !strings.Contains(link.Body.String(), "copy link") {
		t.Fatalf("link response = %d: %s", link.Code, link.Body.String())
	}

	read := httptest.NewRecorder()
	readURL := strings.Replace(result.URL, "/l/", "/p/", 1)
	handler.ServeHTTP(read, httptest.NewRequest(http.MethodGet, readURL, nil))
	if read.Code != http.StatusOK || !strings.Contains(read.Body.String(), "hello from the landing page") {
		t.Fatalf("read response = %d: %s", read.Code, read.Body.String())
	}

	tombstone := httptest.NewRecorder()
	handler.ServeHTTP(tombstone, httptest.NewRequest(http.MethodGet, "/p/does-not-exist", nil))
	if tombstone.Code != http.StatusOK || !strings.Contains(tombstone.Body.String(), "never existed") {
		t.Fatalf("unknown link response = %d: %s", tombstone.Code, tombstone.Body.String())
	}
}

func TestLinkScreenDoesNotConsumeBurnPaste(t *testing.T) {
	pastes := testStore(t)
	handler, err := newHandler(pastes, site)
	if err != nil {
		t.Fatal(err)
	}
	requestBody := `{"body":"read me once","ttl_seconds":300,"burn_after_read":true}`
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/api/pastes", strings.NewReader(requestBody)))
	if created.Code != http.StatusCreated {
		t.Fatalf("create response = %d: %s", created.Code, created.Body.String())
	}
	var result struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(result.URL, "/l/")
	var expiresBefore int64
	if err := pastes.db.QueryRow(`SELECT expires_at FROM pastes WHERE id = ?`, id).Scan(&expiresBefore); err != nil {
		t.Fatal(err)
	}

	link := httptest.NewRecorder()
	handler.ServeHTTP(link, httptest.NewRequest(http.MethodGet, result.URL, nil))
	if !strings.Contains(link.Body.String(), "first opener sees it once") {
		t.Fatalf("link page does not explain burn mode: %s", link.Body.String())
	}
	var expiresAfter int64
	if err := pastes.db.QueryRow(`SELECT expires_at FROM pastes WHERE id = ?`, id).Scan(&expiresAfter); err != nil {
		t.Fatal(err)
	}
	if expiresAfter != expiresBefore {
		t.Fatalf("opening share screen changed expiry: before=%d after=%d", expiresBefore, expiresAfter)
	}
	var state string
	if err := pastes.db.QueryRow(`SELECT state FROM pastes WHERE id = ?`, id).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "live" {
		t.Fatalf("share screen changed burn paste state to %q", state)
	}

	readURL := strings.Replace(result.URL, "/l/", "/p/", 1)
	firstRead := httptest.NewRecorder()
	handler.ServeHTTP(firstRead, httptest.NewRequest(http.MethodGet, readURL, nil))
	if !strings.Contains(firstRead.Body.String(), "read me once") {
		t.Fatalf("first read did not return paste: %s", firstRead.Body.String())
	}
	secondRead := httptest.NewRecorder()
	handler.ServeHTTP(secondRead, httptest.NewRequest(http.MethodGet, readURL, nil))
	if !strings.Contains(secondRead.Body.String(), "burned after its first read") {
		t.Fatalf("second read did not return burned tombstone: %s", secondRead.Body.String())
	}
}

func TestCreateAcceptsCustomExpiry(t *testing.T) {
	pastes := testStore(t)
	handler, err := newHandler(pastes, site)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"body":"text","ttl_seconds":7777}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/pastes", strings.NewReader(body)))
	if response.Code != http.StatusCreated {
		t.Fatalf("custom expiry response = %d: %s", response.Code, response.Body.String())
	}
}

func TestCreateRejectsUnsupportedExpiry(t *testing.T) {
	pastes := testStore(t)
	handler, err := newHandler(pastes, site)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"body":"text","ttl_seconds":42}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/pastes", strings.NewReader(body)))
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "choose an expiry") {
		t.Fatalf("create response = %d: %s", response.Code, response.Body.String())
	}
}

func TestAPIJSONAndCORS(t *testing.T) {
	t.Setenv("CORS_ORIGIN", "https://idle-paste.vercel.app")
	pastes := testStore(t)
	handler, err := newHandler(pastes, site)
	if err != nil {
		t.Fatal(err)
	}

	preflight := httptest.NewRecorder()
	preflightReq := httptest.NewRequest(http.MethodOptions, "/api/pastes", nil)
	preflightReq.Header.Set("Origin", "https://idle-paste.vercel.app")
	handler.ServeHTTP(preflight, preflightReq)
	if preflight.Code != http.StatusNoContent || preflight.Header().Get("Access-Control-Allow-Origin") != "https://idle-paste.vercel.app" {
		t.Fatalf("preflight = %d, allow-origin = %q", preflight.Code, preflight.Header().Get("Access-Control-Allow-Origin"))
	}

	requestBody := `{"body":"api text","ttl_seconds":300}`
	created := httptest.NewRecorder()
	createReq := httptest.NewRequest(http.MethodPost, "/api/pastes", strings.NewReader(requestBody))
	createReq.Header.Set("Origin", "https://idle-paste.vercel.app")
	handler.ServeHTTP(created, createReq)
	if created.Code != http.StatusCreated || created.Header().Get("Access-Control-Allow-Origin") != "https://idle-paste.vercel.app" {
		t.Fatalf("create = %d: %s", created.Code, created.Body.String())
	}
	var result struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(result.URL, "/l/")

	link := httptest.NewRecorder()
	handler.ServeHTTP(link, httptest.NewRequest(http.MethodGet, "/api/pastes/"+id+"/link", nil))
	var linkData map[string]any
	if err := json.Unmarshal(link.Body.Bytes(), &linkData); err != nil {
		t.Fatal(err)
	}
	if linkData["state"] != "live" || linkData["share_url"] != "/p/"+id {
		t.Fatalf("link JSON = %v", linkData)
	}

	read := httptest.NewRecorder()
	handler.ServeHTTP(read, httptest.NewRequest(http.MethodGet, "/api/pastes/"+id, nil))
	var readData map[string]any
	if err := json.Unmarshal(read.Body.Bytes(), &readData); err != nil {
		t.Fatal(err)
	}
	if readData["body"] != "api text" || readData["state"] != "watched" {
		t.Fatalf("read JSON = %v", readData)
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/pastes/does-not-exist", nil))
	var missingData map[string]any
	if err := json.Unmarshal(missing.Body.Bytes(), &missingData); err != nil {
		t.Fatal(err)
	}
	if missingData["state"] != "gone" {
		t.Fatalf("missing JSON = %v", missingData)
	}
}
