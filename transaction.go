package gorm

import (
	"database/sql"
)

// Tx represents a transaction
type Tx struct {
	*DB
	// transaction specific prepared statements
	preparedStmts map[string]*sql.Stmt
}

// Rollback rolls back the transaction and cleans up transaction-scoped prepared statements
func (tx *Tx) Rollback() error {
	err := tx.DB.Rollback()
	if err != nil {
		return err
	}
	// Clean up transaction-scoped prepared statements
	for _, stmt := range tx.preparedStmts {
		stmt.Close()
	}
	tx.preparedStmts = make(map[string]*sql.Stmt)
	return nil
}

// Commit commits the transaction
func (tx *Tx) Commit() error {
	err := tx.DB.Commit()
	if err != nil {
		return err
	}
	// Move transaction-scoped prepared statements to the global cache or clean up
	return nil
}
