package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
)

type OrderRequest struct {
	UserId  string `json:"userId"`
	Product string `json:"product"`
}

type OrderResponse struct {
	Success bool `json:"success"`
	OrderId int  `json:"orderId"`
}

func createOrder(w http.ResponseWriter, r *http.Request) {

	var req OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	log.Printf("Creating order for user: %s, product: %s\n", req.UserId, req.Product)

	response := OrderResponse{
		Success: true,
		OrderId: rand.Intn(1000),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func main() {
	http.HandleFunc("/orders", createOrder)
	log.Println("Order Service running on Port:5001")
	log.Fatal(http.ListenAndServe(":5001", nil))
}
