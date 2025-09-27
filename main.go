package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"

	_ "github.com/lib/pq"
)

type Record struct {
	ID    int
	Name  string
	Value string
}

var db *sql.DB

func main() {
	// Setup DB connection
	var err error
	db, err = sql.Open("postgres", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)

	// Start pprof
	go func() {
		fmt.Println("pprof running at :6060")
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	// Simulate API records
	records := generateRecords(5000)

	// Run scenarios
	saveSequential(db, records)
	saveConcurrently(db, records, 10)
	saveBulk(db, records)

	fmt.Println("Done. Check pprof at http://localhost:6060/debug/pprof/")
}

func generateRecords(n int) []Record {
	records := make([]Record, n)
	for i := 0; i < n; i++ {
		records[i] = Record{ID: i, Name: fmt.Sprintf("Name%d", i), Value: "Value"}
	}
	return records
}
