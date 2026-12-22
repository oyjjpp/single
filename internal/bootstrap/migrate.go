package bootstrap

import (
	"database/sql"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	migratesqlserver "github.com/golang-migrate/migrate/v4/database/sqlserver"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/gorm"

	"admin-system/migrations"
)

func RunMigrations(db *gorm.DB, driver string) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	driver = normalizeDriver(driver)
	if driver == DriverOracle {
		return runOracleMigrations(sqlDB)
	}

	sourcePath := "."
	if driver != DriverMySQL {
		sourcePath = driver
	}
	source, err := iofs.New(migrations.FS, sourcePath)
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}

	migrateDriver, name, err := migrateDriverFor(driver, sqlDB)
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source, name, migrateDriver)
	if err != nil {
		return fmt.Errorf("migration instance: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration up: %w", err)
	}
	return nil
}

func migrateDriverFor(driver string, sqlDB *sql.DB) (database.Driver, string, error) {
	switch driver {
	case DriverMySQL:
		d, err := migratemysql.WithInstance(sqlDB, &migratemysql.Config{})
		return d, "mysql", err
	case DriverPostgres:
		d, err := migratepostgres.WithInstance(sqlDB, &migratepostgres.Config{
			MultiStatementEnabled: true,
			MultiStatementMaxSize: migratepostgres.DefaultMultiStatementMaxSize,
		})
		return d, "postgres", err
	case DriverSQLServer:
		d, err := migratesqlserver.WithInstance(sqlDB, &migratesqlserver.Config{})
		return d, "sqlserver", err
	default:
		return nil, "", fmt.Errorf("unsupported migration driver %q", driver)
	}
}

func runOracleMigrations(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(`
		BEGIN
			EXECUTE IMMEDIATE 'CREATE TABLE schema_migrations (version NUMBER(19) PRIMARY KEY, dirty NUMBER(1) NOT NULL)';
		EXCEPTION
			WHEN OTHERS THEN
				IF SQLCODE != -955 THEN
					RAISE;
				END IF;
		END;`); err != nil {
		return fmt.Errorf("oracle schema_migrations: %w", err)
	}

	var version int
	var dirty int
	err := sqlDB.QueryRow(`SELECT version, dirty FROM schema_migrations WHERE ROWNUM = 1`).Scan(&version, &dirty)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if dirty == 1 {
		return fmt.Errorf("oracle migration is dirty at version %d", version)
	}

	files, err := fs.Glob(migrations.FS, "oracle/*.up.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, file := range files {
		next, err := migrationVersion(file)
		if err != nil {
			return err
		}
		if next <= version {
			continue
		}
		if err := setOracleVersion(sqlDB, next, 1); err != nil {
			return err
		}
		body, err := migrations.FS.ReadFile(file)
		if err != nil {
			return err
		}
		if err := execSQLStatements(sqlDB, string(body)); err != nil {
			return fmt.Errorf("oracle migration %s: %w", file, err)
		}
		if err := setOracleVersion(sqlDB, next, 0); err != nil {
			return err
		}
		version = next
	}
	return nil
}

func setOracleVersion(sqlDB *sql.DB, version, dirty int) error {
	if _, err := sqlDB.Exec(`DELETE FROM schema_migrations`); err != nil {
		return err
	}
	_, err := sqlDB.Exec(fmt.Sprintf(`INSERT INTO schema_migrations (version, dirty) VALUES (%d, %d)`, version, dirty))
	return err
}

func execSQLStatements(sqlDB *sql.DB, body string) error {
	for _, stmt := range splitSQL(body) {
		if _, err := sqlDB.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func splitSQL(body string) []string {
	parts := strings.Split(body, ";")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		stmt := strings.TrimSpace(part)
		if stmt == "" || strings.HasPrefix(stmt, "--") && !strings.Contains(stmt, "\n") {
			continue
		}
		out = append(out, stmt)
	}
	return out
}

func migrationVersion(file string) (int, error) {
	base := path.Base(file)
	raw, _, _ := strings.Cut(base, "_")
	version, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid migration file %s", file)
	}
	return version, nil
}
