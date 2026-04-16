package generator

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// ─── Options ────────────────────────────────────────────────────────────────

// EntityOptions adalah konfigurasi untuk GenerateEntities.
type EntityOptions struct {
	OutDir        string   // folder output entity (default: ./internal/entity)
	Tables        []string // tabel spesifik; kosong = semua
	ExcludeTables []string // tabel yang dikecualikan
}

// ─── Entry Point ─────────────────────────────────────────────────────────────

// GenerateEntities menjalankan smart-sync entity generation.
// File yang sudah ada diupdate hanya pada bagian SECTION markers.
func GenerateEntities(db *gorm.DB, opts EntityOptions) error {
	outDir := opts.OutDir
	if outDir == "" {
		outDir = "./internal/entity"
	}
	tmpDir := filepath.Join(outDir, "_tmp_gen")

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat output dir %s: %w", outDir, err)
	}

	// ── 1. Generate raw models ke tmp dir ───────────────────────────────
	g := gen.NewGenerator(gen.Config{
		OutPath:          tmpDir,
		ModelPkgPath:     tmpDir,
		Mode:             gen.WithoutContext | gen.WithDefaultQuery,
		FieldNullable:    true,
		FieldWithTypeTag: true,
	})
	g.UseDB(db)
	g.WithDataTypeMap(dataTypeMap())

	tableList, err := getTables(db, opts.Tables, opts.ExcludeTables)
	if err != nil {
		return err
	}
	if len(tableList) == 0 {
		log.Println("⚠️  Tidak ada tabel yang ditemukan untuk di-generate.")
		return nil
	}

	log.Printf("📋 Ditemukan %d tabel: %v", len(tableList), tableList)
	for _, t := range tableList {
		g.GenerateModel(t)
	}
	g.Execute()

	// ── 2. Sync ke entity dir dengan SECTION markers ─────────────────────
	var generatedStructs []string

	namingStrategy := db.NamingStrategy

	for _, tableName := range tableList {
		structName := namingStrategy.SchemaName(tableName)
		fields := extractStructFields(tmpDir, structName)
		if fields == "" {
			log.Printf("❌ Gagal ekstrak fields untuk tabel: %s (struct: %s)", tableName, structName)
			continue
		}

		if err := syncEntityFile(db, tableName, structName, fields, outDir); err != nil {
			log.Printf("❌ Gagal sync file untuk %s: %v", tableName, err)
			continue
		}
		generatedStructs = append(generatedStructs, structName)
	}

	// ── 3. Update all.go registry ────────────────────────────────────────
	if len(generatedStructs) > 0 {
		if err := writeAllRegistry(generatedStructs, outDir); err != nil {
			log.Printf("⚠️  Gagal menulis all.go: %v", err)
		}
	}

	// ── 4. Cleanup tmp dir ───────────────────────────────────────────────
	if err := os.RemoveAll(tmpDir); err != nil {
		log.Printf("⚠️  Gagal hapus tmp dir %s: %v", tmpDir, err)
	} else {
		log.Printf("🧹 Tmp dir dihapus: %s", tmpDir)
	}

	log.Printf("✅ Entity generation selesai. %d file di-generate/diupdate.", len(generatedStructs))
	return nil
}

// ─── Extract & Sync ──────────────────────────────────────────────────────────

// extractStructFields mencari body struct dari tmp dir hasil gorm/gen.
func extractStructFields(dir, structName string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		re := regexp.MustCompile(`(?s)type ` + regexp.QuoteMeta(structName) + ` struct \{(.*?)\n\}`)
		m := re.FindStringSubmatch(string(content))
		if len(m) > 1 {
			return strings.Trim(m[1], "\n")
		}
	}
	return ""
}

// syncEntityFile membuat atau mengupdate satu file entity.
func syncEntityFile(db *gorm.DB, tableName, structName, fields, outDir string) error {
	// Normalisasi: ganti *[]Type menjadi []Type
	reSlicePtr := regexp.MustCompile(`\*(\[\]\w+)`)
	fields = reSlicePtr.ReplaceAllString(fields, "$1")

	// Nama file mengikuti singular table name convention
	fileStrategy := schema.NamingStrategy{SingularTable: true}
	fileName := fileStrategy.TableName(structName) + ".go"
	filePath := filepath.Join(outDir, fileName)

	tableNameContent := buildTableNameSection(tableName, structName)
	importBlock := buildImportBlock(fields)

	// File baru
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		content := fmt.Sprintf(
			"package entity\n\n%s\n\n// [SECTION: TABLE_NAME: START] - DO NOT REMOVE\n%s\n\n// [SECTION: TABLE_NAME: END] - DO NOT REMOVE\n\ntype %s struct {\n\t// [SECTION: BASE: START] - DO NOT REMOVE\n%s\n\t// [SECTION: BASE: END] - DO NOT REMOVE\n}\n",
			importBlock, tableNameContent, structName, fields,
		)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return err
		}
		log.Printf("✨ Created  : %s", fileName)
		return nil
	}

	// Update file yang sudah ada
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	content := string(raw)

	// Update TABLE_NAME section
	reTable := regexp.MustCompile(`(?s)// \[SECTION: TABLE_NAME: START\] - DO NOT REMOVE.*?// \[SECTION: TABLE_NAME: END\] - DO NOT REMOVE`)
	content = reTable.ReplaceAllString(content,
		"// [SECTION: TABLE_NAME: START] - DO NOT REMOVE\n"+tableNameContent+"\n\n// [SECTION: TABLE_NAME: END] - DO NOT REMOVE")

	// Update BASE section
	reBase := regexp.MustCompile(`(?s)// \[SECTION: BASE: START\] - DO NOT REMOVE.*?// \[SECTION: BASE: END\] - DO NOT REMOVE`)
	content = reBase.ReplaceAllString(content,
		"// [SECTION: BASE: START] - DO NOT REMOVE\n"+fields+"\n\t// [SECTION: BASE: END] - DO NOT REMOVE")

	// Update import block
	reImport := regexp.MustCompile(`(?s)import \(.*?\)`)
	content = reImport.ReplaceAllString(content, importBlock)

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return err
	}
	log.Printf("🔄 Updated  : %s", fileName)
	return nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func buildTableNameSection(tableName, structName string) string {
	return fmt.Sprintf(
		"const TableName%s = \"%s\"\n\nfunc (*%s) TableName() string {\n\treturn TableName%s\n}",
		structName, tableName, structName, structName,
	)
}

func buildImportBlock(fields string) string {
	imports := []string{`"gorm.io/gorm"`}
	if strings.Contains(fields, "time.Time") {
		imports = append(imports, `"time"`)
	}
	if strings.Contains(fields, "datatypes.JSON") {
		imports = append(imports, `"gorm.io/datatypes"`)
	}
	return "import (\n\t" + strings.Join(imports, "\n\t") + "\n)"
}

// ─── Registry (all.go) ───────────────────────────────────────────────────────

const allRegistryTmpl = `// Code generated by gormgen. DO NOT EDIT.
// Jalankan "gormgen entity" untuk regenerate.

package entity

// All berisi semua entity model.
// Berguna untuk GORM AutoMigrate:
//   db.AutoMigrate(entity.All...)
var All = []interface{}{
{{- range .Names }}
	&{{ . }}{},
{{- end }}
}
`

func writeAllRegistry(structNames []string, outDir string) error {
	filePath := filepath.Join(outDir, "all.go")

	f, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer func() {
		if err := f.Close(); err != nil {
			return
		}
	}()

	tmpl, err := template.New("all").Parse(allRegistryTmpl)
	if err != nil {
		return err
	}

	data := struct{ Names []string }{Names: structNames}
	if err := tmpl.Execute(f, data); err != nil {
		return err
	}

	log.Printf("📋 Registry  : %s (%d models)", filePath, len(structNames))
	return nil
}
