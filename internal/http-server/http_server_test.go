package http_server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"configcheck/internal/analyzer"
	"configcheck/internal/model"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(New(analyzer.NewDefault()).Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestCheckFindsProblems(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Post(ts.URL+"/check", "application/json",
		bytes.NewReader([]byte(`{"log":{"level":"debug"}}`)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ожидался 200, получено %d", resp.StatusCode)
	}

	var problems []model.Problem
	if err := json.NewDecoder(resp.Body).Decode(&problems); err != nil {
		t.Fatal(err)
	}

	found := false
	for _, p := range problems {
		if p.Rule == "debug-log" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("не найдена проблема debug-log в %+v", problems)
	}
}

func TestCheckSafeConfig(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Post(ts.URL+"/check", "application/json",
		bytes.NewReader([]byte(`{"log":{"level":"info"}}`)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var problems []model.Problem
	if err := json.NewDecoder(resp.Body).Decode(&problems); err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("ожидалось 0 проблем, получено: %+v", problems)
	}
}

func TestCheckEmptyBody(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Post(ts.URL+"/check", "application/json", bytes.NewReader(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидался 400, получено %d", resp.StatusCode)
	}
}

func TestCheckInvalidBody(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Post(ts.URL+"/check", "application/json",
		bytes.NewReader([]byte(`{not valid`)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидался 400, получено %d", resp.StatusCode)
	}
}

func TestCheckMethodNotAllowed(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Get(ts.URL + "/check")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("ожидался 405, получено %d", resp.StatusCode)
	}
}

func TestHealth(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ожидался 200, получено %d", resp.StatusCode)
	}
}
