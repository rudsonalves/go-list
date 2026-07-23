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

func TestListStoreUpdate(t *testing.T) {
	id := uuid.MustParse("e8069794-b29e-4480-9244-3c0515ffb67e")
	const name = "Monthly groceries"
	createdAt := time.Unix(10, 0).UTC()
	updatedAt := time.Unix(20, 0).UTC()
	updateListQuery := regexp.QuoteMeta(`
		UPDATE shopping_lists
		SET name = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, created_at, updated_at
	`)

	t.Run("updates list successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(updateListQuery).
			WithArgs(id, name).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
					AddRow(id, name, createdAt, updatedAt),
			)

		list, err := store.Update(context.Background(), id, name)
		if err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}
		if list.ID != id ||
			list.Name != name ||
			!list.CreatedAt.Equal(createdAt) ||
			!list.UpdatedAt.Equal(updatedAt) {
			t.Fatalf("Update() list = %#v", list)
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

		mock.ExpectQuery(updateListQuery).
			WithArgs(id, name).
			WillReturnError(sql.ErrNoRows)

		list, err := store.Update(context.Background(), id, name)
		if !errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf(
				"Update() error = %v, want %v",
				err,
				domain.ErrListNotFound,
			)
		}
		if list.ID != uuid.Nil {
			t.Fatalf("Update() list = %#v, want empty list", list)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps database execution error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(updateListQuery).
			WithArgs(id, name).
			WillReturnError(errors.New("update failed"))

		list, err := store.Update(context.Background(), id, name)
		if err == nil {
			t.Fatal("Update() expected error, got nil")
		}
		if errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf(
				"Update() error = %v, should not map to domain.ErrListNotFound",
				err,
			)
		}
		if got := err.Error(); !strings.Contains(
			got,
			"update list "+id.String()+": access lists: update failed",
		) {
			t.Fatalf("error = %q, want wrapped update error", got)
		}
		if list.ID != uuid.Nil {
			t.Fatalf("Update() list = %#v, want empty list", list)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps returned row scan error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(updateListQuery).
			WithArgs(id, name).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
					AddRow("not-a-uuid", name, createdAt, updatedAt),
			)

		list, err := store.Update(context.Background(), id, name)
		if err == nil {
			t.Fatal("Update() expected error, got nil")
		}
		if errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf(
				"Update() error = %v, should not map to domain.ErrListNotFound",
				err,
			)
		}
		if got := err.Error(); !strings.Contains(
			got,
			"update list "+id.String()+": access lists:",
		) {
			t.Fatalf("error = %q, want wrapped scan error", got)
		}
		if list.ID != uuid.Nil {
			t.Fatalf("Update() list = %#v, want empty list", list)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestListStoreDelete(t *testing.T) {
	id := uuid.MustParse("3833342f-ffcf-4394-a5ff-156fe941ab71")
	deleteListQuery := regexp.QuoteMeta(`
		DELETE FROM shopping_lists
		WHERE id = $1
	`)

	t.Run("deletes list successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectExec(deleteListQuery).
			WithArgs(id).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := store.Delete(
			context.Background(),
			id,
		); err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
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

		mock.ExpectExec(deleteListQuery).
			WithArgs(id).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err = store.Delete(context.Background(), id)
		if !errors.Is(err, domain.ErrListNotFound) {
			t.Fatalf(
				"Delete() error = %v, want %v",
				err,
				domain.ErrListNotFound,
			)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps database execution error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}
		cause := errors.New("delete failed")

		mock.ExpectExec(deleteListQuery).
			WithArgs(id).
			WillReturnError(cause)

		err = store.Delete(context.Background(), id)
		if !errors.Is(err, cause) {
			t.Fatalf(
				"Delete() error = %v, want wrapped %v",
				err,
				cause,
			)
		}
		if got := err.Error(); !strings.Contains(
			got,
			"delete list "+id.String()+": access lists: delete failed",
		) {
			t.Fatalf("error = %q, want wrapped delete error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("wraps rows affected error", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}
		cause := errors.New("result unavailable")

		mock.ExpectExec(deleteListQuery).
			WithArgs(id).
			WillReturnResult(sqlmock.NewErrorResult(cause))

		err = store.Delete(context.Background(), id)
		if !errors.Is(err, cause) {
			t.Fatalf(
				"Delete() error = %v, want wrapped %v",
				err,
				cause,
			)
		}
		if got := err.Error(); !strings.Contains(
			got,
			"check rows affected for list "+id.String()+
				": access lists: result unavailable",
		) {
			t.Fatalf(
				"error = %q, want wrapped rows affected error",
				got,
			)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestListStoreListByMember(t *testing.T) {
	listByMemberQuery := regexp.QuoteMeta(`
	SELECT l.id, l.name, l.created_at, l.updated_at
		FROM shopping_lists AS l
		JOIN memberships AS m ON m.list_id = l.id
		WHERE m.user_id = $1
		ORDER BY l.created_at, l.id
	`)

	userID := uuid.MustParse("40c4324a-9f4c-4a61-a7ab-e2862e4d8bf2")
	listID1 := uuid.MustParse("6a9429ea-31b7-4cf0-bfd0-f88f0f16cf7e")
	listID2 := uuid.MustParse("3f897d6e-8bfe-4e75-a0e0-c5d63e0124f1")
	createdAt1 := time.Unix(10, 0).UTC()
	updatedAt1 := time.Unix(20, 0).UTC()
	createdAt2 := time.Unix(30, 0).UTC()
	updatedAt2 := time.Unix(40, 0).UTC()

	t.Run("returns member lists successfully", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(listByMemberQuery).
			WithArgs(userID).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
					AddRow(listID1, "Groceries", createdAt1, updatedAt1).
					AddRow(listID2, "Weekend", createdAt2, updatedAt2),
			)

		lists, err := store.ListByMember(context.Background(), userID)
		if err != nil {
			t.Fatalf("ListByMember() unexpected error: %v", err)
		}

		if len(lists) != 2 {
			t.Fatalf("len(lists) = %d, want 2", len(lists))
		}

		if lists[0].ID != listID1 || lists[0].Name != "Groceries" || !lists[0].CreatedAt.Equal(createdAt1) || !lists[0].UpdatedAt.Equal(updatedAt1) {
			t.Fatalf("lists[0] = %#v", lists[0])
		}

		if lists[1].ID != listID2 || lists[1].Name != "Weekend" || !lists[1].CreatedAt.Equal(createdAt2) || !lists[1].UpdatedAt.Equal(updatedAt2) {
			t.Fatalf("lists[1] = %#v", lists[1])
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns empty list when member has no lists", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(listByMemberQuery).
			WithArgs(userID).
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}))

		lists, err := store.ListByMember(context.Background(), userID)
		if err != nil {
			t.Fatalf("ListByMember() unexpected error: %v", err)
		}
		if len(lists) != 0 {
			t.Fatalf("len(lists) = %d, want 0", len(lists))
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when query fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(listByMemberQuery).
			WithArgs(userID).
			WillReturnError(errors.New("query failed"))

		_, err = store.ListByMember(context.Background(), userID)
		if err == nil {
			t.Fatal("ListByMember() expected error, got nil")
		}
		if got := err.Error(); !strings.Contains(got, "list lists for member ") || !strings.Contains(got, "query failed") {
			t.Fatalf("error = %q, want wrapped query error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when scan fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		mock.ExpectQuery(listByMemberQuery).
			WithArgs(userID).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
					AddRow("not-a-uuid", "Groceries", createdAt1, updatedAt1),
			)

		_, err = store.ListByMember(context.Background(), userID)
		if err == nil {
			t.Fatal("ListByMember() expected error, got nil")
		}
		if got := err.Error(); !strings.Contains(got, "scan list for member ") {
			t.Fatalf("error = %q, want wrapped scan error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns wrapped error when row iteration fails", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New() unexpected error: %v", err)
		}
		defer db.Close()

		store := &SQLListRepository{db: db}

		rows := sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
			AddRow(listID1, "Groceries", createdAt1, updatedAt1).
			RowError(0, errors.New("row iteration failed"))

		mock.ExpectQuery(listByMemberQuery).
			WithArgs(userID).
			WillReturnRows(rows)

		_, err = store.ListByMember(context.Background(), userID)
		if err == nil {
			t.Fatal("ListByMember() expected error, got nil")
		}
		if got := err.Error(); !strings.Contains(got, "iterate lists for member ") || !strings.Contains(got, "row iteration failed") {
			t.Fatalf("error = %q, want wrapped iteration error", got)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet sqlmock expectations: %v", err)
		}
	})
}
