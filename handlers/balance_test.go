package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"fmt"

	"web3-balance-checker/services"
)

func TestHandleGetBalance(t *testing.T) {
	rpcURL := "https://ethereum-rpc.publicnode.com"
	web3Service, err := services.NewWeb3Service(rpcURL)
	if err != nil {
		t.Fatalf("Failed to init Web3: %v", err)
	}
	cacheService := services.NewCacheService()
	handler := NewBalanceHandler(web3Service, cacheService)

	tests := []struct {
		name           string
		url            string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Valid Address",
			url:            "/api/balance?address=0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045",
			expectedStatus: http.StatusOK,
			expectedBody:   "\"success\":true",
		},
		{
			name:           "Missing Address",
			url:            "/api/balance",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Parameter 'address' is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", tc.url, nil)
			if err != nil {
				t.Fatal(err)
			}
			rr := httptest.NewRecorder()
			handler.HandleGetBalance(rr, req)
			
			if status := rr.Code; status != tc.expectedStatus {
				fmt.Printf("ERROR BODY: %s\n", rr.Body.String())
				t.Errorf("Handler salah merespons status code: dapat %v seharusnya %v", status, tc.expectedStatus)
			}
			if !strings.Contains(rr.Body.String(), tc.expectedBody) {
				t.Errorf("Handler salah merespons isi body: teks tidak mengandung %v", tc.expectedBody)
			}
		})
	}
}

