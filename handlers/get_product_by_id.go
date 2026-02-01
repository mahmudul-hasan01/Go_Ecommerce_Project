package handlers

import (
	"go-backend/product"
	"go-backend/util"
	"net/http"
	"strconv"
)

func GetProductById(w http.ResponseWriter, r *http.Request) {

	productId := r.PathValue("id")

	id, err := strconv.Atoi(productId)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
	}

	for _, product := range product.ProductList {
		if product.ID == id {
			util.SendData(w, product)
			return
		}
	}

	util.SendData(w, "Product not found")
}
