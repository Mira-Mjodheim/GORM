package gorm

import (
	"database/sql"
	"errors"
)

// DB is the main entry point for GORM operations
type DB struct {
	*sql.DB
	// Other fields...
}

// Begin begins a transaction
func (db *DB) Begin() *Tx {
	tx := &Tx{DB: db}
	// Start transaction logic...
	return tx
}

// Tx represents a transaction
type Tx struct {
	*DB
}

// Rollback rolls back the transaction
func (tx *Tx) Rollback() error {
	// Begin rollback logic...
	err := tx.DB.Rollback()
	if err != nil {
		return err
	}
	// Clean up prepared statements created in this transaction
	tx.PreparedStmtDB.Clear()
	return nil
}

// PreparedStmtDB manages prepared statements
type PreparedStmtDB struct {
	// Map of prepared statements
	preparedStmts map[string]*sql.Stmt
}

// Clear clears the prepared statement cache
func (psdb *PreparedStmtDB) Clear() {
	for _, stmt := range psdb.preparedStmts {
		stmt.Close()
	}
	psdb.preparedStmts = make(map[string]*sql.Stmt)
}
