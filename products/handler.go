package products

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/joho/godotenv"
)

// @title Products API
// @version 1.0
// @description API to fetch product data from SQL Server
// @host localhost:8080
// @BasePath /
// @Summary Get all products
// @Produce json
// @Success 200 {array} Product
// @Router /products [get]
func GetProducts(w http.ResponseWriter, r *http.Request) {
	_ = godotenv.Load()
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s",
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT Id, Name, Price FROM dbo.Products")
	if err != nil {
		http.Error(w, "Query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.Id, &p.Name, &p.Price); err != nil {
			http.Error(w, "Row scan failed", http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

// @Summary Create a new product
// @Description Adds a new product to the database
// @Accept json
// @Produce json
// @Param product body Product true "Product to create"
// @Success 201 {object} Product
// @Router /products/create [post]
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	_ = godotenv.Load()
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s",
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("INSERT INTO dbo.Products (Name, Price) VALUES (@p1, @p2)", p.Name, p.Price)
	if err != nil {
		http.Error(w, "Insert failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

// @Summary Update an existing product
// @Description Updates product details by ID
// @Accept json
// @Produce json
// @Param id query int true "Product ID"
// @Param product body Product true "Updated product"
// @Success 200 {object} Product
// @Router /products/update [put]
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	_ = godotenv.Load()
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s",
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	id := r.URL.Query().Get("id")
	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE dbo.Products SET Name=@p1, Price=@p2 WHERE Id=@p3", p.Name, p.Price, id)
	if err != nil {
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(p)
}

// @Summary Delete a product
// @Description Deletes a product by ID
// @Param id query int true "Product ID"
// @Success 200 {string} string "Product deleted"
// @Router /products/delete [delete]
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	_ = godotenv.Load()
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s",
		os.Getenv("DB_SERVER"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	id := r.URL.Query().Get("id")
	_, err = db.Exec("DELETE FROM dbo.Products WHERE Id=@p1", id)
	if err != nil {
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Product %s deleted", id)
}
