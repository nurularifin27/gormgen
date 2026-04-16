package cmd

import (
	"fmt"

	"github.com/nurularifin27/gormgen/internal/dbconn"
	"github.com/nurularifin27/gormgen/internal/generator"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var entityOut string

var entityCmd = &cobra.Command{
	Use:   "entity",
	Short: "Generate GORM entity files (dengan SECTION markers)",
	Long: `Generate GORM model entity dari database schema.

File di-generate dengan SECTION markers sehingga custom code kamu
aman saat re-generate. Hanya field [BASE] dan [TABLE_NAME] yang diupdate.

Contoh:
  # Generate semua tabel, output default
  gormgen entity --dsn "postgres://user:pass@localhost/db"

  # Tabel spesifik saja
  gormgen entity --dsn "postgres://..." --tables users,orders,products

  # Output ke folder custom
  gormgen entity --dsn "postgres://..." --out ./domain/entity

  # Exclude tambahan
  gormgen entity --dsn "postgres://..." --exclude schema_migrations,audit_logs`,

	RunE: func(cmd *cobra.Command, args []string) error {
		resolvedDSN, err := resolveDSN()
		if err != nil {
			return err
		}

		outDir := entityOut
		if outDir == "" {
			outDir = viper.GetString("entity.out")
		}
		if outDir == "" {
			outDir = "./internal/entity"
		}

		fmt.Printf("🔌 Connecting to database (%s)...\n", resolveDriver())
		db, err := dbconn.Connect(resolveDriver(), resolvedDSN)
		if err != nil {
			return fmt.Errorf("gagal connect ke database: %w", err)
		}

		opts := generator.EntityOptions{
			OutDir:        outDir,
			Tables:        resolveTables(),
			ExcludeTables: resolveExclude(),
		}

		fmt.Printf("📁 Output entity  : %s\n", outDir)
		if len(opts.Tables) > 0 {
			fmt.Printf("📋 Tables         : %v\n", opts.Tables)
		} else {
			fmt.Printf("📋 Tables         : semua (kecuali: %v)\n", opts.ExcludeTables)
		}

		return generator.GenerateEntities(db, opts)
	},
}

func init() {
	rootCmd.AddCommand(entityCmd)

	entityCmd.Flags().StringVar(&entityOut, "out", "",
		"Output folder entity (default: ./internal/entity)")
}
