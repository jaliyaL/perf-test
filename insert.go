package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// 1. Sequential insert
func saveSequential(db *sql.DB, records []Record) {
	start := time.Now()
	for _, r := range records {
		_, err := db.Exec("INSERT INTO my_table (id, name, value) VALUES ($1, $2, $3)", r.ID, r.Name, r.Value)
		if err != nil {
			log.Println("Insert error:", err)
		}
	}
	fmt.Println("Sequential insert:", time.Since(start))
}

// 2. Concurrent insert with worker pool
func saveConcurrently(db *sql.DB, records []Record, workers int) {
	start := time.Now()
	jobs := make(chan Record, len(records))
	done := make(chan bool, len(records))

	for i := 0; i < workers; i++ {
		go func() {
			for r := range jobs {
				_, err := db.Exec("INSERT INTO my_table (id, name, value) VALUES ($1, $2, $3)", r.ID, r.Name, r.Value)
				if err != nil {
					log.Println("Insert error:", err)
				}
				done <- true
			}
		}()
	}

	for _, r := range records {
		jobs <- r
	}
	close(jobs)

	for i := 0; i < len(records); i++ {
		<-done
	}
	fmt.Println("Concurrent insert:", time.Since(start))
}

// 3. Bulk insert inside transaction
func saveBulk(db *sql.DB, records []Record) {
	start := time.Now()
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}

	stmt, err := tx.Prepare("INSERT INTO my_table (id, name, value) VALUES ($1, $2, $3)")
	if err != nil {
		log.Fatal(err)
	}

	for _, r := range records {
		_, err = stmt.Exec(r.ID, r.Name, r.Value)
		if err != nil {
			log.Println("Insert error:", err)
		}
	}

	stmt.Close()
	tx.Commit()

	fmt.Println("Bulk insert:", time.Since(start))
}
