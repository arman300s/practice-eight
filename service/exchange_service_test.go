package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetRateSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/convert" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"base":"USD","target":"EUR","rate":0.92}`)
	}))
	defer ts.Close()

	svc := NewExchangeService(ts.URL)

	rate, err := svc.GetRate("USD", "EUR")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if rate != 0.92 {
		t.Fatalf("expected rate 0.92, got: %v", rate)
	}
}

func TestGetRateAPIBusinessError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid currency pair"}`)
	}))
	defer ts.Close()

	svc := NewExchangeService(ts.URL)

	_, err := svc.GetRate("AAA", "BBB")
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "api error: invalid currency pair" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetRateMalformedJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `Internal Server Error`)
	}))
	defer ts.Close()

	svc := NewExchangeService(ts.URL)

	_, err := svc.GetRate("USD", "EUR")
	if err == nil {
		t.Fatal("expected decode error")
	}
}

func TestGetRateTimeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"base":"USD","target":"EUR","rate":0.92}`)
	}))
	defer ts.Close()

	svc := NewExchangeService(ts.URL)
	svc.Client.Timeout = 50 * time.Millisecond

	_, err := svc.GetRate("USD", "EUR")
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestGetRateUnexpectedStatus500(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"base":"USD","target":"EUR","rate":0}`)
	}))
	defer ts.Close()

	svc := NewExchangeService(ts.URL)

	_, err := svc.GetRate("USD", "EUR")
	if err == nil {
		t.Fatal("expected status error")
	}
	if err.Error() != "unexpected status: 500" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetRateEmptyBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	svc := NewExchangeService(ts.URL)

	_, err := svc.GetRate("USD", "EUR")
	if err == nil {
		t.Fatal("expected decode error for empty body")
	}
}

