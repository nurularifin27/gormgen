# gormgen

Standalone CLI tool untuk generate GORM entity & query files dari database schema.

> Tidak perlu import root project — bisa dipakai di Go module mana saja.

---

## Install

```bash
go install github.com/nurularifin27/gormgen@latest
```

Atau build dari source:

```bash
git clone https://github.com/nurularifin27/gormgen
cd gormgen
go build -o gormgen .
# Pindahkan ke PATH
mv gormgen /usr/local/bin/
```

---

## Quick Start

```bash
# Set DSN via env (direkomendasikan)
export DATABASE_URL="postgres://user:pass@localhost:5432/mydb"

# Generate entity + query sekaligus (output default)
gormgen all

# Atau specify DSN langsung
gormgen all --dsn "postgres://user:pass@localhost:5432/mydb"
```

Output default:
- Entity → `./internal/entity/`
- Query  → `./internal/query/`

---

## Subcommands

### `entity` — Generate entity files

Generate GORM model struct dengan **SECTION markers**. Re-generate aman karena
hanya section `[BASE]` dan `[TABLE_NAME]` yang diupdate; custom code di luar
section aman.

```bash
# Semua tabel, output default
gormgen entity --dsn "postgres://..."

# Tabel spesifik saja
gormgen entity --dsn "postgres://..." --tables users,orders,products

# Custom output folder
gormgen entity --dsn "postgres://..." --out ./domain/entity

# Exclude tambahan
gormgen entity --dsn "postgres://..." --exclude schema_migrations,audit_log
```

**Contoh output** (`internal/entity/user.go`):

```go
package entity

import (
    "time"
    "gorm.io/gorm"
)

// [SECTION: TABLE_NAME: START] - DO NOT REMOVE
const TableNameUser = "users"

func (*User) TableName() string {
    return TableNameUser
}
// [SECTION: TABLE_NAME: END] - DO NOT REMOVE

type User struct {
    // [SECTION: BASE: START] - DO NOT REMOVE
    ID        int64          `gorm:"column:id;primaryKey" json:"id"`
    Name      string         `gorm:"column:name"          json:"name"`
    CreatedAt time.Time      `gorm:"column:created_at"    json:"created_at"`
    DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"    json:"deleted_at"`
    // [SECTION: BASE: END] - DO NOT REMOVE

    // Kamu bisa tambah custom fields/methods di sini,
    // aman dari override saat re-generate ↓
}
```

---

### `query` — Generate query files

Generate GORM Gen query files. Entity dir dilindungi dengan backup/restore
sehingga SECTION markers tetap terjaga.

```bash
# Semua tabel, output default
gormgen query --dsn "postgres://..."

# Tabel spesifik
gormgen query --dsn "postgres://..." --tables users,orders

# Custom folder
gormgen query --dsn "postgres://..." \
  --out ./domain/query \
  --entity-out ./domain/entity

# Jika auto-detect entity package gagal, specify manual
gormgen query --dsn "postgres://..." \
  --entity-pkg "github.com/myorg/myapp/internal/entity"
```

---

### `all` — Generate entity + query sekaligus

```bash
# Default paths
gormgen all --dsn "postgres://..."

# Custom paths
gormgen all --dsn "postgres://..." \
  --entity-out ./domain/entity \
  --query-out  ./domain/query

# Tabel spesifik
gormgen all --dsn "postgres://..." --tables users,orders,products

# Hanya entity (skip query)
gormgen all --dsn "postgres://..." --skip-query

# Hanya query (skip entity)
gormgen all --dsn "postgres://..." --skip-entity
```

---

## Semua Flag

### Global (berlaku untuk semua subcommand)

| Flag | Default | Keterangan |
|------|---------|------------|
| `--dsn` | _(dari DATABASE_URL)_ | Database DSN |
| `--driver` | `postgres` | Driver: `postgres`, `mysql`, `sqlite` |
| `--tables` | _(semua)_ | Tabel spesifik, contoh: `users,orders` |
| `--exclude` | `schema_migrations,...` | Tabel yang dikecualikan |
| `--config` | `.gormgen.yaml` | Path config file |

### `entity`

| Flag | Default | Keterangan |
|------|---------|------------|
| `--out` | `./internal/entity` | Output folder entity |

### `query`

| Flag | Default | Keterangan |
|------|---------|------------|
| `--out` | `./internal/query` | Output folder query |
| `--entity-out` | `./internal/entity` | Folder entity yang sudah ada |
| `--entity-pkg` | _(auto-detect)_ | Go import path entity package |

### `all`

| Flag | Default | Keterangan |
|------|---------|------------|
| `--entity-out` | `./internal/entity` | Output folder entity |
| `--query-out` | `./internal/query` | Output folder query |
| `--entity-pkg` | _(auto-detect)_ | Go import path entity package |
| `--skip-entity` | `false` | Skip entity generation |
| `--skip-query` | `false` | Skip query generation |

---

## Config File

Buat `.gormgen.yaml` di root project untuk menghindari flag berulang:

```yaml
# .gormgen.yaml
dsn: "postgres://user:pass@localhost:5432/mydb"
driver: postgres

exclude:
  - schema_migrations
  - goose_db_version
  - migrations

entity:
  out: ./internal/entity

query:
  out: ./internal/query
```

Kemudian cukup jalankan:

```bash
gormgen all
gormgen entity --tables users,orders
```

---

## DSN Examples

```bash
# PostgreSQL
DATABASE_URL="postgres://user:pass@localhost:5432/dbname"
DATABASE_URL="postgres://user:pass@localhost:5432/dbname?sslmode=disable"

# MySQL
DATABASE_URL="user:pass@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True"

# SQLite
DATABASE_URL="./data.db"
```

---

## Workflow yang Direkomendasikan

```bash
# 1. Pertama kali setup
gormgen all --dsn "$DATABASE_URL"

# 2. Setelah ada perubahan schema database
gormgen all   # update entity + query

# 3. Hanya tabel tertentu yang berubah
gormgen entity --tables users
gormgen query  --tables users

# 4. Integrasikan di Makefile
# Makefile:
gen:
    gormgen all
```

---

## Database yang Didukung

| Database | Driver | Contoh DSN |
|----------|--------|-----------|
| PostgreSQL | `postgres` | `postgres://user:pass@host/db` |
| MySQL / MariaDB | `mysql` | `user:pass@tcp(host:3306)/db` |
| SQLite | `sqlite` | `./path/to/file.db` |
