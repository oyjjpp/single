package bootstrap

import "testing"

func TestNormalizeDriver(t *testing.T) {
	cases := map[string]string{
		"":           DriverMySQL,
		"MySQL":      DriverMySQL,
		"postgresql": DriverPostgres,
		"pg":         DriverPostgres,
		"mssql":      DriverSQLServer,
		"oracle":     DriverOracle,
	}
	for input, want := range cases {
		if got := normalizeDriver(input); got != want {
			t.Fatalf("normalizeDriver(%q)=%q want %q", input, got, want)
		}
	}
}
