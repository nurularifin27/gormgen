package generator

import (
	"fmt"

	"gorm.io/gorm"
)

// ─── Table Helpers ──────────────────────────────────────────────────────────

// getTables mengembalikan daftar tabel yang akan di-generate.
// Jika specified tidak kosong, hanya tabel itu saja (dikurangi excluded).
// Jika kosong, ambil semua dari database (dikurangi excluded).
func getTables(db *gorm.DB, specified, excluded []string) ([]string, error) {
	if len(specified) > 0 {
		var result []string
		for _, t := range specified {
			if !shouldExclude(t, excluded) {
				result = append(result, t)
			}
		}
		return result, nil
	}

	all, err := db.Migrator().GetTables()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar tabel: %w", err)
	}

	var result []string
	for _, t := range all {
		if !shouldExclude(t, excluded) {
			result = append(result, t)
		}
	}
	return result, nil
}

func shouldExclude(name string, excluded []string) bool {
	for _, e := range excluded {
		if name == e {
			return true
		}
	}
	return false
}

// ─── Data Type Map ──────────────────────────────────────────────────────────

// dataTypeMap mendefinisikan mapping tipe database → Go type untuk GORM Gen.
func dataTypeMap() map[string]func(gorm.ColumnType) string {
	fn := func(t string) func(gorm.ColumnType) string {
		return func(_ gorm.ColumnType) string { return t }
	}

	return map[string]func(gorm.ColumnType) string{
		// ── Integer Arrays ───────────────────────────────────────────────
		"_int2": fn("[]int16"), "int2[]": fn("[]int16"), "smallint[]": fn("[]int16"),
		"_int4": fn("[]int32"), "int4[]": fn("[]int32"), "integer[]": fn("[]int32"),
		"_int8": fn("[]int64"), "int8[]": fn("[]int64"), "bigint[]": fn("[]int64"),

		// ── String Arrays ────────────────────────────────────────────────
		"_varchar": fn("[]string"), "varchar[]": fn("[]string"),
		"_text": fn("[]string"), "text[]": fn("[]string"),

		// ── Float / Numeric Arrays ───────────────────────────────────────
		"_float4": fn("[]float32"),
		"_float8": fn("[]float64"), "_numeric": fn("[]float64"),

		// ── Other Arrays ─────────────────────────────────────────────────
		"_bool":        fn("[]bool"),
		"_uuid":        fn("[]string"),
		"_timestamptz": fn("[]time.Time"),

		// ── JSON / JSONB ──────────────────────────────────────────────────
		"jsonb": fn("datatypes.JSON"),
		"json":  fn("datatypes.JSON"),
	}
}
