package migrations

import "testing"

func TestLoadMigrationsReturnsMigrationsInVersionOrder(t *testing.T) {
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatalf("loadMigrations() returned error: %v", err)
	}

	if len(migrations) != 2 {
		t.Fatalf(
			"loadMigrations() returned %d migrations; want 2",
			len(migrations),
		)
	}

	if migrations[0].version != 1 || migrations[1].version != 2 {
		t.Errorf(
			"migration versions = [%d, %d]; want [1, 2]",
			migrations[0].version,
			migrations[1].version,
		)
	}
}
