package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
)

func TestListStoreCreate(t *testing.T) {
	const (
		name = "Groceries"
	)
	createdAt := time.Unix(10, 0).UTC()
	updatedAt := time.Unix(20, 0).UTC()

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

		store := &SQLListRepository{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(createdAt, updatedAt))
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
		if !list.CreatedAt.Equal(createdAt) {
			t.Fatalf("list.CreatedAt = %v, want %v", list.CreatedAt, createdAt)
		}
		if !list.UpdatedAt.Equal(updatedAt) {
			t.Fatalf("list.UpdatedAt = %v, want %v", list.UpdatedAt, updatedAt)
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

		store := &SQLListRepository{db: db}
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

		store := &SQLListRepository{db: db}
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

		store := &SQLListRepository{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(createdAt, updatedAt))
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

		store := &SQLListRepository{db: db}
		ownerID := uuid.New()

		mock.ExpectBegin()
		mock.ExpectQuery(insertListQuery).
			WithArgs(sqlmock.AnyArg(), name).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(createdAt, updatedAt))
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

func TestListStoreFindByID(t *testing.T) {
	createdAt := time.Unix(10, 0).UTC()
	updatedAt := time.Unix(20, 0).UTC()
	findListByIDQuery := regexp.QuoteMeta(`
		SELECT id, name, created_at, updated_at
		FROM shopping_lists
		WHERE id = $1
	`)

	id := uuid.MustParse("a63c2eb5-667c-43b1-a59d-f00f7302c399")

	t.Run("finds list successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(findListByIDQuery).
			WithArgs(id).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
					AddRow(id, "Groceries", createdAt, updatedAt),
			)

		list, err := store.FindByID(context.Background(), id)
		if err != nil {
			t.Fatalf("FindByID() unexpected error: %v", err)
		}

		if list.ID != id || list.Name != "Groceries" || !list.CreatedAt.Equal(createdAt) || !list.UpdatedAt.Equal(updatedAt) {
			t.Fatalf("FindByID() list = %#v", list)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns domain error when list is not found", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(findListByIDQuery).
			WithArgs(id).
			WillReturnError(sql.ErrNoRows)

		_, err = store.FindByID(context.Background(), id)
		if !errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf("FindByID() error = %v, want %v", err, domain.ErrListNotFound)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps database access error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		dbErr := errors.New("connection dropped")
		mock.ExpectQuery(findListByIDQuery).
			WithArgs(id).
			WillReturnError(dbErr)

		_, err = store.FindByID(context.Background(), id)
		if err == nil {
			t.Fatal("FindByID() expected error, got nil")
		}
		if errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf("FindByID() error = %v, should not map to domain.ErrListNotFound", err)
		}
		if got := err.Error(); !strings.Contains(got, "access lists: connection dropped") {
			t.Fatalf("error = %q, want wrapped access error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestSQLMembershipRepositoryFind(t *testing.T) {
	listID := uuid.MustParse("95172a21-ff65-4da9-9872-8e769edb6358")
	userID := uuid.MustParse("32257be3-ddd0-4f3d-8699-ebdc55b16c3c")
	membershipID := uuid.MustParse("d22ef6ef-ccea-4a51-9d42-a0c8197bef7f")
	createdAt := time.Unix(30, 0).UTC()
	findMembershipQuery := regexp.QuoteMeta(`
		SELECT id, list_id, user_id, role, created_at
		FROM memberships
		WHERE list_id = $1 AND user_id = $2
	`)

	t.Run("finds membership", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		repository := NewSQLMembershipRepository(db)
		mock.ExpectQuery(findMembershipQuery).
			WithArgs(listID, userID).
			WillReturnRows(sqlmock.NewRows(
				[]string{"id", "list_id", "user_id", "role", "created_at"},
			).AddRow(membershipID, listID, userID, domain.RoleOwner, createdAt))

		membership, err := repository.Find(context.Background(), listID, userID)
		if err != nil {
			t.Fatalf("Find() unexpected error: %v", err)
		}
		if membership.ID != membershipID ||
			membership.ListID != listID ||
			membership.UserID != userID ||
			membership.Role != domain.RoleOwner ||
			!membership.CreatedAt.Equal(createdAt) {
			t.Fatalf("Find() membership = %#v", membership)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns domain error when membership is not found", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		repository := NewSQLMembershipRepository(db)
		mock.ExpectQuery(findMembershipQuery).
			WithArgs(listID, userID).
			WillReturnError(sql.ErrNoRows)

		_, err = repository.Find(context.Background(), listID, userID)
		if !errors.Is(err, domain.ErrMembershipNotFound) {
			t.Fatalf("Find() error = %v, want %v", err, domain.ErrMembershipNotFound)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps database access error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		repository := NewSQLMembershipRepository(db)
		dbErr := errors.New("connection dropped")
		mock.ExpectQuery(findMembershipQuery).
			WithArgs(listID, userID).
			WillReturnError(dbErr)

		_, err = repository.Find(context.Background(), listID, userID)
		if !errors.Is(err, dbErr) {
			t.Fatalf("Find() error = %v, want wrapped %v", err, dbErr)
		}
		if errors.Is(err, domain.ErrMembershipNotFound) {
			t.Fatalf("Find() error = %v, should not map to ErrMembershipNotFound", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps row scan error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		repository := NewSQLMembershipRepository(db)
		mock.ExpectQuery(findMembershipQuery).
			WithArgs(listID, userID).
			WillReturnRows(sqlmock.NewRows(
				[]string{"id", "list_id", "user_id", "role", "created_at"},
			).AddRow("invalid UUID", listID, userID, domain.RoleOwner, createdAt))

		_, err = repository.Find(context.Background(), listID, userID)
		if err == nil || !strings.Contains(err.Error(), "find membership") {
			t.Fatalf("Find() error = %v, want wrapped scan error", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})
}
