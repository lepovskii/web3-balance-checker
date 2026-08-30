package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"web3-balance-checker/services"
)

type BalanceHandler struct {
	web3Service  *services.Web3Service
	cacheService *services.CacheService
}

func NewBalanceHandler(web3Service *services.Web3Service, cacheService *services.CacheService) *BalanceHandler {
	return &BalanceHandler{
		web3Service:  web3Service,
		cacheService: cacheService,
	}
}

func (h *BalanceHandler) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	address := r.URL.Query().Get("address")
	if address == "" {
		http.Error(w, "Parameter 'address' is required", http.StatusBadRequest)
		return
	}

	cachedBalance, found := h.cacheService.Get(address, 30*time.Second)
	if found {
		respondWithJSON(w, address, cachedBalance, "CACHE")
		return
	}

	ethBalance, err := h.web3Service.GetBalance(address)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.cacheService.Set(address, ethBalance)
	respondWithJSON(w, address, ethBalance, "BLOCKCHAIN")
}

func respondWithJSON(w http.ResponseWriter, address string, balance float64, source string) {
	response := map[string]interface{}{
		"success":  true,
		"address":  address,
		"balance":  balance,
		"currency": "ETH",
		"source":   source,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
