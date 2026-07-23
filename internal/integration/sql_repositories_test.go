package integration_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	authdomain "github.com/rudsonalves/go-list/internal/auth/domain"
	authinfra "github.com/rudsonalves/go-list/internal/auth/infrastructure"
	itemdomain "github.com/rudsonalves/go-list/internal/items/domain"
	iteminfra "github.com/rudsonalves/go-list/internal/items/infrastructure"
	listdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	listinfra "github.com/rudsonalves/go-list/internal/lists/infrastructure"
	userdomain "github.com/rudsonalves/go-list/internal/users/domain"
	userinfra "github.com/rudsonalves/go-list/internal/users/infrastructure"
)

const testDatabaseURLEnv = "GOLIST_TEST_DATABASE_URL"

func TestSQLRepositoriesFlow(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	users := userinfra.NewSQLUserRepository(db)
	lists := listinfra.NewSQLListRepository(db)
	memberships := listinfra.NewSQLMembershipRepository(db)
	items := iteminfra.NewSQLItemRepository(db)

	input := userdomain.CreateUserDTO{
		Name:         "Ada Lovelace",
		Email:        "ada@example.test",
		PasswordHash: "hashedpassword",
	}
	user, err := users.Create(ctx, input)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	list, err := lists.Create(ctx, user.ID, "Compras da semana")
	if err != nil {
		t.Fatalf("create list: %v", err)
	}
	membership, err := memberships.Find(ctx, list.ID, user.ID)
	if err != nil {
		t.Fatalf("find owner membership: %v", err)
	}
	if membership.Role != listdomain.RoleOwner {
		t.Fatalf("membership role = %q, want %q", membership.Role, listdomain.RoleOwner)
	}

	item, err := items.Create(ctx, list.ID, "Café", 1)
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	gotItems, err := items.ListByList(ctx, list.ID)
	if err != nil {
		t.Fatalf("list items: %v", err)
	}
	if len(gotItems) != 1 || gotItems[0].ID != item.ID {
		t.Fatalf("listed items = %#v, want only item %s", gotItems, item.ID)
	}

	item, err = items.Update(ctx, item.ID, item.Description, item.Quantity, itemdomain.ItemPurchased)
	if err != nil {
		t.Fatalf("mark item purchased: %v", err)
	}
	if item.Status != itemdomain.ItemPurchased {
		t.Fatalf("item status = %q, want %q", item.Status, itemdomain.ItemPurchased)
	}
	if err := items.Delete(ctx, item.ID); err != nil {
		t.Fatalf("delete item: %v", err)
	}
	gotItems, err = items.ListByList(ctx, list.ID)
	if err != nil {
		t.Fatalf("list items after delete: %v", err)
	}
	if len(gotItems) != 0 {
		t.Fatalf("items after delete = %d, want 0", len(gotItems))
	}

	missingID := uuid.New()
	_, err = users.FindByID(ctx, missingID)
	assertErrorIs(t, err, userdomain.ErrUserNotFound)
	_, err = lists.FindByID(ctx, missingID)
	assertErrorIs(t, err, listdomain.ErrListNotFound)
	_, err = memberships.Find(ctx, missingID, missingID)
	assertErrorIs(t, err, listdomain.ErrMembershipNotFound)
	_, err = items.Update(ctx, missingID, "inexistente", 1, itemdomain.ItemPending)
	assertErrorIs(t, err, itemdomain.ErrItemNotFound)
	assertErrorIs(t, items.Delete(ctx, missingID), itemdomain.ErrItemNotFound)
}

func TestAuthorizationIsScopedToEachList(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	lists := listinfra.NewSQLListRepository(db)
	authorizer := listdomain.NewAuthorizer(listinfra.NewSQLMembershipRepository(db))

	firstOwnerID := createUserFixture(t, db, "First Owner", "first-owner@example.test")
	secondOwnerID := createUserFixture(t, db, "Second Owner", "second-owner@example.test")
	firstList, err := lists.Create(ctx, firstOwnerID, "Primeira lista")
	if err != nil {
		t.Fatalf("create first list: %v", err)
	}
	secondList, err := lists.Create(ctx, secondOwnerID, "Segunda lista")
	if err != nil {
		t.Fatalf("create second list: %v", err)
	}

	if _, err := authorizer.Authorize(ctx, firstOwnerID, firstList.ID, listdomain.PermissionListRead); err != nil {
		t.Fatalf("authorize owner in own list: %v", err)
	}
	_, err = authorizer.Authorize(ctx, firstOwnerID, secondList.ID, listdomain.PermissionListRead)
	assertErrorIs(t, err, listdomain.ErrPermissionDenied)
}

func TestSQLListRepositoryCreateRollsBackWhenOwnerCreationFails(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	lists := listinfra.NewSQLListRepository(db)

	var before int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM shopping_lists").Scan(&before); err != nil {
		t.Fatalf("count lists before create: %v", err)
	}
	_, err := lists.Create(ctx, uuid.New(), "Não deve persistir")
	if err == nil || !strings.Contains(err.Error(), "insert list owner") {
		t.Fatalf("Create() error = %v, want owner insertion error", err)
	}
	var after int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM shopping_lists").Scan(&after); err != nil {
		t.Fatalf("count lists after failed create: %v", err)
	}
	if after != before {
		t.Fatalf("list count after rollback = %d, want %d", after, before)
	}
}

func TestPostgreSQLConstraints(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	userID := uuid.New()
	listID := uuid.New()

	if _, err := db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, password_hash)
		VALUES ($1, 'Ada Lovelace', 'ada@example.test', 'test-password-hash')
	`, userID); err != nil {
		t.Fatalf("insert user fixture: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO shopping_lists (id, name)
		VALUES ($1, 'Compras')
	`, listID); err != nil {
		t.Fatalf("insert list fixture: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO memberships (id, list_id, user_id, role)
		VALUES ($1, $2, $3, 'owner')
	`, uuid.New(), listID, userID); err != nil {
		t.Fatalf("insert membership fixture: %v", err)
	}
	secondUserID := createUserFixture(t, db, "Owner Two", "owner-two@example.test")

	tests := []struct {
		name       string
		query      string
		args       []any
		code       string
		constraint string
	}{
		{
			name: "user name cannot be blank",
			query: `INSERT INTO users (id, name, email, password_hash)
				VALUES ($1, '   ', 'blank-name@example.test', 'test-password-hash')`,
			args: []any{uuid.New()}, code: "23514", constraint: "users_name_not_blank",
		},
		{
			name: "user email cannot be blank",
			query: `INSERT INTO users (id, name, email, password_hash)
				VALUES ($1, 'Grace Hopper', '   ', 'test-password-hash')`,
			args: []any{uuid.New()}, code: "23514", constraint: "users_email_not_blank",
		},
		{
			name: "user email must be unique",
			query: `INSERT INTO users (id, name, email, password_hash)
				VALUES ($1, 'Other Ada', 'ada@example.test', 'test-password-hash')`,
			args: []any{uuid.New()}, code: "23505", constraint: "users_email_unique",
		},
		{
			name:  "list name cannot be blank",
			query: `INSERT INTO shopping_lists (id, name) VALUES ($1, '   ')`,
			args:  []any{uuid.New()}, code: "23514", constraint: "shopping_lists_name_not_blank",
		},
		{
			name: "membership requires existing list",
			query: `INSERT INTO memberships (id, list_id, user_id, role)
				VALUES ($1, $2, $3, 'viewer')`,
			args: []any{uuid.New(), uuid.New(), userID}, code: "23503", constraint: "memberships_list_fk",
		},
		{
			name: "membership requires existing user",
			query: `INSERT INTO memberships (id, list_id, user_id, role)
				VALUES ($1, $2, $3, 'viewer')`,
			args: []any{uuid.New(), listID, uuid.New()}, code: "23503", constraint: "memberships_user_fk",
		},
		{
			name: "membership role must be valid",
			query: `INSERT INTO memberships (id, list_id, user_id, role)
				VALUES ($1, $2, $3, 'invalid')`,
			args: []any{uuid.New(), listID, secondUserID}, code: "23514", constraint: "memberships_role_valid",
		},
		{
			name: "membership must be unique per list and user",
			query: `INSERT INTO memberships (id, list_id, user_id, role)
				VALUES ($1, $2, $3, 'viewer')`,
			args: []any{uuid.New(), listID, userID}, code: "23505", constraint: "memberships_list_user_unique",
		},
		{
			name: "list can only have one owner",
			query: `INSERT INTO memberships (id, list_id, user_id, role)
				VALUES ($1, $2, $3, 'owner')`,
			args: []any{uuid.New(), listID, secondUserID},
			code: "23505", constraint: "memberships_one_owner_per_list",
		},
		{
			name: "item requires existing list",
			query: `INSERT INTO shopping_items (id, list_id, description, quantity)
				VALUES ($1, $2, 'Café', 1)`,
			args: []any{uuid.New(), uuid.New()}, code: "23503", constraint: "shopping_items_list_fk",
		},
		{
			name: "item description cannot be blank",
			query: `INSERT INTO shopping_items (id, list_id, description, quantity)
				VALUES ($1, $2, '   ', 1)`,
			args: []any{uuid.New(), listID}, code: "23514", constraint: "shopping_items_description_not_blank",
		},
		{
			name: "item quantity must be positive",
			query: `INSERT INTO shopping_items (id, list_id, description, quantity)
				VALUES ($1, $2, 'Café', 0)`,
			args: []any{uuid.New(), listID}, code: "23514", constraint: "shopping_items_quantity_positive",
		},
		{
			name: "item status must be valid",
			query: `INSERT INTO shopping_items (id, list_id, description, quantity, status)
				VALUES ($1, $2, 'Café', 1, 'invalid')`,
			args: []any{uuid.New(), listID}, code: "23514", constraint: "shopping_items_status_valid",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, test.query, test.args...)
			assertPostgreSQLError(t, err, test.code, test.constraint)
		})
	}
}

func TestDeletingListCascadesMembershipsAndItems(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	lists := listinfra.NewSQLListRepository(db)
	userID := createUserFixture(t, db, "Ada Lovelace", "ada@example.test")
	listID := uuid.New()
	if _, err := db.ExecContext(ctx,
		"INSERT INTO shopping_lists (id, name) VALUES ($1, 'Compras')", listID,
	); err != nil {
		t.Fatalf("insert list fixture: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO memberships (id, list_id, user_id, role)
		VALUES ($1, $2, $3, 'owner')
	`, uuid.New(), listID, userID); err != nil {
		t.Fatalf("insert membership fixture: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO shopping_items (id, list_id, description, quantity)
		VALUES ($1, $2, 'Café', 1)
	`, uuid.New(), listID); err != nil {
		t.Fatalf("insert item fixture: %v", err)
	}

	if err := lists.Delete(ctx, listID); err != nil {
		t.Fatalf("delete list: %v", err)
	}
	_, err := lists.FindByID(ctx, listID)
	assertErrorIs(t, err, listdomain.ErrListNotFound)
	assertRowCount(t, db, "memberships", "list_id", listID, 0)
	assertRowCount(t, db, "shopping_items", "list_id", listID, 0)
	assertRowCount(t, db, "users", "id", userID, 1)
}

func TestSQLRefreshTokenRepositoryFlow(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	repository := authinfra.NewSQLRefreshTokenRepository(db)
	userID := createUserFixture(t, db, "Ada Lovelace", "ada-refresh@example.test")
	now := time.Now().UTC()

	activeHash := []byte("active-refresh-token-hash")
	if err := repository.Create(ctx, authdomain.CreateRefreshTokenDTO{
		TokenHash: activeHash,
		UserID:    userID,
		ClientID:  "golist-mobile",
		ExpiresAt: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("Create(active) unexpected error: %v", err)
	}
	active, err := repository.FindActive(ctx, activeHash, now)
	if err != nil {
		t.Fatalf("FindActive(active) unexpected error: %v", err)
	}
	if active.UserID != userID {
		t.Fatalf("active.UserID = %s, want %s", active.UserID, userID)
	}
	if active.ClientID != "golist-mobile" {
		t.Fatalf("active.ClientID = %q, want %q", active.ClientID, "golist-mobile")
	}
	if active.CreatedAt.IsZero() {
		t.Fatal("active.CreatedAt should be populated")
	}
	if active.RevokedAt != nil {
		t.Fatalf("active.RevokedAt = %v, want nil", active.RevokedAt)
	}

	expiredHash := []byte("expired-refresh-token-hash")
	if err := repository.Create(ctx, authdomain.CreateRefreshTokenDTO{
		TokenHash: expiredHash,
		UserID:    userID,
		ClientID:  "golist-mobile",
		ExpiresAt: now.Add(5 * time.Minute),
	}); err != nil {
		t.Fatalf("Create(expired) unexpected error: %v", err)
	}
	_, err = repository.FindActive(ctx, expiredHash, now.Add(10*time.Minute))
	assertErrorIs(t, err, authdomain.ErrInvalidRefreshToken)

	revokedHash := []byte("revoked-refresh-token-hash")
	if err := repository.Create(ctx, authdomain.CreateRefreshTokenDTO{
		TokenHash: revokedHash,
		UserID:    userID,
		ClientID:  "golist-mobile",
		ExpiresAt: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("Create(revoked) unexpected error: %v", err)
	}
	if err := repository.Revoke(ctx, revokedHash, now.Add(time.Minute)); err != nil {
		t.Fatalf("Revoke(first) unexpected error: %v", err)
	}
	if err := repository.Revoke(ctx, revokedHash, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("Revoke(second) unexpected error: %v", err)
	}
	_, err = repository.FindActive(ctx, revokedHash, now.Add(30*time.Minute))
	assertErrorIs(t, err, authdomain.ErrInvalidRefreshToken)
}

func TestDeletingUserCascadesRefreshTokens(t *testing.T) {
	db := openMigratedTestDatabase(t)
	ctx := context.Background()
	repository := authinfra.NewSQLRefreshTokenRepository(db)
	userID := createUserFixture(t, db, "Grace Hopper", "grace-refresh@example.test")

	if err := repository.Create(ctx, authdomain.CreateRefreshTokenDTO{
		TokenHash: []byte("cascade-refresh-token-hash"),
		UserID:    userID,
		ClientID:  "golist-mobile",
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	assertRowCount(t, db, "refresh_tokens", "user_id", userID, 1)

	if _, err := db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", userID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	assertRowCount(t, db, "refresh_tokens", "user_id", userID, 0)
}

func openMigratedTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	databaseURL := os.Getenv(testDatabaseURLEnv)
	if databaseURL == "" {
		t.Skipf("integration test requires %s", testDatabaseURLEnv)
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	// A single connection keeps the isolated search_path scoped to every query.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("ping test database: %v", err)
	}

	schema := "golist_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		db.Close()
		t.Fatalf("create isolated schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
		db.Close()
		t.Fatalf("select isolated schema: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop isolated schema %s: %v", schema, err)
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	applyMigrations(t, db)
	return db
}

func applyMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.up.sql"))
	if err != nil {
		t.Fatalf("find migrations: %v", err)
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		t.Fatal("no up migrations found")
	}
	for _, path := range paths {
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		if _, err := db.ExecContext(context.Background(), string(migration)); err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}
}

func assertErrorIs(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want errors.Is(_, %v)", err, want)
	}
}

func createUserFixture(t *testing.T, db *sql.DB, name, email string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := db.ExecContext(context.Background(),
		"INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4)",
		id, name, email, "test-password-hash",
	); err != nil {
		t.Fatalf("insert user fixture: %v", err)
	}
	return id
}

func assertPostgreSQLError(t *testing.T, err error, code, constraint string) {
	t.Helper()
	if err == nil {
		t.Fatalf("statement succeeded, want PostgreSQL error %s for %s", code, constraint)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("error = %T %v, want *pgconn.PgError", err, err)
	}
	if pgErr.Code != code || pgErr.ConstraintName != constraint {
		t.Fatalf("PostgreSQL error = code %s constraint %q, want code %s constraint %q",
			pgErr.Code, pgErr.ConstraintName, code, constraint)
	}
}

func assertRowCount(
	t *testing.T,
	db *sql.DB,
	table string,
	column string,
	id uuid.UUID,
	want int,
) {
	t.Helper()
	query := "SELECT COUNT(*) FROM " + table + " WHERE " + column + " = $1"
	var got int
	if err := db.QueryRowContext(context.Background(), query, id).Scan(&got); err != nil {
		t.Fatalf("count %s by %s: %v", table, column, err)
	}
	if got != want {
		t.Fatalf("%s rows by %s = %d, want %d", table, column, got, want)
	}
}
