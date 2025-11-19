package main

import (
	"log"
	"net/http"

	_ "github.com/pritpalkaur/go-api-demo/docs"
	"github.com/pritpalkaur/go-api-demo/products"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	http.Handle("/swagger/", httpSwagger.WrapHandler)
	http.HandleFunc("/products", products.GetProducts)
	http.HandleFunc("/products/create", products.CreateProduct)
	http.HandleFunc("/products/update", products.UpdateProduct)
	http.HandleFunc("/products/delete", products.DeleteProduct)

	log.Println("API running at http://localhost:8080/products")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
