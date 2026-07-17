package infrastructure

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestListStoreCreate(t *testing.T) {
	const (
		name = "Groceries"
	)

	insertListQuery := regexp.QuoteMeta(`
		INSERT INTO shopping_lists (id, name)
		VALUES ($1, $2)
		RETURNING created_at, updated_at
	`)
	insertOwnerQuery := regexp.QuoteMeta(`
		INSERT INTO memberships (
			id,
			list_id,
			user_id,
			role
		)
		VALUES ($1, $2, $3, 'owner')
	`)

	t.Run("creates list successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &ListStore{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(int64(10), int64(20)))
		mock.ExpectExec(insertOwnerQuery).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), ownerID).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		list, err := store.Create(context.Background(), ownerID, name)
		if err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		if list.ID == uuid.Nil {
			t.Fatal("Create() generated an empty list ID")
		}
		if list.Name != name {
			t.Fatalf("list.Name = %q, want %q", list.Name, name)
		}
		if list.CreatedAt != 10 {
			t.Fatalf("list.CreatedAt = %d, want 10", list.CreatedAt)
		}
		if list.UpdatedAt != 20 {
			t.Fatalf("list.UpdatedAt = %d, want 20", list.UpdatedAt)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when begin tx fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &ListStore{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin().WillReturnError(errors.New("begin failed"))

		list, err := store.Create(context.Background(), ownerID, name)
		if err == nil {
			t.Fatal("Create() expected error, got nil")
		}
		if list.ID != uuid.Nil {
			t.Fatal("Create() should return empty list on begin tx failure")
		}
		if got := err.Error(); !strings.Contains(got, "start list creation: begin failed") {
			t.Fatalf("error = %q, want wrapped begin error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when insert list fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &ListStore{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		_, err = store.Create(context.Background(), ownerID, name)
		if err == nil {
			t.Fatal("Create() expected error, got nil")
		}
		if got := err.Error(); !strings.Contains(got, "insert list: insert failed") {
			t.Fatalf("error = %q, want wrapped insert list error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when insert owner fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &ListStore{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(int64(1), int64(2)))
		mock.ExpectExec(insertOwnerQuery).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), ownerID).
			WillReturnError(errors.New("insert owner failed"))
		mock.ExpectRollback()

		_, err = store.Create(context.Background(), ownerID, name)
		if err == nil {
			t.Fatal("Create() expected error, got nil")
		}
		if got := err.Error(); !strings.Contains(got, "insert list owner: insert owner failed") {
			t.Fatalf("error = %q, want wrapped insert owner error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when commit fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &ListStore{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(int64(1), int64(2)))
		mock.ExpectExec(insertOwnerQuery).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), ownerID).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit().WillReturnError(errors.New("commit failed"))

		_, err = store.Create(context.Background(), ownerID, name)
		if err == nil {
			t.Fatal("Create() expected error, got nil")
		}
		if got := err.Error(); !strings.Contains(got, "commit list creation: commit failed") {
			t.Fatalf("error = %q, want wrapped commit error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})
}
