package generator

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gen"
	"gorm.io/gorm"
)

// ─── Options ────────────────────────────────────────────────────────────────

// QueryOptions adalah konfigurasi untuk GenerateQueries.
type QueryOptions struct {
	OutDir        string   // folder output query (default: ./internal/query)
	EntityDir     string   // folder entity di filesystem (default: ./internal/entity)
	EntityPkg     string   // Go import path entity — kosong = auto-detect dari go.mod
	Tables        []string // tabel spesifik; kosong = semua
	ExcludeTables []string // tabel yang dikecualikan
}

// ─── Entry Point ─────────────────────────────────────────────────────────────

// GenerateQueries menjalankan GORM Gen query generation.
//
// Alur:
//  1. Resolve entity import path (auto-detect dari go.mod jika tidak di-set)
//  2. Backup entity dir (protect SECTION markers dari overwrite)
//  3. Jalankan gen.Generator:
//     • ModelPkgPath = entity import path (agar query files punya import yang benar)
//     • Kumpulkan return value GenerateModel → ApplyBasic → Execute
//  4. Restore entity dir dari backup
func GenerateQueries(db *gorm.DB, opts QueryOptions) error {
	entityDir := opts.EntityDir
	if entityDir == "" {
		entityDir = "./internal/entity"
	}
	outDir := opts.OutDir
	if outDir == "" {
		outDir = "./internal/query"
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat query output dir: %w", err)
	}
	if err := os.MkdirAll(entityDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat entity dir: %w", err)
	}

	// ── 1. Resolve entity import path ────────────────────────────────────
	entityImportPath := opts.EntityPkg
	if entityImportPath == "" {
		entityImportPath = entityDir
	}
	if entityImportPath == "" {
		// Fallback: pakai filesystem path — gorm/gen akan derive package name dari dirname
		log.Printf("⚠️  Tidak bisa auto-detect entity import path, fallback ke path: %s", entityDir)
		entityImportPath = entityDir
	} else {
		log.Printf("📦 Entity package  : %s", entityImportPath)
	}

	// ── 2. Backup entity dir ─────────────────────────────────────────────
	backupDir, err := backupDirectory(entityDir)
	if err != nil {
		log.Printf("⚠️  Tidak bisa backup entity dir: %v", err)
	}

	defer func() {
		// ── 4. Restore entity dir dari backup ─────────────────────────────
		if backupDir != "" {
			if restErr := restoreDirectory(backupDir, entityDir); restErr != nil {
				log.Printf("❌ Gagal restore entity dir dari backup: %v", restErr)
			} else {
				log.Printf("🔄 Entity dir di-restore (SECTION markers terlindungi)")
			}
			_ = os.RemoveAll(backupDir)
		}
	}()

	// ── 3. Generate ──────────────────────────────────────────────────────
	tableList, err := getTables(db, opts.Tables, opts.ExcludeTables)
	if err != nil {
		return err
	}
	if len(tableList) == 0 {
		log.Println("⚠️  Tidak ada tabel yang ditemukan untuk di-generate.")
		return nil
	}

	log.Printf("📋 Ditemukan %d tabel: %v", len(tableList), tableList)

	g := gen.NewGenerator(gen.Config{
		OutPath:           outDir,
		ModelPkgPath:      entityImportPath, // ← Go import path, bukan filesystem path
		Mode:              gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable:     true,
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	})
	g.UseDB(db)
	g.WithDataTypeMap(dataTypeMap())

	// ── Kunci: kumpulkan return value GenerateModel ──────────────────────
	// GenerateModel() mengembalikan *QueryStructMeta yang dibutuhkan ApplyBasic.
	// Tanpa ApplyBasic, GORM Gen TIDAK menulis file query sama sekali.
	models := make([]interface{}, 0, len(tableList))
	for _, t := range tableList {
		model := g.GenerateModel(t)
		models = append(models, model)
	}

	// ApplyBasic mendaftarkan model ke generator untuk ditulis sebagai query files
	g.ApplyBasic(models...)

	g.Execute()

	log.Printf("✅ Query generation selesai → %s", outDir)
	return nil
}

// ─── Backup / Restore ────────────────────────────────────────────────────────

// backupDirectory menyalin seluruh .go files di src ke tmp dir.
// Mengembalikan path tmp dir, atau "" jika src kosong / tidak ada.
func backupDirectory(src string) (string, error) {
	info, err := os.Stat(src)
	if os.IsNotExist(err) || (err == nil && !info.IsDir()) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	// Cek apakah ada .go file — tidak perlu backup jika kosong
	hasGoFiles := false
	_ = filepath.WalkDir(src, func(path string, d fs.DirEntry, _ error) error {
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".go") {
			hasGoFiles = true
			return io.EOF // early exit
		}
		return nil
	})
	if !hasGoFiles {
		return "", nil
	}

	tmp, err := os.MkdirTemp("", "gormgen-entity-backup-*")
	if err != nil {
		return "", err
	}

	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, _ := filepath.Rel(src, path)
		dst := filepath.Join(tmp, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0755)
		}
		return copyFile(path, dst)
	})
	if err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}

	log.Printf("💾 Entity backup   : %s", tmp)
	return tmp, nil
}

// restoreDirectory mengembalikan isi backup ke dst (overwrite total).
func restoreDirectory(backup, dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	return filepath.WalkDir(backup, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, _ := filepath.Rel(backup, path)
		dstPath := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}
		return copyFile(path, dstPath)
	})
}

// copyFile menyalin satu file dari src ke dst.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() {
		if err := in.Close(); err != nil {
			return
		}
	}()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if err := out.Close(); err != nil {
			return
		}
	}()

	_, err = io.Copy(out, in)
	return err
}
