package cmd

import (
	"fmt"

	"github.com/nurularifin27/gormgen/internal/dbconn"
	"github.com/nurularifin27/gormgen/internal/generator"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	queryOut       string
	queryEntityOut string
	queryEntityPkg string
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Generate GORM query files",
	Long: `Generate GORM Gen query files dari database schema.

Entity dir yang sudah ada (dengan SECTION markers) akan dilindungi —
file entity di-backup sebelum generate dan di-restore sesudahnya,
sehingga hanya query files yang berubah.

Contoh:
  # Generate semua tabel, output default
  gormgen query --dsn "postgres://user:pass@localhost/db"

  # Tabel spesifik saja
  gormgen query --dsn "postgres://..." --tables users,orders

  # Output folder custom
  gormgen query --dsn "postgres://..." --out ./domain/query --entity-out ./domain/entity

  # Dengan explicit entity package path (jika auto-detect gagal)
  gormgen query --dsn "postgres://..." --entity-pkg "github.com/myorg/myapp/internal/entity"`,

	RunE: func(cmd *cobra.Command, args []string) error {
		resolvedDSN, err := resolveDSN()
		if err != nil {
			return err
		}

		outDir := queryOut
		if outDir == "" {
			outDir = viper.GetString("query.out")
		}
		if outDir == "" {
			outDir = "./internal/query"
		}

		entityDir := queryEntityOut
		if entityDir == "" {
			entityDir = viper.GetString("entity.out")
		}
		if entityDir == "" {
			entityDir = "./internal/entity"
		}

		fmt.Printf("🔌 Connecting to database (%s)...\n", resolveDriver())
		db, err := dbconn.Connect(resolveDriver(), resolvedDSN)
		if err != nil {
			return fmt.Errorf("gagal connect ke database: %w", err)
		}

		opts := generator.QueryOptions{
			OutDir:        outDir,
			EntityDir:     entityDir,
			EntityPkg:     queryEntityPkg,
			Tables:        resolveTables(),
			ExcludeTables: resolveExclude(),
		}

		fmt.Printf("📁 Output query   : %s\n", outDir)
		fmt.Printf("📁 Entity dir     : %s\n", entityDir)
		if len(opts.Tables) > 0 {
			fmt.Printf("📋 Tables         : %v\n", opts.Tables)
		} else {
			fmt.Printf("📋 Tables         : semua (kecuali: %v)\n", opts.ExcludeTables)
		}

		return generator.GenerateQueries(db, opts)
	},
}

func init() {
	rootCmd.AddCommand(queryCmd)

	queryCmd.Flags().StringVar(&queryOut, "out", "",
		"Output folder query (default: ./internal/query)")
	queryCmd.Flags().StringVar(&queryEntityOut, "entity-out", "",
		"Folder entity yang sudah ada (default: ./internal/entity)")
	queryCmd.Flags().StringVar(&queryEntityPkg, "entity-pkg", "",
		"Go import path entity package (auto-detect jika kosong). Contoh: github.com/myorg/app/internal/entity")
}
