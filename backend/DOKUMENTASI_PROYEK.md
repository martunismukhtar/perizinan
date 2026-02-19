# Dokumentasi Proyek SITRAB Map API

> **Versi Dokumen:** 1.0  
> **Tanggal Pembuatan:** 14 Februari 2026  
> **Status:** Aktif  
> **Bahasa:** Indonesia

---

## 📋 Daftar Isi

1. [Ikhtisar Proyek](#ikhtisar-proyek)
2. [Arsitektur Teknis](#arsitektur-teknis)
3. [Struktur Folder](#struktur-folder)
4. [Komponen Utama](#komponen-utama)
5. [API Endpoints](#api-endpoints)
6. [Konfigurasi Database](#konfigurasi-database)
7. [Panduan Instalasi](#panduan-instalasi)
8. [Panduan Pengembangan](#panduan-pengembangan)
9. [Refactoring & Arsitektur Clean](#refactoring--arsitektur-clean)
10. [Deployment](#deployment)

---

## 🎯 Ikhtisar Proyek

### Deskripsi
**SITRAB Map API** adalah API backend berbasis Go yang digunakan untuk menyajikan data peta vektor (Mapbox Vector Tiles - MVT) untuk kebutuhan SITRAB (Sistem Informasi Tata Ruang Barat). API ini mengambil data spasial dari database PostgreSQL/PostGIS dan mengkonversinya menjadi tile format MVT yang dapat digunakan oleh aplikasi peta modern.

### Fitur Utama
- ✅ **Mapbox Vector Tiles (MVT)** - Menyajikan peta vektor dengan ukuran file kecil
- ✅ **Multi-Database Support** - Mendukung koneksi ke beberapa database sekaligus
- ✅ **Caching Layer** - File-based caching untuk tile yang sudah digenerate
- ✅ **Async Tile Generation** - Background processing untuk pembuatan tile
- ✅ **Clean Architecture** - Arsitektur yang terstruktur dengan pemisahan concern yang jelas
- ✅ **RESTful API** - API yang sesuai dengan standar REST
- ✅ **Swagger Documentation** - Dokumentasi API otomatis
- ✅ **Graceful Shutdown** - Penutupan service yang aman

### Teknologi Utama
| Teknologi | Versi | Penggunaan |
|-----------|-------|------------|
| Go | 1.25.3 | Bahasa pemrograman utama |
| Fiber | v2.52.9 | Web framework |
| PostgreSQL | - | Database spasial dengan PostGIS |
| pgx/v5 | v5.7.6 | PostgreSQL driver & connection pool |
| Docker | - | Containerization |
| Swagger | v1.16.6 | API documentation |

---

## 🏗️ Arsitektur Teknis

### Prinsip Arsitektur
Proyek ini menggunakan **Clean Architecture** dengan pemisahan yang jelas antara layer:

```
┌─────────────────────────────────────────────────────────┐
│                    Presentation Layer                    │
│                    (Handlers)                            │
│  - Menangani HTTP request/response                      │
│  - Validasi input                                        │
│  - Routing                                               │
└────────────────────┬────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────┐
│                    Application Layer                     │
│                    (Services)                            │
│  - Business logic                                        │
│  - Orchestrate repositories                              │
│  - Cache management                                      │
└────────────────────┬────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────┐
│                    Domain Layer                          │
│              (Entities & Value Objects)                 │
│  - Core business logic                                   │
│  - Domain rules                                          │
└────────────────────┬────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────┐
│                  Data Access Layer                       │
│                   (Repositories)                        │
│  - Database queries                                      │
│  - Data mapping                                          │
└────────────────────┬────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────┐
│              Database & External Services                │
└─────────────────────────────────────────────────────────┘
```

### Alur Request

```
1. Client Request
   ↓
2. Fiber Router (Middleware)
   ↓
3. Handler (Parse & Validate)
   ↓
4. Service (Business Logic)
   ↓
5. Repository (SQL Query)
   ↓
6. Database (PostgreSQL/PostGIS)
   ↓
7. Response (MVT Tile / JSON)
```

---

## 📁 Struktur Folder

### Root Directory
```
map-api/
├── src/                      # Legacy implementation (sedang di-refactor)
│   ├── app.go               # Main application entry point
│   ├── config/              # Konfigurasi database & environment
│   ├── handler/             # HTTP handlers (legacy)
│   ├── pkg/                 # Paket-paket legacy
│   ├── cache/               # Cache management
│   ├── route/               # Route definitions
│   └── utils/               # Utility functions
│
├── internal/                # New clean architecture implementation ✨
│   ├── domain/              # Domain layer (entities & value objects)
│   │   ├── entity/          # Core business entities
│   │   └── valueobject/     # Value objects (coordinate, bbox, etc.)
│   ├── repository/          # Data access layer
│   ├── service/             # Application layer (business logic)
│   ├── handler/             # Presentation layer (HTTP handlers)
│   └── error/               # Custom error handling
│
├── docs/                    # Dokumentasi proyek
│   ├── DOKUMENTASI_PROYEK.md       # Dokumentasi ini
│   ├── PROJECT_REFACTOR_BLUEPRINT.md # Blueprint refactoring
│   ├── swagger.json / swagger.yaml  # API documentation
│   └── ...                     # Dokumentasi teknis lainnya
│
├── userdb/                  # Konfigurasi database per-store
│   ├── sitrab.json         # Database config untuk sitrab
│   └── sijjabar.json       # Database config untuk sijjabar
│
├── mbtiles/                # File MBTiles (pre-generated tiles)
│   ├── peta_gambut.mbtiles
│   └── peta_pola_ruang.mbtiles
│
├── tilecache/              # Folder cache untuk tile yang di-generate
│
├── logs/                   # Log files
│
├── .air.toml              # Air (hot reload) configuration
├── .dockerignore          # Docker ignore rules
├── Dockerfile             # Docker image for development
├── Dockerfile.production  # Docker image for production
├── docker-compose.yaml    # Docker compose configuration
├── go.mod / go.sum        # Go module dependencies
├── Makefile               # Build automation
└── .gitignore             # Git ignore rules
```

### Detail Struktur `internal/` (Gold Standard)
```
internal/
├── domain/
│   ├── entity/
│   │   ├── tile.go         # Tile entity dengan domain logic
│   │   └── layer.go        # Layer entity
│   └── valueobject/
│       ├── coordinate.go   # Koordinat geografis
│       └── bbox.go         # Bounding box logic
│
├── repository/
│   └── tile/
│       ├── repository.go       # Interface repository
│       └── repository_sql.go   # Implementasi PostgreSQL
│
├── service/
│   └── tile/
│       └── service.go          # Business logic & orchestration
│
├── handler/
│   └── tile/
│       ├── handler.go          # HTTP handlers
│       ├── request.go          # Request DTOs & validation
│       └── response.go         # Response helpers
│
└── error/
    └── errors.go               # Custom error types
```

---

## 🧩 Komponen Utama

### 1. Main Application (`src/app.go`)

Entry point aplikasi yang menginisialisasi semua komponen:

**Responsibilitas:**
- Inisialisasi database connections
- Setup Fiber web framework
- Register middleware (CORS, rate limiting)
- Setup routing (legacy & new handlers)
- Graceful shutdown handling

**Cronology Startup:**
1. Load environment variables
2. Init database connections
3. Setup Fiber app
4. Register middleware
5. Register routes
6. Start server
7. Handle shutdown signals

### 2. Configuration (`src/config/`)

**File Utama:**
- `loadconfig.go` - Load environment variables
- `initdb.go` - Inisialisasi database connection pool
- `swagger.go` - Setup Swagger documentation

**Fitur:**
- Multi-database support via configuration files di `userdb/`
- Connection pooling dengan pgx/v5
- Graceful connection closing
- Dynamic repository factory pattern

**Contoh Konfigurasi Database (`userdb/sitrab.json`):**
```json
{
  "DBNAME": "sitrab_db",
  "DBUSER": "sitrab_user",
  "DBPASSWORD": "password123",
  "HOST": "localhost",
  "PORT": "5432",
  "SCHEMA": "public",
  "MAX_CONNS": "20",
  "MAX_CONN_LIFETIME": "1h",
  "MAX_CONN_IDLE_TIME": "30m",
  "HEALTH_CHECK_PERIOD": "1m"
}
```

### 3. Domain Layer (`internal/domain/`)

**Entities:**
- `Tile` - Merepresentasikan tile peta vektor
- `Layer` - Merepresentasikan layer/tabel peta

**Value Objects:**
- `Coordinate` - Koordinat geografis (lon, lat)
- `BBox` - Bounding box (minLon, minLat, maxLon, maxLat)

**Konsep:**
- Domain logic penting tetap di sini
- Immutable objects
- Rich domain models dengan behavior

### 4. Repository Layer (`internal/repository/`)

**Interface:**
```go
type Repository interface {
    GetMvtTile(ctx, schema, layer, store string, z, x, y int) ([]byte, error)
    GetColumns(ctx, schema, layer string) ([]string, error)
    GetPublishColumns(ctx, layer string) ([]string, error)
    GetLegend(ctx, layer string) ([]map[string]string, error)
    GetExtentFromTable(ctx, schema, layer string, geomId int) (*valueobject.BBox, error)
}
```

**Implementasi:**
- `repository_sql.go` - PostgreSQL/PostGIS implementation
- Menggunakan parameterized queries (SQL injection prevention)
- Context propagation untuk timeout/cancellation
- Error wrapping untuk proper error chain

### 5. Service Layer (`internal/service/`)

**Responsibilitas:**
- Business logic & validation
- Orchestrate repository calls
- Cache management (column cache)
- Background tile generation dengan worker pool
- File cache management

**Fitur Kunci:**
- Worker pool pattern untuk concurrent tile generation
- Deduplication untuk menghindari duplikasi tile generation
- Atomic file operations untuk cache writing
- Context-aware operations
- Graceful shutdown support

### 6. Handler Layer (`internal/handler/`)

**Responsibilitas:**
- Parse & validate HTTP requests
- Call service layer
- Format responses
- Error handling & status code mapping

**File Structure:**
- `handler.go` - HTTP handler implementations
- `request.go` - Request DTOs dengan validation
- `response.go` - Response helpers (JSONSuccess, JSONError, dll)

---

## 🌐 API Endpoints

### Versi Baru (v2) - Clean Architecture
**Base URL:** `/api/v2`

| Endpoint | Method | Deskripsi | Response |
|----------|--------|-----------|----------|
| `/tiles/:store/:schema/:layer/:z/:x/:y.pbf` | GET | Ambil MVT tile | Binary (application/vnd.mapbox-vector-tile) |
| `/get-columns/:store/:schema/:layer` | GET | Ambil kolom tabel | JSON array kolom |
| `/legend/:store/:layer` | GET | Ambil legend layer | JSON array legend |
| `/generate-mvt-tile/:store/:schema/:layer` | GET | Generate tile untuk layer | JSON message |
| `/generate-tile-by-bbox/:store/:schema/:layer` | POST | Generate tile dalam bbox | JSON message |
| `/generate-tile-by-id/:store/:schema/:layer/:geomId` | GET | Generate tile untuk geometry spesifik | JSON message |
| `/delete-tile-cache/:store/:schema/:layer/:geomId` | GET | Hapus tile cache untuk geometry | JSON message |
| `/reset-column-cache/:schema/:layer` | GET | Reset cache kolom | JSON message |

### Versi Lama (v1) - Legacy
**Base URL:** `/api` (tanpa /v2)

| Endpoint | Method | Deskripsi |
|----------|--------|-----------|
| `/get-columns/:store/:schema/:layer` | GET | Ambil kolom tabel |
| `/generate-mvt-tile/:store/:schema/:layer` | GET | Generate tile untuk layer |
| `/tiles/:store/:schema/:layer/:z/:x/:y.pbf` | GET | Ambil MVT tile |
| `/legend/:store/:layer` | GET | Ambil legend layer |
| `/reset-column-cache/:schema/:layer` | GET | Reset cache kolom |
| `/generate-tile-by-bbox/:store/:schema/:layer` | POST | Generate tile dalam bbox |

### Detail Endpoints

#### 1. Get MVT Tile
**URL:** `GET /api/v2/tiles/:store/:schema/:layer/:z/:x/:y.pbf`

**Parameter:**
- `store` - Nama database store (e.g., sitrab, sijjabar)
- `schema` - Nama schema database
- `layer` - Nama tabel/layer
- `z` - Zoom level (0-18)
- `x` - Tile X coordinate
- `y` - Tile Y coordinate

**Response:** Binary data MVT (gzip-compressed)

**Example:**
```bash
curl -X GET "http://pupracehbarat.id:8080/api/v2/tiles/sitrab/public/peta_ruang/10/512/345.pbf" \
  --output tile.pbf
```

#### 2. Get Columns
**URL:** `GET /api/v2/get-columns/:store/:schema/:layer`

**Response:**
```json
{
  "success": true,
  "data": {
    "columns": ["gid", "nama", "jenis", "geom"]
  }
}
```

#### 3. Get Legend
**URL:** `GET /api/v2/legend/:store/:layer`

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "label": "Kawasan Lindung",
      "color": "#FF0000",
      "size": "10px"
    }
  ]
}
```

#### 4. Generate Tile by BBox
**URL:** `POST /api/v2/generate-tile-by-bbox/:store/:schema/:layer`

**Request Body:**
```json
{
  "bbox": [106.8, -6.2, 107.0, -6.0]
}
```

**Response:**
```json
{
  "success": true,
  "message": "Tile generation started for specified bounding box"
}
```

---

## 💾 Konfigurasi Database

### Multi-Database Support
API ini mendukung koneksi ke beberapa database PostgreSQL sekaligus menggunakan konfigurasi file di folder `userdb/`.

### Format Konfigurasi
```json
{
  "DBNAME": "database_name",
  "DBUSER": "database_user",
  "DBPASSWORD": "database_password",
  "HOST": "localhost",
  "PORT": "5432",
  "SCHEMA": "public",
  "MAX_CONNS": "20",
  "MAX_CONN_LIFETIME": "1h",
  "MAX_CONN_IDLE_TIME": "30m",
  "HEALTH_CHECK_PERIOD": "1m"
}
```

### Environment Variables
```bash
# Database Configuration
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USERNAME=default_user
DATABASE_PASSWORD=default_password
DATABASE_NAME=default_database
DATABASE_SSL=disable

# Connection Pool
DATABASE_MAXCONNECTIONS=20

# Server Configuration
SERVER_PORT=8080
SERVER_PREFORK=false
```

### Connection Pooling
API menggunakan pgx/v5 connection pool dengan fitur:
- **Max Connections** - Maksimal koneksi yang dibuka (default: 4-20)
- **Min Connections** - Minimal koneksi yang dipertahankan
- **Max Connection Lifetime** - Maksimal umur koneksi sebelum direfresh
- **Max Idle Time** - Maksimal waktu idle sebelum koneksi ditutup
- **Health Check Period** - Interval health check untuk koneksi

---

## 🚀 Panduan Instalasi

### Prerequisites
- Go 1.25.3 atau higher
- PostgreSQL 12+ dengan PostGIS extension
- Docker & Docker Compose (opsional)

### Instalasi Lokal

1. **Clone Repository**
```bash
git clone git@github.com:martunismukhtar/app-sitrab.git
cd app-sitrab
```

2. **Install Dependencies**
```bash
go mod download
```

3. **Setup Environment Variables**
```bash
cp .env.example .env
# Edit .env dengan konfigurasi Anda
```

4. **Setup Database Configuration**
```bash
# Buat file konfigurasi untuk setiap database di folder userdb/
# Contoh: userdb/sitrab.json
cat > userdb/sitrab.json <<EOF
{
  "DBNAME": "sitrab_db",
  "DBUSER": "sitrab_user",
  "DBPASSWORD": "your_password",
  "HOST": "localhost",
  "PORT": "5432",
  "SCHEMA": "public",
  "MAX_CONNS": "20"
}
EOF
```

5. **Jalankan Aplikasi**
```bash
# Development mode dengan hot reload (air)
air

# Atau langsung dengan go run
go run src/app.go
```

6. **Verifikasi**
```bash
curl http://localhost:8080/health
# Expected response: {"status":"ok","message":"service is running"}
```

### Instalasi dengan Docker

1. **Build Docker Image**
```bash
docker build -t sitrab-map-api:latest .
```

2. **Jalankan dengan Docker Compose**
```bash
docker-compose up -d
```

3. **Cek Logs**
```bash
docker-compose logs -f
```

---

## 👨‍💻 Panduan Pengembangan

### Workflow Pengembangan

1. **Buat Branch Baru**
```bash
git checkout -b feature/nama-feature
```

2. **Kembangkan Fitur**
- Ikuti struktur folder `internal/` untuk fitur baru
- Refer to `PROJECT_REFACTOR_BLUEPRINT.md` untuk patterns

3. **Testing**
```bash
# Jalankan tests
go test ./...

# Test dengan coverage
go test -cover ./...
```

4. **Code Review**
- Pull request ke main branch
- Review dari peers
- Pastikan compliance dengan blueprint

5. **Merge & Deploy**
```bash
git checkout main
git merge feature/nama-feature
```

### Menambahkan Modul Baru

Ikuti template di `PROJECT_REFACTOR_BLUEPRINT.md`:

```bash
# 1. Buat struktur folder
mkdir -p internal/{modul}/{entity,repository,service,handler}

# 2. Buat entity
cat > internal/{modul}/domain/entity/{modul}.go <<EOF
package entity

type {Modul} struct {
    ID   int
    Name string
}
EOF

# 3. Buat repository interface
cat > internal/{modul}/repository/{modul}/repository.go <<EOF
package {modul}

import "context"

type Repository interface {
    Get(ctx context.Context, id int) (*entity.{Modul}, error)
    // ...
}
EOF

# 4. Implementasi repository, service, dan handler
# (Refer to blueprint untuk template lengkap)
```

### Hot Reload Development

Gunakan **Air** untuk hot reload selama development:

**Install Air:**
```bash
go install github.com/cosmtrek/air@latest
```

**Run Air:**
```bash
air
```

### Debugging

**Log Levels:**
```go
apperr.LogError(fmt.Errorf("error message")) // Log error
fmt.Println("debug message") // Debug output (temporary)
```

**View Logs:**
```bash
# Development logs output to stdout
tail -f logs/app.log
```

---

## 🔄 Refactoring & Arsitektur Clean

### Status Refactoring
Proyek sedang dalam proses migrasi dari arsitektur legacy (`src/`) ke clean architecture (`internal/`).

### Modul Gold Standard: Tile Module
Modul `internal/` adalah referensi standar (Gold Module) untuk refactoring seluruh proyek.

### Perbandingan Legacy vs Clean Architecture

| Aspect | Legacy (`src/`) | Clean (`internal/`) |
|--------|----------------|-------------------|
| File handler | 420+ lines, mixed concerns | ~120 lines, focused |
| File service | 680+ lines, monolithic | ~130 lines, clean |
| File repository | 280 lines, SQL injection risk | ~250 lines, parameterized |
| Separation of concerns | ❌ Low | ✅ High |
| Testability | ❌ Difficult | ✅ Easy |
| Dependency injection | ❌ Global state | ✅ Constructor injection |
| Error handling | ❌ Inconsistent | ✅ Consistent |

### Strategi Migrasi

**Phase 1: Paralel Implementation** (Current)
- Legacy handlers tetap di `src/handler/`
- New handlers di `internal/handler/`
- Route ke legacy untuk stability

**Phase 2: Gradual Migration**
- A/B test dengan sample traffic
- Monitor performance & behavior
- Fix issues yang muncul

**Phase 3: Complete Migration**
- Switch route ke new handlers
- Remove legacy code
- Update imports

### Blueprint Refactoring
Lihat dokumentasi lengkap di: `docs/PROJECT_REFACTOR_BLUEPRINT.md`

**Isi Blueprint:**
- Struktur folder standar
- Template repository, service, handler
- Aturan error handling
- Pattern untuk context & transaction
- Template unit tests
- Checklist refactoring

---

## 🚢 Deployment

### Docker Deployment

**Build Production Image:**
```bash
docker build -f Dockerfile.production -t sitrab-map-api:prod .
```

**Run Container:**
```bash
docker run -d \
  --name sitrab-map-api \
  -p 8080:8080 \
  -e DATABASE_HOST=db-host \
  -e DATABASE_PASSWORD=secure-password \
  -v $(pwd)/userdb:/app/userdb \
  -v $(pwd)/tilecache:/app/tilecache \
  sitrab-map-api:prod
```

### Environment Variables untuk Production

```bash
# Production
SERVER_PORT=8080
SERVER_PREFORK=true

# Database
DATABASE_HOST=prod-db-host
DATABASE_PORT=5432
DATABASE_USERNAME=prod_user
DATABASE_PASSWORD=prod_secure_password
DATABASE_NAME=sitrab_prod
DATABASE_SSL=require

# Connection Pool
DATABASE_MAXCONNECTIONS=50
```

### Health Check

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "ok",
  "message": "service is running"
}
```

### Monitoring

**Metrics yang perlu dipantau:**
- HTTP response times
- Error rates (4xx, 5xx)
- Database connection pool usage
- Tile cache hit rate
- Worker pool utilization
- Disk usage (tilecache folder)

**Log yang penting:**
- Tile generation logs
- Database connection errors
- Worker pool errors
- Context cancellation logs

---

## 📚 Referensi & Sumber Daya

### Dokumentasi Internal
- [PROJECT_REFACTOR_BLUEPRINT.md](./PROJECT_REFACTOR_BLUEPRINT.md) - Blueprint standar refactoring
- [ENGINEERING_CONSTITUTION.md](./ENGINEERING_CONSTITUTION.md) - Konstitusi engineering (jika ada)
- [CONCURRENCY_IMPLEMENTATION_REPORT.md](./CONCURRENCY_IMPLEMENTATION_REPORT.md) - Laporan implementasi concurrency

### Eksternal
- [Go Documentation](https://go.dev/doc/)
- [Fiber Framework](https://docs.gofiber.io/)
- [pgx PostgreSQL Driver](https://github.com/jackc/pgx)
- [Mapbox Vector Tile Spec](https://github.com/mapbox/vector-tile-spec)
- [PostGIS Documentation](https://postgis.net/documentation/)

### Best Practices
- [Effective Go](https://go.dev/doc/effective_go)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)

---

## 🤝 Kontribusi

### Guidelines
1. Ikuti structure folder di `internal/` untuk fitur baru
2. Refer to `PROJECT_REFACTOR_BLUEPRINT.md` untuk patterns
3. Tulis tests untuk setiap komponen baru
4. Update dokumentasi saat ada perubahan signifikan
5. Code review wajib sebelum merge ke main

### Code Review Checklist
- [ ] Mengikuti structure `internal/`
- [ ] Error handling konsisten
- [ ] Tests ditulis
- [ ] Documentation updated
- [ ] Performance tidak turun (>5%)
- [ ] Security concerns addressed

---

## 📞 Kontak & Support

### Tim Pengembang
- **Tech Lead:** [Contact]
- **Principal Engineer:** [Contact]
- **Development Team:** [Contact]

### Issues & Bug Reports
- GitHub Issues: [Repository URL]
- Email: support@sitrab.go.id

---

## 📝 Changelog

### v1.0 (Februari 2026)
- Initial clean architecture implementation
- Tile module sebagai gold standard
- Multi-database support
- Async tile generation dengan worker pool
- Graceful shutdown implementation
- Comprehensive documentation

---

## 📄 Lisensi

Proprietary - PT. SITRAB (Sistem Informasi Tata Ruang Barat)

---

**End of Documentation**