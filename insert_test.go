package main

import (
	"database/sql"
	"log"
	"testing"

	_ "github.com/lib/pq"
)

var testDB *sql.DB

func init() {
	var err error
	testDB, err = sql.Open("postgres", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	testDB.SetMaxOpenConns(20)
	testDB.SetMaxIdleConns(10)
}

func BenchmarkSequential(b *testing.B) {
	records := generateRecords(5000)
	for i := 0; i < b.N; i++ {
		saveSequential(testDB, records)
	}
}

func BenchmarkConcurrent(b *testing.B) {
	records := generateRecords(5000)
	for i := 0; i < b.N; i++ {
		saveConcurrently(testDB, records, 10)
	}
}

func BenchmarkBulk(b *testing.B) {
	records := generateRecords(5000)
	for i := 0; i < b.N; i++ {
		saveBulk(testDB, records)
	}
}
