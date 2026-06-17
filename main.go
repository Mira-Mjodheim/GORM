package main

import (
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/postgres"
)

func main() {
	dsn := "host=localhost user=gorm password=gorm dbname=gorm port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt: true,
	})
	if err != nil {
		panic(err)
	}

	tx := db.Begin()
	// Execute queries within the transaction
	tx.Rollback()
	// Subsequent queries should not use stale prepared statements
	db.Find(&[]interface{}{})
	fmt.Println("Hello, Bounty Hunter!")
}
