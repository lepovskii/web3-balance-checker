package main

import (
	"log"
	"net/http"

	"web3-balance-checker/handlers"
	"web3-balance-checker/services"
)

func main() {
	// Using Ankr public RPC which is generally more stable than Cloudflare
	rpcURL := "https://ethereum-rpc.publicnode.com"

	web3Service, err := services.NewWeb3Service(rpcURL)
	if err != nil {
		log.Fatalf("Failed to initialize Web3 Service: %v", err)
	}

	cacheService := services.NewCacheService()
	balanceHandler := handlers.NewBalanceHandler(web3Service, cacheService)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to the Web3 Balance Checker API!\n\nTry accessing:\n/api/balance?address=0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045"))
	})

	http.HandleFunc("/api/balance", balanceHandler.HandleGetBalance)

	port := ":8080"
	log.Printf("Server is ready and listening on port %s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server stopped unexpectedly: %v", err)
	}
}

