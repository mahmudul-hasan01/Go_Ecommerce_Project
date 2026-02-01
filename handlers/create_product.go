package handlers

import (
	"encoding/json"
	"fmt"
	"go-backend/product"
	"go-backend/util"
	"net/http"
)

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	// hanndlePreflight(w, r)
	var newProduct product.Product

	err := json.NewDecoder(r.Body).Decode(&newProduct)

	if err != nil {
		fmt.Println(err)
	}

	newProduct.ID = len(product.ProductList) + 1

	product.ProductList = append(product.ProductList, newProduct)

	util.SendData(w, product.ProductList)

}
