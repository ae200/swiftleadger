package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/gorilla/mux"
	"strings"
)

func setupTestData() {
	transactions = make(map[string]Transaction)

	transactions["f33375ca-ae2a-473c-8005-7e443047680c"] = Transaction{
		ID:       "f33375ca-ae2a-473c-8005-7e443047680c",
		ClientID: "CLNT_HB",
		Status:   "PENDING",
	}
}

func TestGetTransaction(t *testing.T) {
	setupTestData()

	req := httptest.NewRequest("GET", "/v1/transactions/f33375ca-ae2a-473c-8005-7e443047680c", nil)
	rr := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/v1/transactions/{id}", getTransaction())

	router.ServeHTTP(rr, req)

	// ✅ Check status code
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 but got %d", rr.Code)
	}

	// ✅ Check response body
	body := rr.Body.String()

	if !strings.Contains(body, "f33375ca-ae2a-473c-8005-7e443047680c") {
		t.Errorf("expected response to contain transaction ID")
	}

	if !strings.Contains(body, "PENDING") {
		t.Errorf("expected status to be PENDING")
	}
}
