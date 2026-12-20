package repository

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

const rbacMigrationName = "20261218230000_create_rbac_tables.sql"

// TestRBACMigrationBackfillAndRollback is an opt-in integration test. Point
// RBAC_TEST_MYSQL_DSN at a disposable MySQL 8 schema: the test applies every
// migration, inserts legacy accounts, verifies additive backfill and the Down
// projection, then drops all tables in that schema.
func TestRBACMigrationBackfillAndRollback(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("RBAC_TEST_MYSQL_DSN"))
	if dsn == "" {
		t.Skip("set RBAC_TEST_MYSQL_DSN to a disposable MySQL 8 database to run migration integration")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { dropAllMigrationTestTables(db) })

	dir := filepath.Join("..", "..", "migration")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	// Apply everything before the RBAC expand migration, then create fixtures
	// using the old single-role representation.
	for _, name := range names {
		if name < rbacMigrationName {
			applyMigrationSection(t, db, dir, name, "Up")
		}
	}
	ids := map[string]int64{}
	legacy := []struct {
		key, email, role  string
		inactive, deleted bool
	}{
		{"admin", "admin@rbac.test", "admin", false, false},
		{"owner", "owner@rbac.test", "owner", false, false},
		{"tenant", "tenant@rbac.test", "tenant", true, false},
		{"plain", "plain@rbac.test", "user", false, false},
		{"deletedOwner", "deleted-owner@rbac.test", "owner", false, true},
	}
	for _, fixture := range legacy {
		var deleted any
		if fixture.deleted {
			deleted = "2026-12-18 00:00:00"
		}
		res, err := db.Exec(`INSERT INTO users (name, email, password, role, is_active, deleted_at) VALUES (?, ?, ?, ?, ?, ?)`,
			"RBAC Fixture", fixture.email, "not-a-real-hash", fixture.role, !fixture.inactive, deleted)
		if err != nil {
			t.Fatalf("insert fixture %s: %v", fixture.key, err)
		}
		ids[fixture.key], _ = res.LastInsertId()
	}

	applyMigrationSection(t, db, dir, rbacMigrationName, "Up")
	wantRoles := map[string][]string{
		"admin": {"user", "admin"}, "owner": {"user", "owner"},
		"tenant": {"user", "tenant"}, "plain": {"user"}, "deletedOwner": {"user", "owner"},
	}
	for key, want := range wantRoles {
		got := roleKeysForUser(t, db, ids[key])
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("backfill %s: got %v want %v", key, got, want)
		}
	}
	// The additive migration leaves the legacy column intact for rollback.
	var oldRole string
	if err := db.QueryRow(`SELECT role FROM users WHERE id = ?`, ids["tenant"]).Scan(&oldRole); err != nil {
		t.Fatal(err)
	}
	if oldRole != "tenant" {
		t.Fatalf("legacy role column changed during expand migration: %q", oldRole)
	}
	// A custom/multiple assignment upgrades the projection to the primary role.
	if _, err := db.Exec(`INSERT INTO roles (role_key, name, description, is_system) VALUES ('custom_integration', 'Integration', '', FALSE)`); err != nil {
		t.Fatal(err)
	}
	var customID int64
	_ = db.QueryRow(`SELECT id FROM roles WHERE role_key = 'custom_integration'`).Scan(&customID)
	if _, err := db.Exec(`INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)`, ids["plain"], customID); err != nil {
		t.Fatal(err)
	}

	applyMigrationSection(t, db, dir, rbacMigrationName, "Down")
	wantLegacy := map[string]string{"admin": "admin", "owner": "owner", "tenant": "tenant", "plain": "user", "deletedOwner": "owner"}
	for key, want := range wantLegacy {
		if err := db.QueryRow(`SELECT role FROM users WHERE id = ?`, ids[key]).Scan(&oldRole); err != nil {
			t.Fatal(err)
		}
		if oldRole != want {
			t.Fatalf("down projection %s: got %q want %q", key, oldRole, want)
		}
	}
}

func applyMigrationSection(t *testing.T, db *sql.DB, dir, name, section string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	startMarker := "-- +goose " + section
	start := strings.Index(text, startMarker)
	if start < 0 {
		t.Fatalf("%s: missing %s", name, startMarker)
	}
	body := text[start+len(startMarker):]
	if end := strings.Index(body, "-- +goose "); end >= 0 {
		body = body[:end]
	}
	for _, statement := range strings.Split(body, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("%s %s statement failed: %v\n%s", name, section, err, statement)
		}
	}
}

func roleKeysForUser(t *testing.T, db *sql.DB, userID int64) []string {
	t.Helper()
	rows, err := db.Query(`SELECT r.role_key FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = ? ORDER BY r.role_key`, userID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			t.Fatal(err)
		}
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func dropAllMigrationTestTables(db *sql.DB) {
	rows, err := db.Query(`SHOW TABLES`)
	if err != nil {
		return
	}
	var tables []string
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			tables = append(tables, name)
		}
	}
	rows.Close()
	if len(tables) == 0 {
		return
	}
	_, _ = db.Exec(`SET FOREIGN_KEY_CHECKS = 0`)
	for _, name := range tables {
		_, _ = db.Exec("DROP TABLE IF EXISTS `" + strings.ReplaceAll(name, "`", "``") + "`")
	}
	_, _ = db.Exec(`SET FOREIGN_KEY_CHECKS = 1`)
}
