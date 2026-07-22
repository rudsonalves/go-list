package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/items/domain"
)

const (
	createItemQuery = `
	    INSERT INTO shopping_items (
			id, list_id, description, quantity
		)
			VALUES ($1, $2, $3, $4)
			RETURNING status, created_at, updated_at
	`
	listItemsByListQuery = `
		SELECT 
			id, list_id, description, quantity, status, 
			created_at, updated_at
		FROM shopping_items
		WHERE list_id = $1
		ORDER BY created_at, id
	`
	updateItemQuery = `
		UPDATE shopping_items
		SET description = $2, 
			quantity = $3,
			status = $4,
			updated_at = NOW()
		WHERE id = $1
		RETURNING
			list_id, description, quantity, status,
			created_at, updated_at
	`
	deleteItemQuery = `
		DELETE FROM shopping_items
		WHERE id = $1
	`
	findItemByIDQuery = `
		SELECT
			id, list_id, description, quantity, status,
			created_at, updated_at
		FROM shopping_items
		WHERE id = $1
	`
)

func TestItemStoreFindByID(t *testing.T) {
	id := uuid.MustParse("650f1c8a-6dd8-420a-8c42-8f74677d90f9")
	listID := uuid.MustParse("5b2f39cf-ef4b-4f38-8264-8ab6fec4599d")
	createdAt := time.Date(2026, time.July, 18, 10, 0, 0, 0, time.UTC)

	t.Run("finds item with list id", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(findItemByIDQuery)).WithArgs(id).
			WillReturnRows(itemRows().AddRow(id, listID, "Coffee", 1, domain.ItemPending, createdAt, createdAt))
		item, err := store.FindByID(context.Background(), id)
		if err != nil {
			t.Fatalf("FindByID() error = %v", err)
		}
		if item.ID != id || item.ListID != listID {
			t.Fatalf("FindByID() item = %#v", item)
		}
	})

	t.Run("reports missing item", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(findItemByIDQuery)).WithArgs(id).WillReturnError(sql.ErrNoRows)
		_, err := store.FindByID(context.Background(), id)
		if !errors.Is(err, domain.ErrItemNotFound) {
			t.Fatalf("FindByID() error = %v, want %v", err, domain.ErrItemNotFound)
		}
	})

	t.Run("preserves unexpected error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		cause := errors.New("query failed")
		mock.ExpectQuery(regexp.QuoteMeta(findItemByIDQuery)).WithArgs(id).WillReturnError(cause)
		_, err := store.FindByID(context.Background(), id)
		assertItemError(t, err, cause, "consultar item "+id.String())
	})
}

func TestItemStoreCreate(t *testing.T) {
	listID := uuid.MustParse("5b2f39cf-ef4b-4f38-8264-8ab6fec4599d")
	createdAt := time.Date(2026, time.July, 18, 10, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Minute)

	t.Run("creates item", func(t *testing.T) {
		store, mock := newMockItemStore(t)

		mock.ExpectQuery(regexp.QuoteMeta(createItemQuery)).
			WithArgs(sqlmock.AnyArg(), listID, "Coffee", 1).
			WillReturnRows(sqlmock.NewRows([]string{"status", "created_at", "updated_at"}).
				AddRow(domain.ItemPending, createdAt, updatedAt))

		item, err := store.Create(context.Background(), listID, "Coffee", 1)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if item.ID == uuid.Nil {
			t.Fatal("Create() returned a nil UUID")
		}
		if item.ListID != listID || item.Description != "Coffee" || item.Quantity != 1 || item.Status != domain.ItemPending {
			t.Fatalf("Create() item = %#v", item)
		}
		if !item.CreatedAt.Equal(createdAt) || !item.UpdatedAt.Equal(updatedAt) {
			t.Fatalf("Create() timestamps = %v, %v", item.CreatedAt, item.UpdatedAt)
		}
	})

	t.Run("wraps database error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		dbErr := errors.New("database unavailable")

		mock.ExpectQuery(regexp.QuoteMeta(createItemQuery)).
			WithArgs(sqlmock.AnyArg(), listID, "Coffee", 1).
			WillReturnError(dbErr)

		_, err := store.Create(context.Background(), listID, "Coffee", 1)
		assertItemError(t, err, dbErr, "insert item")
	})
}

func TestItemStoreListByList(t *testing.T) {
	listID := uuid.MustParse("5b2f39cf-ef4b-4f38-8264-8ab6fec4599d")
	firstID := uuid.MustParse("650f1c8a-6dd8-420a-8c42-8f74677d90f9")
	secondID := uuid.MustParse("f76fd872-bcb0-4c1c-b7a1-40d0be4f848f")
	createdAt := time.Date(2026, time.July, 18, 10, 0, 0, 0, time.UTC)

	t.Run("lists items in database order", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(listItemsByListQuery)).
			WithArgs(listID).
			WillReturnRows(itemRows().
				AddRow(firstID, listID, "Coffee", 1, domain.ItemPending, createdAt, createdAt).
				AddRow(secondID, listID, "Milk", 2, domain.ItemPurchased, createdAt.Add(time.Minute), createdAt.Add(time.Minute)))

		items, err := store.ListByList(context.Background(), listID)
		if err != nil {
			t.Fatalf("ListByList() error = %v", err)
		}
		if len(items) != 2 || items[0].ID != firstID || items[1].ID != secondID {
			t.Fatalf("ListByList() items = %#v", items)
		}
	})

	t.Run("returns an empty non-nil slice representation", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(listItemsByListQuery)).
			WithArgs(listID).
			WillReturnRows(itemRows())

		items, err := store.ListByList(context.Background(), listID)
		if err != nil {
			t.Fatalf("ListByList() error = %v", err)
		}
		if len(items) != 0 {
			t.Fatalf("ListByList() items = %#v, want empty", items)
		}
	})

	t.Run("wraps query error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		dbErr := errors.New("query failed")
		mock.ExpectQuery(regexp.QuoteMeta(listItemsByListQuery)).WithArgs(listID).WillReturnError(dbErr)

		_, err := store.ListByList(context.Background(), listID)
		assertItemError(t, err, dbErr, "list items by list")
	})

	t.Run("wraps scan error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(listItemsByListQuery)).
			WithArgs(listID).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(firstID))

		_, err := store.ListByList(context.Background(), listID)
		assertItemError(t, err, nil, "scan item")
	})

	t.Run("wraps iteration error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		iterationErr := errors.New("connection interrupted")
		mock.ExpectQuery(regexp.QuoteMeta(listItemsByListQuery)).
			WithArgs(listID).
			WillReturnRows(itemRows().
				AddRow(firstID, listID, "Coffee", 1, domain.ItemPending, createdAt, createdAt).
				AddRow(secondID, listID, "Milk", 2, domain.ItemPurchased, createdAt, createdAt).
				RowError(1, iterationErr))

		_, err := store.ListByList(context.Background(), listID)
		assertItemError(t, err, iterationErr, "iterate items")
	})
}

func TestItemStoreUpdate(t *testing.T) {
	id := uuid.MustParse("650f1c8a-6dd8-420a-8c42-8f74677d90f9")
	listID := uuid.MustParse("5b2f39cf-ef4b-4f38-8264-8ab6fec4599d")
	createdAt := time.Date(2026, time.July, 18, 10, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	t.Run("updates item", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(updateItemQuery)).
			WithArgs(id, "Coffee beans", 3, domain.ItemPurchased).
			WillReturnRows(sqlmock.NewRows([]string{"list_id", "description", "quantity", "status", "created_at", "updated_at"}).
				AddRow(listID, "Coffee beans", 3, domain.ItemPurchased, createdAt, updatedAt))

		item, err := store.Update(context.Background(), id, "Coffee beans", 3, domain.ItemPurchased)
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		if item.ID != id || item.ListID != listID || item.Description != "Coffee beans" || item.Quantity != 3 || item.Status != domain.ItemPurchased {
			t.Fatalf("Update() item = %#v", item)
		}
		if !item.UpdatedAt.Equal(updatedAt) {
			t.Fatalf("Update() updatedAt = %v, want %v", item.UpdatedAt, updatedAt)
		}
	})

	t.Run("reports missing item", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectQuery(regexp.QuoteMeta(updateItemQuery)).
			WithArgs(id, "Coffee beans", 3, domain.ItemPurchased).
			WillReturnError(sql.ErrNoRows)

		_, err := store.Update(context.Background(), id, "Coffee beans", 3, domain.ItemPurchased)
		assertItemError(t, err, domain.ErrItemNotFound, "update item "+id.String())
	})

	t.Run("wraps database error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		dbErr := errors.New("update failed")
		mock.ExpectQuery(regexp.QuoteMeta(updateItemQuery)).
			WithArgs(id, "Coffee beans", 3, domain.ItemPurchased).
			WillReturnError(dbErr)

		_, err := store.Update(context.Background(), id, "Coffee beans", 3, domain.ItemPurchased)
		assertItemError(t, err, dbErr, "update item "+id.String())
	})
}

func TestItemStoreDelete(t *testing.T) {
	id := uuid.MustParse("650f1c8a-6dd8-420a-8c42-8f74677d90f9")

	t.Run("deletes item", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectExec(regexp.QuoteMeta(deleteItemQuery)).WithArgs(id).WillReturnResult(sqlmock.NewResult(0, 1))

		if err := store.Delete(context.Background(), id); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	})

	t.Run("reports missing item", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		mock.ExpectExec(regexp.QuoteMeta(deleteItemQuery)).WithArgs(id).WillReturnResult(sqlmock.NewResult(0, 0))

		err := store.Delete(context.Background(), id)
		if !errors.Is(err, domain.ErrItemNotFound) {
			t.Fatalf("Delete() error = %v, want %v", err, domain.ErrItemNotFound)
		}
	})

	t.Run("wraps execution error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		dbErr := errors.New("delete failed")
		mock.ExpectExec(regexp.QuoteMeta(deleteItemQuery)).WithArgs(id).WillReturnError(dbErr)

		err := store.Delete(context.Background(), id)
		assertItemError(t, err, dbErr, "delete item "+id.String())
	})

	t.Run("wraps rows affected error", func(t *testing.T) {
		store, mock := newMockItemStore(t)
		resultErr := errors.New("result unavailable")
		mock.ExpectExec(regexp.QuoteMeta(deleteItemQuery)).WithArgs(id).WillReturnResult(sqlmock.NewErrorResult(resultErr))

		err := store.Delete(context.Background(), id)
		assertItemError(t, err, resultErr, "check rows affected for item "+id.String())
	})
}

func TestTranslateItemError(t *testing.T) {
	t.Run("translates missing row", func(t *testing.T) {
		if err := translateItemError(sql.ErrNoRows); !errors.Is(err, domain.ErrItemNotFound) {
			t.Fatalf("translateItemError() error = %v", err)
		}
	})

	t.Run("preserves unexpected cause", func(t *testing.T) {
		cause := errors.New("database unavailable")
		if err := translateItemError(cause); !errors.Is(err, cause) {
			t.Fatalf("translateItemError() error = %v", err)
		}
	})
}

func newMockItemStore(t *testing.T) (*SQLItemRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet database expectations: %v", err)
		}
		mock.ExpectClose()
		if err := db.Close(); err != nil {
			t.Errorf("close mock database: %v", err)
		}
	})

	return NewSQLItemRepository(db), mock
}

func itemRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "list_id", "description", "quantity", "status", "created_at", "updated_at"})
}

func assertItemError(t *testing.T, err error, cause error, message string) {
	t.Helper()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error %v does not wrap %v", err, cause)
	}
	if !strings.Contains(err.Error(), message) {
		t.Fatalf("error %q does not contain %q", err, message)
	}
}
