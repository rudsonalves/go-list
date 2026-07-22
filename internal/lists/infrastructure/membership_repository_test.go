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
