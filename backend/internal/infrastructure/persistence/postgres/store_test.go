package postgres

import "testing"

func TestEmbeddedMigrationExists(t *testing.T) {
	if !HasEmbeddedMigration() {
		t.Fatal("expected embedded migration to be present")
	}
}
