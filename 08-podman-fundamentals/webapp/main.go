package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func connectWithRetry() {
	connStr := "host=postgres-db port=5432 user=postgres password=secret dbname=ecommerce sslmode=disable"

	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				fmt.Println("Connected to database")
				return
			}
		}

		fmt.Println("Database not ready, retrying...")
		time.Sleep(3 * time.Second)
	}

	log.Fatal("Could not connect to database")
}

func loadCSV() {
	file, err := os.Open("/data/products.csv")
	if err != nil {
		log.Println("CSV not found:", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, _ := reader.ReadAll()

	db.Exec(`CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		product_id TEXT,
		name TEXT,
		category TEXT
	)`)

	for i, row := range records {
		if i == 0 {
			continue
		}
		if len(row) < 3 {
			continue
		}

		db.Exec("INSERT INTO products (product_id, name, category) VALUES ($1,$2,$3)",
			row[0], row[1], row[2])
	}

	fmt.Println("CSV data loaded into database")
}

func getProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT product_id, name, category FROM products LIMIT 20")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var products []map[string]string

	for rows.Next() {
		var id, name, category string
		rows.Scan(&id, &name, &category)

		products = append(products, map[string]string{
			"product_id": id,
			"name":       name,
			"category":   category,
		})
	}

	json.NewEncoder(w).Encode(products)
}

func main() {
	connectWithRetry()
	loadCSV()

	http.HandleFunc("/products", getProducts)

	fmt.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
