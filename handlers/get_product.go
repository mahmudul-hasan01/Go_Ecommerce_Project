package handlers

import (
	"go-backend/product"
	"go-backend/util"
	"net/http"
)

func GetProduct(w http.ResponseWriter, r *http.Request) {
	util.SendData(w, product.ProductList)
}
