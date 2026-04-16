package cmd

import (
	"fmt"

	"github.com/nurularifin27/gormgen/internal/dbconn"
	"github.com/nurularifin27/gormgen/internal/generator"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	allEntityOut string
	allQueryOut  string
	allEntityPkg string
	skipQuery    bool
)

var allCmd = &cobra.Command{
	Use:   "all",
	Short: "Generate entity + query sekaligus",
	Long: `Generate GORM entity dan query files dalam satu perintah.

Urutan eksekusi:
  1. Generate entity (smart sync dengan SECTION markers)
  2. Generate query (entity yang sudah ada dilindungi)

Contoh:
  # Generate semua dengan default path
  gormgen all --dsn "postgres://user:pass@localhost/db"

  # Custom output folder
  gormgen all --dsn "postgres://..." \
    --entity-out ./domain/entity \
    --query-out  ./domain/query

  # Tabel spesifik saja
  gormgen all --dsn "postgres://..." --tables users,orders,products

  # Hanya entity (skip query)
  gormgen all --dsn "postgres://..." --skip-query

  # Hanya query (skip entity)
  gormgen all --dsn "postgres://..." --skip-entity`,

	RunE: func(cmd *cobra.Command, args []string) error {
		resolvedDSN, err := resolveDSN()
		if err != nil {
			return err
		}

		entityDir := allEntityOut
		if entityDir == "" {
			entityDir = viper.GetString("entity.out")
		}
		if entityDir == "" {
			entityDir = "./internal/entity"
		}

		queryDir := allQueryOut
		if queryDir == "" {
			queryDir = viper.GetString("query.out")
		}
		if queryDir == "" {
			queryDir = "./internal/query"
		}

		fmt.Printf("🔌 Connecting to database (%s)...\n", resolveDriver())
		db, err := dbconn.Connect(resolveDriver(), resolvedDSN)
		if err != nil {
			return fmt.Errorf("gagal connect ke database: %w", err)
		}

		tbl := resolveTables()
		exc := resolveExclude()

		fmt.Printf("📁 Entity dir     : %s\n", entityDir)
		fmt.Printf("📁 Query dir      : %s\n", queryDir)
		if len(tbl) > 0 {
			fmt.Printf("📋 Tables         : %v\n", tbl)
		} else {
			fmt.Printf("📋 Tables         : semua (kecuali: %v)\n", exc)
		}

		// ── Step 1: Entity ──────────────────────────────────────────────
		fmt.Println("\n── [1/2] Generating entity files... ──────────────────────────")
		entityOpts := generator.EntityOptions{
			OutDir:        entityDir,
			Tables:        tbl,
			ExcludeTables: exc,
		}
		if err := generator.GenerateEntities(db, entityOpts); err != nil {
			return fmt.Errorf("entity generation gagal: %w", err)
		}

		// ── Step 2: Query ───────────────────────────────────────────────
		if !skipQuery {
			fmt.Println("\n── [2/2] Generating query files... ───────────────────────────")
			queryOpts := generator.QueryOptions{
				OutDir:        queryDir,
				EntityDir:     entityDir,
				EntityPkg:     allEntityPkg,
				Tables:        tbl,
				ExcludeTables: exc,
			}
			if err := generator.GenerateQueries(db, queryOpts); err != nil {
				return fmt.Errorf("query generation gagal: %w", err)
			}
		} else {
			fmt.Println("\n── [2/2] Query generation di-skip ─────────────────────────────")
		}

		fmt.Println("\n🎉 Done!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(allCmd)

	allCmd.Flags().StringVar(&allEntityOut, "entity-out", "",
		"Output folder entity (default: ./internal/entity)")
	allCmd.Flags().StringVar(&allQueryOut, "query-out", "",
		"Output folder query (default: ./internal/query)")
	allCmd.Flags().StringVar(&allEntityPkg, "entity-pkg", "",
		"Go import path entity package (auto-detect jika kosong)")
	allCmd.Flags().BoolVar(&skipQuery, "skip-query", false,
		"Skip query generation (hanya generate entity)")
}
