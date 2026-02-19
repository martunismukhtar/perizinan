# Perizinan Backend API

Backend API untuk sistem perizinan spasial dengan dukungan upload file SHP, GeoJSON, dan style layer. Dibangun dengan Go menggunakan framework Fiber v2 dan PostgreSQL dengan PostGIS.

## Tech Stack

- **Go 1.21+** - Bahasa pemrograman
- **Fiber v2** - Web framework (Express-like)
- **PostgreSQL 15+** - Database
- **PostGIS** - Ekstensi untuk data spasial
- **pgx/v5** - PostgreSQL driver dengan connection pooling
- **JWT** - Autentikasi token-based
- **GDAL/OGR** - Processing file SHP (via ogr2ogr)

## Prerequisites

### Software yang Diperlukan

1. **Go 1.21 atau lebih baru**
   ```bash
   go version
   ```

2. **PostgreSQL 15+ dengan PostGIS**
   ```bash
   # Ubuntu/Debian
   sudo apt update
   sudo apt install postgresql-15 postgresql-15-postgis-3
   
   # macOS (Homebrew)
   brew install postgresql@15 postgis
   ```

3. **GDAL/OGR tools** (untuk processing file SHP)
   ```bash
   # Ubuntu/Debian
   sudo apt install gdal-bin ogr2ogr
   
   # macOS (Homebrew)
   brew install gdal
   ```

4. **Make** (untuk build automation)
   ```bash
   make --version
   ```

## Installation

### 1. Clone Repository

```bash
cd /home/martunis/www/perizinan/backend
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Setup Environment Variables

Copy file `.env.example` ke `.env` dan sesuaikan konfigurasi:

```bash
cp .env.example .env
```

Edit `.env` sesuai kebutuhan:

```env
# Application
APP_NAME=perizinan
APP_ENV=development
APP_PORT=8080
APP_URL=http://localhost:8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=perizinan_geo
DB_USER=postgres
DB_PASSWORD=your_password_here

# JWT
JWT_SECRET=your-secret-key-change-this-min-32-chars

# SMTP (untuk email verification - mock)
SMTP_HOST=localhost
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=noreply@perizinan.com
```

### 4. Create Database

```bash
# Connect ke PostgreSQL
sudo -u postgres psql

# Buat database
CREATE DATABASE perizinan_geo;

# Enable PostGIS extension
\c perizinan_geo
CREATE EXTENSION IF NOT EXISTS postgis;

# Exit
\q
```

### 5. Run Migrations

```bash
psql -U postgres -d perizinan_geo -f migrations/001_init.up.sql
```

## Usage

### Development

```bash
# Run server
make run

# Atau langsung dengan go
go run cmd/server/main.go
```

Server akan berjalan di `http://localhost:8080`

### Build Production

```bash
make build
```

Binary akan dihasilkan di `bin/server`

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication

#### Register
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "full_name": "John Doe"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

#### Refresh Token
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "your_refresh_token"
}
```

#### Get Current User
```http
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

#### Forgot Password
```http
POST /api/v1/auth/forgot-password
Content-Type: application/json

{
  "email": "user@example.com"
}
```

#### Reset Password
```http
POST /api/v1/auth/reset-password
Content-Type: application/json

{
  "token": "reset_token",
  "password": "new_password123"
}
```

#### Verify Email
```http
POST /api/v1/auth/verify-email
Content-Type: application/json

{
  "token": "verification_token"
}
```

### Layers

#### List All Layers
```http
GET /api/v1/layers
Authorization: Bearer <access_token>
```

#### Create Layer
```http
POST /api/v1/layers
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "name": "admin_boundary",
  "table_name": "admin_boundary_data",
  "jenis_style": "banyak_warna",
  "styles": {
    "default": {
      "fillColor": "#4CAF50",
      "strokeColor": "#2E7D32",
      "fillOpacity": 0.5,
      "strokeWidth": 2
    }
  },
  "display_columns": ["nama_prov", "nama_kab"]
}
```

#### Get Layer by ID
```http
GET /api/v1/layers/:id
Authorization: Bearer <access_token>
```

#### Update Layer
```http
PUT /api/v1/layers/:id
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "name": "admin_boundary",
  "jenis_style": "banyak_warna",
  "styles": {
    "default": {
      "fillColor": "#2196F3",
      "strokeColor": "#1565C0"
    }
  },
  "display_columns": ["nama_prov", "nama_kab", "populasi"]
}
```

#### Publish/Unpublish Layer
```http
POST /api/v1/layers/:id/publish
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "published": true
}
```

#### Delete Layer
```http
DELETE /api/v1/layers/:id
Authorization: Bearer <access_token>
```

### Spatial Upload

#### Upload SHP File
```http
POST /api/v1/spatial/upload/:layerId
Authorization: Bearer <access_token>
Content-Type: multipart/form-data

file: <zip_file>
```

Requirements:
- File harus berupa ZIP archive
- ZIP berisi file SHP, SHX, DBF, dan PRJ
- Maksimal ukuran file: 500MB

Processing yang dilakukan:
1. Ekstrak ZIP
2. Deteksi SRID dari file PRJ
3. Reproject ke EPSG:4326 jika perlu
4. Import ke PostgreSQL/PostGIS
5. Update metadata layer

## Architecture

### Clean Architecture Pattern

```
backend/
├── cmd/
│   └── server/
│       └── main.go           # Entry point
├── internal/
│   ├── config/               # Configuration
│   ├── database/             # Database connection
│   ├── entity/               # Data models
│   ├── dto/                  # Data transfer objects
│   ├── repository/           # Data access layer
│   ├── service/              # Business logic
│   ├── handler/              # HTTP handlers
│   ├── middleware/           # Middleware
│   └── utils/                # Utilities
├── migrations/               # Database migrations
├── .env                    # Environment variables
└── go.mod                  # Go modules
```

### Layer Separation

1. **Entity**: Model data yang merepresentasikan database tables
2. **DTO**: Request/Response structures untuk API
3. **Repository**: Layer untuk data access ke database
4. **Service**: Business logic dan validation
5. **Handler**: HTTP request/response handling
6. **Middleware**: Cross-cutting concerns (auth, rate limiting)

## Features

### Authentication & Authorization
- JWT-based authentication
- Access token (15 minutes) + Refresh token (7 days)
- Email verification (mock)
- Password reset with token
- Protected routes with middleware

### Rate Limiting
- In-memory rate limiter
- Configurable per endpoint
- Auth endpoints: 5 requests/minute
- Upload endpoints: 3 requests/minute

### Spatial Data Processing
- Upload ZIP containing SHP files
- Auto-detect SRID
- Reproject to EPSG:4326 (WGS84)
- Import to PostGIS via ogr2ogr
- Handle filenames with spaces

### Layer Management
- Create, Read, Update, Delete (CRUD)
- Layer styles (single color / many colors)
- Configurable display columns
- Publish/unpublish functionality
- JSONB storage for styles

## Security

### Implemented
- Password hashing dengan bcrypt
- JWT token validation
- Rate limiting untuk mencegah brute force
- CORS configuration
- Input validation
- SQL injection prevention (parameterized queries)

### Recommendations
- Use strong JWT secret in production
- Enable HTTPS in production
- Configure CORS for production domains
- Implement proper email service
- Add request signing for sensitive operations

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| APP_NAME | Application name | perizinan |
| APP_ENV | Environment (development/production) | development |
| APP_PORT | Server port | 8080 |
| DB_HOST | Database host | localhost |
| DB_PORT | Database port | 5432 |
| DB_NAME | Database name | perizinan_geo |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | - |
| JWT_SECRET | JWT secret key | - |
| SMTP_HOST | SMTP server host | localhost |
| SMTP_PORT | SMTP server port | 587 |

## Error Handling

All API responses follow this format:

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {}
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error message"
}
```

## Testing

### Health Check
```bash
curl http://localhost:8080/health
```

### Example Workflow

1. Register user:
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "full_name": "Test User"
  }'
```

2. Login:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

3. Create layer:
```bash
curl -X POST http://localhost:8080/api/v1/layers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "name": "test_layer",
    "table_name": "test_data",
    "jenis_style": "satu_warna",
    "styles": {
      "default": {
        "fillColor": "#FF0000"
      }
    },
    "display_columns": ["name"]
  }'
```

## Troubleshooting

### Database Connection Issues
- Verify PostgreSQL is running: `sudo systemctl status postgresql`
- Check connection string in `.env`
- Ensure PostGIS extension is enabled

### ogr2ogr Not Found
- Install GDAL tools: `sudo apt install gdal-bin ogr2ogr`
- Verify installation: `ogr2ogr --version`

### File Upload Issues
- Check file size limit (500MB max)
- Verify ZIP contains required files (.shp, .shx, .dbf, .prj)
- Check temporary directory permissions

## License

[Your License Here]

## Support

For issues and questions, please contact the development team.