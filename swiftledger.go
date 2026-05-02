package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

type Transaction struct {
	ID                    string     `json:"id"`
	ClientID              string     `json:"client_id"`
	Amount                float64    `json:"amount"`
	Currency              string     `json:"currency"`
    BeneficiarySortCode   string     `json:"beneficiary_sort_code"`
	BeneficiaryAccount    string     `json:"beneficiary_account"` 
	IdempotencyKey        string     `json:"idempotency_key"`
	Reference             string     `json:"reference"`
	Status                string     `json:"status"` 
}

// create the APIResponse struct

type APIResponse struct {
	Success     bool           `json:"success"`
	Data        interface{}    `json:"data,omitempty"`
	Error       string         `json:"error,omitempty"`
} 


// mock database slice 
var transactions = make(map[string]Transaction)
var idempotencyStore = make(map[string]string)


func validateTransaction(t Transaction) error {
	if t.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}
	if t.Amount <= 0 || t.Amount > 250000 {
		return fmt.Errorf("invalid amount")
	}
	if t.Currency != "GBP" {
		return fmt.Errorf("only GBP supported")
	}
	if t.BeneficiaryAccount == "" {
		return fmt.Errorf("Beneficiary account required")
	}
	if t.IdempotencyKey == "" {
		return fmt.Errorf("idempotency_key required")
	}
	return nil
}


func isActiveClient(clientID string) (bool, error) {
	// Mock active clients
	activeClients := map[string]bool{
		"CLNT_HB": true,
		"CLNT_XYZ": true,
	}

	active, exists := activeClients[clientID]
	if !exists {
		return false, nil
	}

	return active, nil
}

func formatSortCode(s string) string {
	re := regexp.MustCompile(`\D`)
	digits := re.ReplaceAllString(s, "")

	// Pad to 6 digits if needed 
	for len(digits) < 6 {
		digits = "0" + digits
	}

	// Trim to exactly 6 digits 
	if len(digits) > 6 {
		digits = digits[:6]
	}

	// Formats as XX-XX-XX
	return fmt.Sprintf("%s-%s-%s", digits[0:2], digits[2:4], digits[4:6])
}


func createTransaction(_ *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		var t Transaction
		err := json.NewDecoder(r.Body).Decode(&t)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{false, nil, "invalid jason"})
			return
		}

		// validate input
		if err := validateTransaction(t); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{false, nil, err.Error()})
			return
		}

		// check indempotency
		if existingID, ok := idempotencyStore[t.IdempotencyKey]; ok {
			json.NewEncoder(w).Encode(APIResponse{
				true,
				transactions[existingID],
				"",
			})
			return			
		}
		// Check client active
		active, err := isActiveClient(t.ClientID) 
		if err != nil || !active {
			json.NewEncoder(w).Encode(APIResponse{false, nil, "inactive client"})
			return
		} 

		// Create Transaction
		t.ID = uuid.New().String()
		t.Status = "PENDING"
		t.BeneficiarySortCode = formatSortCode(t.BeneficiarySortCode)
		
		transactions[t.ID] = t
		idempotencyStore[t.IdempotencyKey] = t.ID

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(APIResponse{true, t, ""})
			
	}	
}


func getTransaction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		id := mux.Vars(r)["id"]

		txn, exists := transactions[id]
		if !exists {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(APIResponse{false, nil, "transaction not found"})
			return
		}
		json.NewEncoder(w).Encode(APIResponse{true, txn, ""})
	}
}

func retryTransaction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		id := mux.Vars(r)["id"]

		txn, exists := transactions[id]
		if !exists {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(APIResponse{false, nil, "transaction not found"})
			return
		}

		if txn.Status == "SETTLED" {
			json.NewEncoder(w).Encode(APIResponse{false, nil, "already settled"})
			return
		}

		// Simulate retry
		txn.Status = "RETRIED"
		transactions[id] = txn

		json.NewEncoder(w).Encode(APIResponse{true, txn, ""})
	}
}


var db *sql.DB

func main() {

	

	//var err error

	//db, err = sql.Open("postgres", "your-connection-string")
	//if err != nil {
	//	log.Fatal(err)
	//}

	//defer db.Close()

	//router := mux.NewRouter().StrictSlash(true)
	r := mux.NewRouter()

    v1 := r.PathPrefix("/v1").Subrouter()

    v1.HandleFunc("/transactions", createTransaction(nil)).Methods("POST")
	
    v1.HandleFunc("/transactions/{id}", getTransaction()).Methods("GET")
    v1.HandleFunc("/transactions/{id}/retry", retryTransaction()).Methods("POST")
    

	fmt.Println("Server is starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
	
	
}