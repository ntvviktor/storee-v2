package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/utils"
)

type TxIsolationLevel string

const (
	REPEATABLE_READ  TxIsolationLevel = "repeatable read"
	READ_COMMITTED   TxIsolationLevel = "read committed"
	READ_UNCOMMITTED TxIsolationLevel = "read uncommitted"
	SERIALIZABLE     TxIsolationLevel = "serializable"
)

type Database interface {
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type DatabaseWithBeginTx interface {
	Database
	Begin() (*sql.Tx, error)
}

func DoTx(ctx context.Context, db DatabaseWithBeginTx, fn func(Database) error, txIsolationLevel TxIsolationLevel) error {
	id := utils.RandomString(4)
	logInfo := func(msg string) {
		logrus.Infof("[%s:%s] %s", id, txIsolationLevel, msg)
	}

	if txIsolationLevel != "" {
		// REPEATABLE READ is MySQL's default transaction isolation level
		// Ref: https://dev.mysql.com/doc/refman/5.6/en/set-transaction.html
		// Without any SESSION or GLOBAL keyword:
		// The statement applies only to the next single transaction performed within the session.
		setTxLevelQuery := fmt.Sprintf("set transaction isolation level %s", txIsolationLevel)
		_, err := db.ExecContext(ctx, setTxLevelQuery)
		if err != nil {
			return err
		}
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	err = fn(tx)
	if err != nil {
		logInfo("tx.Rollback()")
		rollbackErr := tx.Rollback()
		if rollbackErr != nil {
			err = utils.AppendError(err, rollbackErr)
		}
		return err
	} else {
		return tx.Commit()
	}
}
