package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Persistent (shared) flag variables — semua default kosong,
// supaya viper bisa membaca dari config file / env jika flag tidak di-set.
var (
	cfgFile string
	dsn     string
	driver  string
	tables  []string
	exclude []string
)

var rootCmd = &cobra.Command{
	Use:   "gormgen",
	Short: "GORM code generator CLI",
	Long: `gormgen — standalone CLI untuk generate GORM entity & query dari database schema.

Bisa dipakai di project Go mana saja tanpa perlu import root project.
DSN bisa dari flag, env var DATABASE_URL, atau file konfigurasi .gormgen.yaml.

Prioritas sumber konfigurasi:
  1. Flag CLI  (--dsn, --driver, ...)
  2. Env var   (DATABASE_URL untuk dsn)
  3. Config file (.gormgen.yaml di working dir)
  4. Default   (driver=postgres, exclude=schema_migrations,...)

Contoh penggunaan:
  gormgen entity --dsn "postgres://user:pass@localhost/db"
  gormgen entity --tables users,orders --out ./domain/entity

  gormgen query  --dsn "postgres://user:pass@localhost/db"
  gormgen query  --tables users,orders --out ./domain/query

  gormgen all    --dsn "postgres://user:pass@localhost/db"
  gormgen all    --entity-out ./domain/entity --query-out ./domain/query

  # DSN dari environment variable
  export DATABASE_URL="postgres://user:pass@localhost/db"
  gormgen all

  # Pakai config file (paling simpel)
  echo 'dsn: postgres://user:pass@localhost/db' > .gormgen.yaml
  gormgen all`,
	Version: "1.0.0",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// ── Config file ──────────────────────────────────────────────────────────
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"Config file (default: .gormgen.yaml di working dir)")

	// ── Database — flag default "" supaya tidak override config file ─────────
	rootCmd.PersistentFlags().StringVar(&dsn, "dsn", "",
		"Database DSN (jika kosong, pakai env DATABASE_URL atau config file)")
	rootCmd.PersistentFlags().StringVar(&driver, "driver", "",
		`Driver database: postgres | mysql | sqlite (default: "postgres")`)

	// ── Table filter — flag default nil supaya tidak override config file ────
	rootCmd.PersistentFlags().StringSliceVar(&tables, "tables", nil,
		"Tabel spesifik yang di-generate (default: semua). Contoh: --tables users,orders")
	rootCmd.PersistentFlags().StringSliceVar(&exclude, "exclude", nil,
		"Tabel yang dikecualikan. Default: schema_migrations,goose_db_version,migrations")

	// ── Viper defaults (terendah prioritasnya) ───────────────────────────────
	viper.SetDefault("driver", "postgres")
	viper.SetDefault("exclude", []string{"schema_migrations", "goose_db_version", "migrations"})

	// ── Bind flag → viper ────────────────────────────────────────────────────
	// Karena semua flag default kosong/nil, ketika flag tidak di-set user,
	// viper fall-through ke: env → config file → SetDefault.
	_ = viper.BindPFlag("dsn", rootCmd.PersistentFlags().Lookup("dsn"))
	_ = viper.BindPFlag("driver", rootCmd.PersistentFlags().Lookup("driver"))
	_ = viper.BindPFlag("tables", rootCmd.PersistentFlags().Lookup("tables"))
	_ = viper.BindPFlag("exclude", rootCmd.PersistentFlags().Lookup("exclude"))

	// DATABASE_URL env var → key "dsn"
	_ = viper.BindEnv("dsn", "DATABASE_URL")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		// Cari .gormgen.yaml di working dir (CWD saat binary dijalankan)
		viper.SetConfigName(".gormgen")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
	}
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintf(os.Stderr, "ℹ️  Menggunakan config file: %s\n", viper.ConfigFileUsed())
	}
}

// ─── Resolver helpers ────────────────────────────────────────────────────────
// Semua resolver cukup baca dari viper — viper sudah menangani prioritas
// flag > env > config file > default secara otomatis.

func resolveDSN() (string, error) {
	d := viper.GetString("dsn")
	if d == "" {
		return "", fmt.Errorf(
			"DSN tidak ditemukan.\n" +
				"  Gunakan salah satu:\n" +
				"    --dsn \"postgres://user:pass@localhost/db\"\n" +
				"    export DATABASE_URL=\"postgres://...\"\n" +
				"    Buat .gormgen.yaml dengan field: dsn: \"postgres://...\"",
		)
	}
	return d, nil
}

func resolveDriver() string {
	return viper.GetString("driver") // default "postgres" via SetDefault
}

func resolveTables() []string {
	return viper.GetStringSlice("tables") // kosong = semua tabel
}

func resolveExclude() []string {
	return viper.GetStringSlice("exclude") // default list via SetDefault
}
