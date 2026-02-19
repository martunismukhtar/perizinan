# WebGIS Building Permit Management Platform
## System Design & Implementation Plan

**Document Version:** 1.0  
**Last Updated:** 2026-01-22  
**Status:** Production-Ready Design

---

## 📋 Table of Contents

1. [Executive Summary](#executive-summary)
2. [System Architecture](#system-architecture)
3. [Backend Design](#backend-design)
4. [Frontend Design](#frontend-design)
5. [Database Design](#database-design)
6. [API Specification](#api-specification)
7. [Docker Architecture](#docker-architecture)
8. [Security & Performance](#security--performance)
9. [Development Phases](#development-phases)
10. [Task Breakdown](#task-breakdown)
11. [Assumptions & Risks](#assumptions--risks)

---

## Executive Summary

This system provides a comprehensive WebGIS platform for building permit management with the following capabilities:

- **Multi-format spatial data ingestion** (Excel, KML, Shapefile, GeoJSON, GPX, DXF/DWG)
- **Interactive drawing and editing** tools on a map interface
- **Automated spatial analysis** against official layers (RTRW, zoning, boundaries)
- **Admin layer management** for official spatial datasets
- **Containerized deployment** using Docker for local development and production

**Tech Stack:**
- **Backend:** Golang + PostgreSQL + PostGIS
- **Frontend:** React JS + OpenLayers + TanStack
- **Infrastructure:** Docker & Docker Compose

---

## System Architecture

### High-Level Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client Layer                             │
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────────┐ │
│  │   User Browser   │  │   Admin Browser  │  │   API Docs     │ │
│  │  (React+OpenLayers)│  │  (React Admin)   │  │   (Swagger)    │ │
│  └────────┬─────────┘  └────────┬─────────┘  └────────┬───────┘ │
└───────────┼─────────────────────┼─────────────────────┼─────────┘
            │                     │                     │
            └─────────────────────┼─────────────────────┘
                                  │
┌─────────────────────────────────┼─────────────────────────────────┐
│                      API Gateway Layer                           │
│                    (Nginx Reverse Proxy)                        │
└─────────────────────────────────┼─────────────────────────────────┘
                                  │
┌─────────────────────────────────┼─────────────────────────────────┐
│                       Backend Layer                              │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │  ┌──────────────┐  ┌──────────────┐  ┌────────────────────┐  ││
│  │  │  Auth Module │  │  File Module │  │  Spatial Module    │  ││
│  │  │  (JWT)       │  │  (Upload)    │  │  (Geo-processing) │  ││
│  │  └──────────────┘  └──────────────┘  └────────────────────┘  ││
│  │  ┌──────────────┐  ┌──────────────┐  ┌────────────────────┐  ││
│  │  │  User Module │  │  Layer Module│  │  Analysis Module   │  ││
│  │  │  (RBAC)      │  │  (CRUD)      │  │  (Intersection)   │  ││
│  │  └──────────────┘  └──────────────┘  └────────────────────┘  ││
│  └──────────────────────────────────────────────────────────────┘│
└─────────────────────────────────┼─────────────────────────────────┘
                                  │
┌─────────────────────────────────┼─────────────────────────────────┐
│                       Data Layer                                 │
│  ┌──────────────────────────────────────────────────────────────┐│
│  │         PostgreSQL + PostGIS (Spatial Database)              ││
│  │  - Users, Files, Layers, Analysis Results, Spatial Data      ││
│  └──────────────────────────────────────────────────────────────┘│
└─────────────────────────────────┼─────────────────────────────────┘
                                  │
┌─────────────────────────────────┼─────────────────────────────────┐
│                       Storage Layer                               │
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────────┐  │
│  │  File Storage   │  │  Temp Storage    │  │  Logs          │  │
│  │  (Uploaded)     │  │  (Processing)    │  │  (Monitoring)  │  │
│  └──────────────────┘  └──────────────────┘  └────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

### Component Communication

```
Client → Nginx → Backend API → PostgreSQL + PostGIS
                ↓
            File System
```

**Port Allocation:**
- Nginx (API Gateway): 8080
- Backend API: 8081
- PostgreSQL: 5432
- React Dev Server (frontend): 3000
- Swagger UI: 8080/swagger

---

## Backend Design

### Module Architecture

| Module | Responsibilities | Key Functions | Dependencies |
|--------|------------------|---------------|--------------|
| **Auth** | Authentication & Authorization | Login, Register, Token Generation, JWT Validation | PostgreSQL, bcrypt |
| **User** | User Management | CRUD Users, RBAC, Profile Management | PostgreSQL, Auth |
| **File** | File Upload & Processing | Multi-format parsing, Validation, Storage | PostgreSQL, GeoLibraries |
| **Spatial** | Spatial Data Processing | Format conversion, Validation, Coordinate transformation | GDAL/OGR, PostGIS, GeoLibraries |
| **Layer** | Official Layer Management | CRUD Layers, Version control, Metadata | PostgreSQL, PostGIS, Spatial |
| **Analysis** | Spatial Analysis | Intersection, Containment, Zoning checks | PostGIS, Layer, Spatial |
| **Report** | Result Generation | Analysis reports, Export functionality | Analysis, Spatial |

### Directory Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── auth/
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   ├── service.go
│   │   └── repository.go
│   ├── user/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── model.go
│   │   └── repository.go
│   ├── file/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── parser.go              # Format-specific parsers
│   │   └── repository.go
│   ├── spatial/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── converter.go           # Format conversion
│   │   ├── validator.go           # Coordinate validation
│   │   └── repository.go
│   ├── layer/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── model.go
│   │   └── repository.go
│   ├── analysis/
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── processor.go           # Spatial analysis logic
│   │   └── repository.go
│   ├── report/
│   │   ├── handler.go
│   │   └── service.go
│   ├── db/
│   │   ├── db.go
│   │   └── migrations/
│   └── config/
│       └── config.go
├── pkg/
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── cors.go
│   │   └── logging.go
│   ├── utils/
│   │   └── response.go
│   └── errors/
│       └── errors.go
├── uploads/                        # Uploaded files storage
├── temp/                          # Temporary processing files
├── go.mod
├── go.sum
├── Dockerfile
└── Makefile
```

### Key Go Libraries

| Purpose | Library | Description |
|---------|---------|-------------|
| Web Framework | gin-gonic/gin | HTTP router & middleware |
| Database | lib/pq | PostgreSQL driver |
| ORM | gorm.io/gorm | ORM for Go |
| JWT | golang-jwt/jwt | JWT token handling |
| File Upload | multipart | Built-in file handling |
| Spatial Processing | github.com/paulmach/orb | Geospatial library |
| Excel Parsing | github.com/tealeg/xlsx | Excel file parser |
| KML Parsing | github.com/twpayne/go-geom | Geometry library |
| Shapefile | github.com/jonas-p/go-shp | Shapefile reader |
| Validation | go-playground/validator | Request validation |
| Config | spf13/viper | Configuration management |
| Logging | sirupsen/logrus | Structured logging |
| GDAL Binding | github.com/airbusgeo/godal | GDAL/OGR bindings |

### Spatial Processing Flow

```
1. File Upload
   ↓
2. Format Detection
   ↓
3. Parse to Internal Geometry
   - Excel: Parse lat/long columns → Points
   - KML/KMZ: Parse XML → Geometries
   - Shapefile: Read .shp/.dbf/.shx → Geometries
   - GeoJSON: Parse JSON → Geometries
   - GPX: Parse XML → Points/Lines
   - DXF/DWG: Parse CAD → Geometries
   ↓
4. Coordinate System Detection
   - Auto-detect WGS84, UTM, etc.
   - Transform to WGS84 if needed
   ↓
5. Validate Geometry
   - Check for invalid geometries
   - Repair if possible
   ↓
6. Store in PostGIS
   - Convert to EWKT/GeoJSON
   - Insert with metadata
   ↓
7. Trigger Analysis
   - Extract geometry
   - Perform overlay with official layers
   - Generate results
   ↓
8. Return Results
   - API response with analysis data
   - Visualization instructions
```

### File Format Support Matrix

| Format | Input | Validation | Transform | Storage | Parser Library |
|--------|-------|------------|-----------|---------|----------------|
| Excel (.xlsx, .csv) | ✓ | ✓ | ✓ | ✓ | xlsx, encoding/csv |
| KML/KMZ | ✓ | ✓ | ✓ | ✓ | xml, go-geom |
| Shapefile | ✓ | ✓ | ✓ | ✓ | go-shp |
| GeoJSON | ✓ | ✓ | ✓ | ✓ | json, orb |
| GPX | ✓ | ✓ | ✓ | ✓ | xml |
| DXF | ✓ | ✓ | ✓ | ✓ | godal |
| DWG | ✓ | Limited | ✓ | ✓ | godal (requires conversion) |

### Security Considerations

1. **Authentication**
   - JWT-based authentication
   - Token expiration: 24 hours
   - Refresh token mechanism
   - Secure cookie storage option

2. **Authorization**
   - Role-Based Access Control (RBAC)
   - Roles: Admin, User, Viewer
   - Permission-based access to endpoints

3. **File Upload Security**
   - File size limits (max 50MB per file)
   - File type validation (MIME + extension)
   - Virus scanning integration point
   - Sanitize filenames
   - Store outside web root

4. **SQL Injection Prevention**
   - Parameterized queries via GORM
   - Input validation on all endpoints

5. **CORS Configuration**
   - Whitelist allowed origins
   - Configure allowed methods/headers

6. **Rate Limiting**
   - API rate limiting per user
   - Upload rate limiting

---

## Frontend Design

### Application Structure

```
frontend/
├── public/
│   └── index.html
├── src/
│   ├── assets/
│   │   ├── images/
│   │   └── styles/
│   ├── components/
│   │   ├── common/
│   │   │   ├── Button.jsx
│   │   │   ├── Input.jsx
│   │   │   ├── Modal.jsx
│   │   │   └── Loading.jsx
│   │   ├── map/
│   │   │   ├── Map.jsx
│   │   │   ├── MapControls.jsx
│   │   │   ├── LayerControl.jsx
│   │   │   ├── DrawingTools.jsx
│   │   │   ├── MeasurementTools.jsx
│   │   │   └── GeometryEditor.jsx
│   │   ├── upload/
│   │   │   ├── FileUpload.jsx
│   │   │   ├── DragDropZone.jsx
│   │   │   ├── FilePreview.jsx
│   │   │   └── BatchUpload.jsx
│   │   ├── analysis/
│   │   │   ├── AnalysisResults.jsx
│   │   │   ├── ZoningInfo.jsx
│   │   │   ├── ConflictList.jsx
│   │   │   └── ReportViewer.jsx
│   │   └── admin/
│   │       ├── LayerManager.jsx
│   │       ├── LayerUpload.jsx
│   │       ├── LayerEditor.jsx
│   │       └── UserManagement.jsx
│   ├── pages/
│   │   ├── Dashboard.jsx
│   │   ├── Upload.jsx
│   │   ├── Drawing.jsx
│   │   ├── Analysis.jsx
│   │   ├── Results.jsx
│   │   ├── Admin/
│   │   │   ├── Dashboard.jsx
│   │   │   ├── Layers.jsx
│   │   │   └── Users.jsx
│   │   └── Login.jsx
│   ├── layouts/
│   │   ├── MainLayout.jsx
│   │   ├── AdminLayout.jsx
│   │   └── AuthLayout.jsx
│   ├── hooks/
│   │   ├── useMap.js
│   │   ├── useDrawing.js
│   │   ├── useUpload.js
│   │   ├── useAnalysis.js
│   │   └── useAuth.js
│   ├── services/
│   │   ├── api.js
│   │   ├── auth.js
│   │   ├── file.js
│   │   ├── spatial.js
│   │   ├── layer.js
│   │   └── analysis.js
│   ├── store/
│   │   ├── index.js
│   │   ├── authSlice.js
│   │   ├── mapSlice.js
│   │   ├── uploadSlice.js
│   │   └── analysisSlice.js
│   ├── utils/
│   │   ├── mapUtils.js
│   │   ├── fileUtils.js
│   │   └── formatUtils.js
│   ├── router.jsx
│   ├── App.jsx
│   └── index.js
├── package.json
├── Dockerfile
└── .env.example
```

### Key Libraries

| Purpose | Library | Description |
|---------|---------|-------------|
| UI Framework | React 18 | Component library |
| Map Library | OpenLayers | Interactive maps |
| State Management | @tanstack/react-query | Server state |
| Router | react-router-dom | Client routing |
| State Management | @reduxjs/toolkit | Client state |
| Form Handling | react-hook-form | Form validation |
| File Upload | react-dropzone | Drag & drop |
| Icons | lucide-react | Icon library |
| UI Components | @headlessui/react | Accessible UI |
| Styling | Tailwind CSS | Utility CSS |
| HTTP Client | axios | API requests |
| Date Handling | date-fns | Date utilities |
| Validation | yup | Schema validation |

### WebGIS Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Map Container                         │
│  ┌──────────────────────────────────────────────────┐  │
│  │              OpenLayers Map Instance              │  │
│  │  ┌────────────────────────────────────────────┐  │  │
│  │  │         Base Layer (OSM/Google Maps)       │  │  │
│  │  ├────────────────────────────────────────────┤  │  │
│  │  │         Official Layers (RTRW, etc.)       │  │  │
│  │  │  - Vector Layer (zoning polygons)          │  │  │
│  │  │  - Tile Layer (basemaps)                   │  │  │
│  │  ├────────────────────────────────────────────┤  │  │
│  │  │         User Data Layers                    │  │  │
│  │  │  - Uploaded geometries                     │  │  │
│  │  │  - Drawn geometries                        │  │  │
│  │  │  - Analysis result overlays                │  │  │
│  │  ├────────────────────────────────────────────┤  │  │
│  │  │         Interaction Layers                  │  │  │
│  │  │  - Draw layer (active drawing)             │  │  │
│  │  │  - Select layer (selection highlights)    │  │  │
│  │  │  - Edit layer (vertex editing)             │  │  │
│  │  └────────────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────┐  │
│  │              Map Controls                        │  │
│  │  - Zoom, Pan, Scale, Attribution                │  │
│  │  - Layer Switcher                               │  │
│  │  - Drawing Tools                                │  │
│  │  - Measurement Tools                           │  │
│  │  - Coordinates Display                          │  │
│  └──────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────┐  │
│  │              Feature Popup                       │  │
│  │  - Feature properties                           │  │
│  │  - Analysis results                              │  │
│  │  - Edit actions                                 │  │
│  └──────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

### Component Hierarchy

```
App
├── AuthProvider
├── QueryClientProvider
├── Router
    │
    ├── Login
    │
    ├── MainLayout
    │   ├── Sidebar
    │   │   ├── Navigation
    │   │   └── UploadPanel
    │   └── Content
    │       ├── Dashboard
    │       ├── Upload
    │       │   ├── FileUpload
    │       │   ├── DragDropZone
    │       │   ├── FilePreview
    │       │   └── BatchUpload
    │       ├── Drawing
    │       │   ├── Map
    │       │   ├── DrawingTools
    │       │   ├── GeometryEditor
    │       │   └── MeasurementTools
    │       ├── Analysis
    │       │   ├── Map (with results)
    │       │   └── AnalysisResults
    │       └── Results
    │           ├── ReportViewer
    │           └── ExportControls
    │
    └── AdminLayout
        ├── Sidebar
        └── Content
            ├── Dashboard
            ├── Layers
            │   ├── LayerManager
            │   ├── LayerUpload
            │   └── LayerEditor
            └── Users
                └── UserManagement
```

### Workflow: File Upload & Analysis

```
1. User navigates to Upload page
   ↓
2. Select files via Drag & Drop or File Picker
   ↓
3. Validate file format and size
   ↓
4. Upload to backend (/api/v1/files/upload)
   ↓
5. Backend processes file
   - Parse spatial data
   - Validate coordinates
   - Transform to WGS84
   - Store in PostGIS
   ↓
6. Backend triggers spatial analysis
   - Extract geometry
   - Overlay with RTRW layers
   - Perform intersection checks
   - Generate analysis results
   ↓
7. Return analysis results to frontend
   ↓
8. Display results
   - Show geometry on map
   - Display zoning information
   - Highlight conflicts
   - Show recommendations
   ↓
9. Generate report (optional)
```

### Workflow: Interactive Drawing

```
1. User navigates to Drawing page
   ↓
2. Select drawing tool from toolbar
   - Point, Line, Polygon, Rectangle, Circle
   ↓
3. Draw geometry on map
   - Click to add points
   - Double-click to finish
   - Use snapping if enabled
   ↓
4. Edit geometry (optional)
   - Move vertices
   - Add/delete vertices
   - Modify shape
   ↓
5. Validate geometry
   - Check for self-intersection
   - Ensure valid polygon
   ↓
6. Save geometry
   - POST to /api/v1/spatial/save
   ↓
7. Backend triggers analysis
   - Same as upload workflow
   ↓
8. Display results
```

### API Integration Mapping

| Frontend Component | API Endpoint | Method | Description |
|--------------------|--------------|--------|-------------|
| Login.jsx | /api/v1/auth/login | POST | User authentication |
| FileUpload.jsx | /api/v1/files/upload | POST | Upload spatial file |
| FilePreview.jsx | /api/v1/files/preview/:id | GET | Get file details |
| LayerControl.jsx | /api/v1/layers | GET | List official layers |
| LayerControl.jsx | /api/v1/layers/:id/geojson | GET | Get layer as GeoJSON |
| DrawingTools.jsx | /api/v1/spatial/validate | POST | Validate geometry |
| AnalysisResults.jsx | /api/v1/analysis/submit | POST | Submit for analysis |
| AnalysisResults.jsx | /api/v1/analysis/result/:id | GET | Get analysis result |
| ReportViewer.jsx | /api/v1/report/:id | GET | Generate report |
| LayerManager.jsx | /api/v1/admin/layers | GET/POST | Manage layers |
| LayerUpload.jsx | /api/v1/admin/layers/upload | POST | Upload official layer |
| UserManagement.jsx | /api/v1/admin/users | GET/POST | Manage users |

---

## Database Design

### Schema Overview

```sql
-- Core Tables
users                  -- User accounts
roles                  -- Role definitions
permissions            -- Permission definitions
user_roles             -- User-role mapping
role_permissions       -- Role-permission mapping

-- File Management
files                  -- Uploaded files metadata
file_geometries        -- Parsed geometries from files
file_logs              -- File processing logs

-- Official Layers
layers                 -- Official spatial layers
layer_versions         -- Layer version history
layer_features         -- Actual spatial features in layers

-- Spatial Analysis
analyses               -- Analysis requests
analysis_results       -- Analysis results
analysis_conflicts     -- Conflicts detected
analysis_recommendations -- Recommendations generated

-- Reports
reports                -- Generated reports
report_files           -- Associated report files

-- Audit
audit_logs             -- System audit trail
```

### Detailed Schema

```sql
-- ============================================================================
-- USERS & AUTHENTICATION
-- ============================================================================

CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMP
);

CREATE TABLE user_roles (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id INTEGER REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    assigned_by UUID REFERENCES users(id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id INTEGER REFERENCES roles(id) ON DELETE CASCADE,
    permission_id INTEGER REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- ============================================================================
-- FILE MANAGEMENT
-- ============================================================================

CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    filename VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT NOT NULL,
    file_type VARCHAR(50) NOT NULL,
    file_format VARCHAR(20) NOT NULL, -- excel, kml, shapefile, geojson, gpx, dxf, dwg
    mime_type VARCHAR(100),
    upload_status VARCHAR(20) DEFAULT 'pending', -- pending, processing, completed, failed
    status_message TEXT,
    coordinate_system VARCHAR(50), -- WGS84, UTM, etc.
    is_valid BOOLEAN,
    validation_errors JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE file_geometries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id UUID REFERENCES files(id) ON DELETE CASCADE,
    feature_index INTEGER NOT NULL,
    geometry_type VARCHAR(20) NOT NULL, -- point, linestring, polygon, multipolygon
    geometry GEOMETRY(GEOMETRY, 4326) NOT NULL,
    properties JSONB,
    centroid GEOMETRY(POINT, 4326),
    area_sqm FLOAT,
    length_m FLOAT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_file_geometries_file_id ON file_geometries(file_id);
CREATE INDEX idx_file_geometries_geometry ON file_geometries USING GIST(geometry);
CREATE INDEX idx_file_geometries_type ON file_geometries(geometry_type);

CREATE TABLE file_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id UUID REFERENCES files(id) ON DELETE CASCADE,
    level VARCHAR(10) NOT NULL, -- info, warning, error
    message TEXT NOT NULL,
    details JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_file_logs_file_id ON file_logs(file_id);
CREATE INDEX idx_file_logs_level ON file_logs(level);

-- ============================================================================
-- OFFICIAL LAYERS
-- ============================================================================

CREATE TABLE layers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    layer_type VARCHAR(50) NOT NULL, -- zoning, boundary, restriction, infrastructure
    source VARCHAR(255),
    publisher VARCHAR(255),
    license TEXT,
    coordinate_system VARCHAR(50) DEFAULT 'WGS84',
    is_active BOOLEAN DEFAULT TRUE,
    is_public BOOLEAN DEFAULT TRUE,
    min_zoom INTEGER DEFAULT 0,
    max_zoom INTEGER DEFAULT 22,
    bbox GEOMETRY(POLYGON, 4326),
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE layer_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    layer_id UUID REFERENCES layers(id) ON DELETE CASCADE,
    version VARCHAR(20) NOT NULL,
    description TEXT,
    file_path VARCHAR(500),
    feature_count INTEGER,
    published_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    published_by UUID REFERENCES users(id),
    is_current BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_layer_versions_layer_id ON layer_versions(layer_id);

CREATE TABLE layer_features (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    layer_id UUID REFERENCES layers(id) ON DELETE CASCADE,
    version_id UUID REFERENCES layer_versions(id) ON DELETE CASCADE,
    feature_id VARCHAR(100) NOT NULL,
    geometry GEOMETRY(GEOMETRY, 4326) NOT NULL,
    properties JSONB NOT NULL,
    centroid GEOMETRY(POINT, 4326),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_layer_features_layer_id ON layer_features(layer_id);
CREATE INDEX idx_layer_features_version_id ON layer_features(version_id);
CREATE INDEX idx_layer_features_geometry ON layer_features USING GIST(geometry);
CREATE INDEX idx_layer_features_id ON layer_features(feature_id);

-- ============================================================================
-- SPATIAL ANALYSIS
-- ============================================================================

CREATE TABLE analyses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    file_id UUID REFERENCES files(id) ON DELETE SET NULL,
    geometry_id UUID REFERENCES file_geometries(id) ON DELETE SET NULL,
    status VARCHAR(20) DEFAULT 'pending', -- pending, processing, completed, failed
    error_message TEXT,
    analysis_type VARCHAR(50) NOT NULL, -- intersection, containment, distance
    layers_checked JSONB NOT NULL, -- Array of layer IDs checked
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX idx_analyses_user_id ON analyses(user_id);
CREATE INDEX idx_analyses_file_id ON analyses(file_id);
CREATE INDEX idx_analyses_status ON analyses(status);

CREATE TABLE analysis_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id UUID REFERENCES analyses(id) ON DELETE CASCADE,
    layer_id UUID REFERENCES layers(id) ON DELETE CASCADE,
    feature_id VARCHAR(100),
    intersection_type VARCHAR(50), -- contains, within, intersects, touches
    intersection_area_sqm FLOAT,
    intersection_percentage FLOAT,
    overlapping_properties JSONB,
    status VARCHAR(20) NOT NULL, -- compliant, non_compliant, conflict, warning
    status_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_analysis_results_analysis_id ON analysis_results(analysis_id);
CREATE INDEX idx_analysis_results_layer_id ON analysis_results(layer_id);
CREATE INDEX idx_analysis_results_status ON analysis_results(status);

CREATE TABLE analysis_conflicts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id UUID REFERENCES analyses(id) ON DELETE CASCADE,
    result_id UUID REFERENCES analysis_results(id) ON DELETE CASCADE,
    conflict_type VARCHAR(50) NOT NULL, -- zoning_mismatch, boundary_violation, restriction_overlap
    severity VARCHAR(20) NOT NULL, -- critical, high, medium, low
    description TEXT NOT NULL,
    affected_area_sqm FLOAT,
    suggested_action TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_analysis_conflicts_analysis_id ON analysis_conflicts(analysis_id);
CREATE INDEX idx_analysis_conflicts_severity ON analysis_conflicts(severity);

CREATE TABLE analysis_recommendations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id UUID REFERENCES analyses(id) ON DELETE CASCADE,
    category VARCHAR(50) NOT NULL,
    recommendation TEXT NOT NULL,
    priority INTEGER DEFAULT 0,
    is_automated BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_analysis_recommendations_analysis_id ON analysis_recommendations(analysis_id);

-- ============================================================================
-- REPORTS
-- ============================================================================

CREATE TABLE reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_id UUID REFERENCES analyses(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    report_type VARCHAR(50) NOT NULL, -- summary, detailed, pdf, excel
    file_path VARCHAR(500),
    generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_reports_analysis_id ON reports(analysis_id);
CREATE INDEX idx_reports_user_id ON reports(user_id);

-- ============================================================================
-- AUDIT
-- ============================================================================

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    changes JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource_type, resource_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- ============================================================================
-- INITIAL DATA
-- ============================================================================

INSERT INTO roles (name, description) VALUES
    ('admin', 'Full system access'),
    ('user', 'Standard user access'),
    ('viewer', 'Read-only access');

INSERT INTO permissions (name, resource, action, description) VALUES
    ('files:upload', 'files', 'upload', 'Upload spatial files'),
    ('files:view', 'files', 'view', 'View uploaded files'),
    ('files:delete', 'files', 'delete', 'Delete uploaded files'),
    ('spatial:draw', 'spatial', 'draw', 'Draw geometries'),
    ('spatial:edit', 'spatial', 'edit', 'Edit geometries'),
    ('spatial:analyze', 'spatial', 'analyze', 'Run spatial analysis'),
    ('layers:view', 'layers', 'view', 'View official layers'),
    ('layers:manage', 'layers', 'manage', 'Manage official layers'),
    ('users:manage', 'users', 'manage', 'Manage users'),
    ('reports:generate', 'reports', 'generate', 'Generate reports'),
    ('reports:view', 'reports', 'view', 'View reports');

-- Admin gets all permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT 1, id FROM permissions;

-- User gets basic permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT 2, id FROM permissions WHERE name IN (
    'files:upload', 'files:view', 'files:delete',
    'spatial:draw', 'spatial:edit', 'spatial:analyze',
    'layers:view', 'reports:generate', 'reports:view'
);

-- Viewer gets read-only permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT 3, id FROM permissions WHERE name IN (
    'files:view', 'layers:view', 'reports:view'
);
```

### Database Views

```sql
-- View for layer current versions
CREATE VIEW v_active_layers AS
SELECT
    l.id,
    l.name,
    l.code,
    l.description,
    l.layer_type,
    l.source,
    l.publisher,
    l.coordinate_system,
    l.is_active,
    l.is_public,
    l.min_zoom,
    l.max_zoom,
    l.bbox,
    lv.version AS current_version,
    lv.feature_count,
    lv.published_at AS version_date,
    u.full_name AS created_by_name
FROM layers l
LEFT JOIN layer_versions lv ON l.id = lv.layer_id AND lv.is_current = TRUE
LEFT JOIN users u ON l.created_by = u.id
WHERE l.is_active = TRUE;

-- View for user files with geometry count
CREATE VIEW v_user_files AS
SELECT
    f.id,
    f.user_id,
    u.username,
    u.email,
    f.filename,
    f.original_filename,
    f.file_type,
    f.file_format,
    f.upload_status,
    f.is_valid,
    f.created_at,
    COUNT(fg.id) AS geometry_count,
    SUM(fg.area_sqm) AS total_area_sqm
FROM files f
LEFT JOIN users u ON f.user_id = u.id
LEFT JOIN file_geometries fg ON f.id = fg.file_id
GROUP BY f.id, u.id;

-- View for analysis summary
CREATE VIEW v_analysis_summary AS
SELECT
    a.id,
    a.user_id,
    u.username,
    f.filename AS source_file,
    a.status,
    COUNT(ar.id) AS results_count,
    SUM(CASE WHEN ar.status = 'compliant' THEN 1 ELSE 0 END) AS compliant_count,
    SUM(CASE WHEN ar.status = 'non_compliant' THEN 1 ELSE 0 END) AS non_compliant_count,
    SUM(CASE WHEN ar.status = 'conflict' THEN 1 ELSE 0 END) AS conflict_count,
    SUM(CASE WHEN ar.status = 'warning' THEN 1 ELSE 0 END) AS warning_count,
    a.created_at,
    a.completed_at
FROM analyses a
LEFT JOIN users u ON a.user_id = u.id
LEFT JOIN files f ON a.file_id = f.id
LEFT JOIN analysis_results ar ON a.id = ar.analysis_id
GROUP BY a.id, u.id, f.filename;
```

---

## API Specification

### Base URL
- Development: `http://localhost:8080/api/v1`
- Production: `https://api.example.com/api/v1`

### Authentication
All endpoints (except auth) require JWT token in header:
```
Authorization: Bearer <token>
```

### Response Format

**Success Response:**
```json
{
  "success": true,
  "data": {},
  "message": "Operation successful"
}
```

**Error Response:**
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Error message",
    "details": {}
  }
}
```

### Endpoints

#### Authentication

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/auth/register` | Register new user | No |
| POST | `/auth/login` | User login | No |
| POST | `/auth/refresh` | Refresh JWT token | No |
| POST | `/auth/logout` | User logout | Yes |
| GET | `/auth/me` | Get current user | Yes |

**POST /auth/login**
```json
Request:
{
  "username": "user@example.com",
  "password": "password123"
}

Response:
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": "uuid",
      "username": "user@example.com",
      "email": "user@example.com",
      "full_name": "John Doe",
      "roles": ["user"]
    }
  }
}
```

#### File Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/files/upload` | Upload spatial file | Yes |
| GET | `/files` | List user files | Yes |
| GET | `/files/:id` | Get file details | Yes |
| DELETE | `/files/:id` | Delete file | Yes |
| GET | `/files/:id/preview` | Get file preview (GeoJSON) | Yes |
| GET | `/files/:id/analysis` | Get analysis status | Yes |

**POST /files/upload**
```
Content-Type: multipart/form-data

Request:
- file: (binary file)
- metadata: {
    "coordinate_system": "WGS84", // optional, auto-detected
    "description": "Site boundary"
  }

Response:
{
  "success": true,
  "data": {
    "id": "uuid",
    "filename": "uuid_filename.shp",
    "original_filename": "site.shp",
    "file_type": "shapefile",
    "file_size": 1024000,
    "upload_status": "processing",
    "geometry_count": 0,
    "created_at": "2026-01-22T10:00:00Z"
  }
}
```

#### Spatial Operations

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/spatial/validate` | Validate geometry | Yes |
| POST | `/spatial/save` | Save drawn geometry | Yes |
| POST | `/spatial/transform` | Transform coordinate system | Yes |
| POST | `/spatial/measure` | Measure geometry | Yes |

**POST /spatial/validate**
```json
Request:
{
  "geometry": {
    "type": "Polygon",
    "coordinates": [[...]]
  },
  "srid": 4326
}

Response:
{
  "success": true,
  "data": {
    "is_valid": true,
    "errors": [],
    "area_sqm": 12500.50,
    "perimeter_m": 450.25
  }
}
```

**POST /spatial/save**
```json
Request:
{
  "geometry": {
    "type": "Polygon",
    "coordinates": [[...]]
  },
  "properties": {
    "name": "Building site",
    "description": "Main building location"
  },
  "trigger_analysis": true
}

Response:
{
  "success": true,
  "data": {
    "id": "uuid",
    "geometry_id": "uuid",
    "geometry_type": "Polygon",
    "area_sqm": 12500.50,
    "analysis_id": "uuid",
    "analysis_status": "processing"
  }
}
```

#### Analysis

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/analysis/submit` | Submit for analysis | Yes |
| GET | `/analysis/:id` | Get analysis result | Yes |
| GET | `/analysis/:id/results` | Get detailed results | Yes |
| GET | `/analysis/:id/conflicts` | Get conflicts | Yes |
| GET | `/analysis/:id/recommendations` | Get recommendations | Yes |

**POST /analysis/submit**
```json
Request:
{
  "file_id": "uuid",           // or geometry_id
  "geometry_id": "uuid",
  "layers": ["layer-uuid-1", "layer-uuid-2"]  // optional, default all active layers
}

Response:
{
  "success": true,
  "data": {
    "id": "uuid",
    "status": "processing",
    "layers_checked": ["layer-uuid-1", "layer-uuid-2"],
    "created_at": "2026-01-22T10:00:00Z"
  }
}
```

**GET /analysis/:id**
```json
Response:
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "status": "completed",
    "analysis_type": "intersection",
    "layers_checked": ["layer-uuid-1"],
    "summary": {
      "total_results": 5,
      "compliant": 3,
      "non_compliant": 2,
      "conflicts": 1,
      "warnings": 0
    },
    "results": [...],
    "conflicts": [...],
    "recommendations": [...],
    "created_at": "2026-01-22T10:00:00Z",
    "completed_at": "2026-01-22T10:00:05Z"
  }
}
```

#### Layers (Public)

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/layers` | List active layers | No |
| GET | `/layers/:id` | Get layer details | No |
| GET | `/layers/:id/geojson` | Get layer as GeoJSON | No |
| GET | `/layers/:id/tiles/{z}/{x}/{y}` | Get layer tile | No |

#### Admin: Layer Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/admin/layers` | Create layer | Admin |
| PUT | `/admin/layers/:id` | Update layer | Admin |
| DELETE | `/admin/layers/:id` | Delete layer | Admin |
| POST | `/admin/layers/:id/upload` | Upload layer file | Admin |
| POST | `/admin/layers/:id/publish` | Publish new version | Admin |

#### Admin: User Management

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/admin/users` | List all users | Admin |
| GET | `/admin/users/:id` | Get user details | Admin |
| PUT | `/admin/users/:id` | Update user | Admin |
| DELETE | `/admin/users/:id` | Delete user | Admin |
| PUT | `/admin/users/:id/roles` | Update user roles | Admin |

#### Reports

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/reports/generate` | Generate report | Yes |
| GET | `/reports/:id` | Get report | Yes |
| GET | `/reports/:id/download` | Download report file | Yes |

---

## Docker Architecture

### Docker Compose Structure

```
docker-compose.yml
├── Services:
│   ├── nginx          # API Gateway & Reverse Proxy
│   ├── backend        # Go API Server
│   ├── frontend       # React Development Server
│   ├── postgres       # PostgreSQL + PostGIS Database
│   └── redis          # Caching (optional, future)
├── Networks:
│   └── app-network    # Internal network for services
└── Volumes:
    ├── postgres-data  # Database persistence
    ├── uploads        # File upload storage
    └── temp           # Temporary processing files
```

### Docker Compose Configuration

```yaml
version: '3.8'

services:
  # ===================
  # PostgreSQL + PostGIS
  # ===================
  postgres:
    image: postgis/postgis:15-3.3-alpine
    container_name: perizinan-postgres
    environment:
      POSTGRES_USER: ${DB_USER:-perizinan}
      POSTGRES_PASSWORD: ${DB_PASSWORD:-perizinan123}
      POSTGRES_DB: ${DB_NAME:-perizinan}
    ports:
      - "5432:5432"
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - ./backend/db/migrations:/docker-entrypoint-initdb.d
    networks:
      - app-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER:-perizinan}"]
      interval: 10s
      timeout: 5s
      retries: 5

  # ===================
  # Backend API
  # ===================
  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: perizinan-backend
    environment:
      # Database
      DB_HOST: postgres
      DB_PORT: 5432
      DB_USER: ${DB_USER:-perizinan}
      DB_PASSWORD: ${DB_PASSWORD:-perizinan123}
      DB_NAME: ${DB_NAME:-perizinan}
      # Server
      SERVER_PORT: 8081
      SERVER_HOST: 0.0.0.0
      # JWT
      JWT_SECRET: ${JWT_SECRET:-your-secret-key-here}
      JWT_EXPIRATION: 24h
      # Storage
      UPLOAD_PATH: /app/uploads
      TEMP_PATH: /app/temp
      MAX_FILE_SIZE: 52428800
      # CORS
      CORS_ALLOWED_ORIGINS: ${CORS_ORIGINS:-http://localhost:3000}
    ports:
      - "8081:8081"
    volumes:
      - ./backend/uploads:/app/uploads
      - ./backend/temp:/app/temp
      - ./backend:/app
    networks:
      - app-network
    depends_on:
      postgres:
        condition: service_healthy
    command: ./main

  # ===================
  # Frontend (React)
  # ===================
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    container_name: perizinan-frontend
    environment:
      VITE_API_URL: ${VITE_API_URL:-http://localhost:8080/api/v1}
      VITE_MAP_CENTER: ${VITE_MAP_CENTER:-106.8456,-6.2088}
      VITE_DEFAULT_ZOOM: ${VITE_DEFAULT_ZOOM:-12}
    ports:
      - "3000:3000"
    volumes:
      - ./frontend:/app
      - /app/node_modules
    networks:
      - app-network
    depends_on:
      - backend
    command: npm run dev -- --host 0.0.0.0

  # ===================
  # Nginx (API Gateway)
  # ===================
  nginx:
    image: nginx:alpine
    container_name: perizinan-nginx
    ports:
      - "8080:80"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - ./backend/uploads:/usr/share/nginx/uploads:ro
    networks:
      - app-network
    depends_on:
      - backend
      - frontend

networks:
  app-network:
    driver: bridge

volumes:
  postgres-data:
```

### Nginx Configuration

```nginx
# nginx/nginx.conf

events {
    worker_connections 1024;
}

http {
    upstream backend {
        server backend:8081;
    }

    upstream frontend {
        server frontend:3000;
    }

    # Rate limiting
    limit_req_zone $binary_remote_addr zone=api_limit:10m rate=10r/s;
    limit_req_zone $binary_remote_addr zone=upload_limit:10m rate=2r/s;

    server {
        listen 80;
        client_max_body_size 50M;

        # Backend API
        location /api/ {
            limit_req zone=api_limit burst=20 nodelay;
            
            proxy_pass http://backend/;
            proxy_http_version 1.1;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection 'upgrade';
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
            proxy_cache_bypass $http_upgrade;
            
            # CORS headers
            add_header 'Access-Control-Allow-Origin' '$http_origin' always;
            add_header 'Access-Control-Allow-Credentials' 'true' always;
            add_header 'Access-Control-Allow-Methods' 'GET, POST, PUT, DELETE, OPTIONS' always;
            add_header 'Access-Control-Allow-Headers' 'Authorization, Content-Type, X-Requested-With' always;
            
            if ($request_method = 'OPTIONS') {
                return 204;
            }
        }

        # File upload endpoints have stricter rate limiting
        location /api/v1/files/upload {
            limit_req zone=upload_limit burst=5 nodelay;
            
            proxy_pass http://backend/;
            proxy_http_version 1.1;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_request_buffering off;
        }

        # Frontend (for development)
        location / {
            proxy_pass http://frontend/;
            proxy_http_version 1.1;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection 'upgrade';
            proxy_set_header Host $host;
            proxy_cache_bypass $http_upgrade;
        }

        # Uploads directory (public access)
        location /uploads/ {
            alias /usr/share/nginx/uploads/;
            autoindex off;
            add_header Cache-Control "public, max-age=31536000";
        }

        # Health check
        location /health {
            access_log off;
            return 200 "healthy\n";
            add_header Content-Type text/plain;
        }
    }
}
```

### Backend Dockerfile

```dockerfile
# backend/Dockerfile

# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates gdal

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Create directories
RUN mkdir -p uploads temp

# Set permissions
RUN chmod +x main

# Expose port
EXPOSE 8081

# Run application
CMD ["./main"]
```

### Frontend Dockerfile

```dockerfile
# frontend/Dockerfile

FROM node:18-alpine

WORKDIR /app

# Install dependencies
COPY package*.json ./
RUN npm install

# Copy source code
COPY . .

# Expose port
EXPOSE 3000

# Start development server
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
```

### Environment Variables

Create `.env` file in project root:

```bash
# Database
DB_USER=perizinan
DB_PASSWORD=perizinan123
DB_NAME=perizinan

# JWT
JWT_SECRET=your-production-secret-key-change-this
JWT_EXPIRATION=24h

# CORS
CORS_ORIGINS=http://localhost:3000,https://app.example.com

# Frontend
VITE_API_URL=http://localhost:8080/api/v1
VITE_MAP_CENTER=106.8456,-6.2088
VITE_DEFAULT_ZOOM=12

# Storage
MAX_FILE_SIZE=52428800
```

### Local Development Workflow

```makefile
# Makefile

.PHONY: help build up down restart logs clean db-migrate db-seed test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all Docker images
	docker-compose build

up: ## Start all services
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Services started:"
	@echo "  - Frontend: http://localhost:3000"
	@echo "  - API: http://localhost:8080/api/v1"
	@echo "  - Database: localhost:5432"

down: ## Stop all services
	docker-compose down

restart: down up ## Restart all services

logs: ## Show logs from all services
	docker-compose logs -f

logs-backend: ## Show backend logs
	docker-compose logs -f backend

logs-frontend: ## Show frontend logs
	docker-compose logs -f frontend

logs-db: ## Show database logs
	docker-compose logs -f postgres

clean: ## Stop and remove all containers, volumes
	docker-compose down -v
	rm -rf backend/uploads/*
	rm -rf backend/temp/*

db-migrate: ## Run database migrations
	docker-compose exec backend go run ./cmd/migrate/main.go

db-seed: ## Seed database with initial data
	docker-compose exec backend go run ./cmd/seed/main.go

db-reset: clean build up ## Reset database (WARNING: deletes all data)
	@echo "Database reset complete."

test: ## Run all tests
	docker-compose exec backend go test ./...

test-backend: ## Run backend tests
	docker-compose exec backend go test ./...

test-frontend: ## Run frontend tests
	docker-compose exec frontend npm test

dev-frontend: ## Start frontend only (useful for local React dev)
	docker-compose up frontend postgres

dev-backend: ## Start backend only (useful for local Go dev)
	docker-compose up backend postgres

shell-backend: ## Open shell in backend container
	docker-compose exec backend sh

shell-db: ## Open psql shell
	docker-compose exec postgres psql -U perizinan -d perizinan

psql: shell-db
```

---

## Security & Performance

### Security Measures

#### 1. Authentication & Authorization
- JWT token-based authentication
- Token expiration: 24 hours access, 30 days refresh
- Password hashing with bcrypt (cost factor 12)
- Role-Based Access Control (RBAC)
- Permission-based endpoint access

#### 2. Data Protection
- All passwords hashed before storage
- Sensitive data encryption at rest (future enhancement)
- HTTPS enforced in production
- CORS configuration with whitelisted origins

#### 3. File Upload Security
- File size limits (50MB per file, 500MB per user)
- File type validation (MIME + extension + magic bytes)
- File content scanning (virus integration point)
- Filename sanitization
- Storage outside web root
- Temporary file cleanup (cron job)

#### 4. API Security
- Rate limiting (10 req/s general, 2 req/s uploads)
- Request timeout (60s)
- Input validation on all endpoints
- SQL injection prevention (parameterized queries)
- XSS prevention (input sanitization)
- CSRF protection (same-site cookies)

#### 5. Audit Logging
- All user actions logged
- Resource modifications tracked
- IP address and user agent recorded
- Failed login attempts logged

#### 6. Data Privacy
- User data isolation
- File ownership validation
- Admin access logging
- Data retention policies (configurable)

### Performance Optimization

#### 1. Database
- **Indexes**: Spatial GIST indexes on all geometry columns
- **Indexes**: B-tree indexes on foreign keys and frequently queried fields
- **Connection Pooling**: Using pgxpool for Go
- **Query Optimization**: Prepared statements, EXPLAIN ANALYZE
- **Partitioning**: Consider partitioning large tables by date (future)

#### 2. Caching
- **Redis Caching** (Phase 2): Cache layer metadata, user sessions
- **HTTP Caching**: Cache-Control headers for static resources
- **Browser Caching**: Service workers for offline access (Phase 3)
- **Query Result Caching**: Cache expensive spatial queries

#### 3. Spatial Processing
- **GDAL/OGR Optimization**: Use optimized GDAL settings
- **Batch Processing**: Process multiple files in parallel
- **Asynchronous Processing**: Background job queue for analysis (Phase 2)
- **Geometry Simplification**: Simplify complex geometries for visualization
- **Tile Generation**: Pre-generate map tiles for official layers (Phase 2)

#### 4. Frontend Performance
- **Code Splitting**: React lazy loading for routes
- **Tree Shaking**: Remove unused code
- **Image Optimization**: Compress uploaded images
- **Virtual Scrolling**: For long lists (Phase 3)
- **Debouncing**: Debounce search and map interactions
- **Bundle Size**: Target < 500KB gzipped main bundle

#### 5. Infrastructure
- **Load Balancing**: Nginx reverse proxy (future: multiple backend instances)
- **Horizontal Scaling**: Stateless backend design enables scaling
- **CDN**: Serve static assets via CDN (production)
- **Monitoring**: Health checks, metrics collection

#### 6. Database Connection Settings

```go
// Recommended connection pool settings
MaxOpenConns: 25
MaxIdleConns: 5
ConnMaxLifetime: 5 * time.Minute
ConnMaxIdleTime: 1 * time.Minute
```

### Monitoring & Observability

#### 1. Application Metrics
- Request rate and response times
- Error rates by endpoint
- Database query performance
- File upload/processing metrics
- Spatial analysis duration

#### 2. Health Checks
- Database connectivity
- File system accessibility
- External service dependencies (future)

#### 3. Logging
- Structured logging (JSON format)
- Log levels: DEBUG, INFO, WARN, ERROR
- Log aggregation (future: ELK stack)
- Request/response logging (development)

#### 4. Alerts
- High error rate (> 5%)
- Slow database queries (> 2s)
- Disk space warning (< 20% free)
- Service down detection

---

## Development Phases

### Phase 1: MVP (Minimum Viable Product)
**Duration:** 8-10 weeks

**Goal:** Core functionality with single file upload and basic analysis

**Features:**
- User authentication (login/register)
- File upload (Excel, KML, Shapefile, GeoJSON)
- Basic spatial format parsing
- Manual coordinate input
- Polygon drawing on map
- Automatic spatial analysis (single layer)
- Simple result display
- Admin layer upload (single layer)

**Technical Deliverables:**
- Complete backend API for auth, files, spatial, analysis
- Frontend with map, upload, drawing, results pages
- Database with core schema
- Docker setup for local development
- Basic documentation

**Success Criteria:**
- User can upload spatial file
- System parses and validates geometry
- System overlays geometry with RTRW layer
- Results displayed on map and in list
- Admin can upload new RTRW layer

---

### Phase 2: Enhanced Features
**Duration:** 6-8 weeks

**Goal:** Multiple formats, advanced analysis, improved UX

**Features:**
- Additional file formats (GPX, DXF, DWG)
- Batch file upload
- Multiple drawing tools (point, line, rectangle, circle)
- Geometry editing (add/move/delete vertices)
- Measurement tools (distance, area, perimeter)
- Snap to features
- Multi-layer analysis (check against multiple official layers)
- Layer management (CRUD, versioning, metadata)
- Advanced result visualization
- PDF report generation
- Caching layer (Redis)
- Asynchronous processing queue

**Technical Deliverables:**
- Additional file parsers (GPX, DXF, DWG)
- Enhanced drawing tools
- Layer versioning system
- Background job processing
- PDF report generation
- Redis caching
- Performance optimizations

**Success Criteria:**
- All supported formats parse correctly
- Batch upload handles 10+ files
- Drawing tools work smoothly
- Multi-layer analysis produces comprehensive results
- Layer versioning tracks changes
- Reports generated as PDF

---

### Phase 3: Production Ready
**Duration:** 6-8 weeks

**Goal:** Scalability, monitoring, advanced features

**Features:**
- Advanced search and filtering
- Data export (Excel, GeoJSON)
- User profile management
- Audit log viewer
- Performance monitoring dashboard
- Rate limiting improvements
- API documentation (Swagger)
- Webhooks for analysis completion
- Email notifications
- Mobile responsiveness improvements
- Offline mode (PWA)
- Map tile generation for official layers

**Technical Deliverables:**
- Monitoring system (Prometheus + Grafana)
- API documentation (Swagger/OpenAPI)
- Webhook system
- Email service integration
- PWA implementation
- Advanced search with filters
- Export functionality

**Success Criteria:**
- System handles 100+ concurrent users
- Average response time < 500ms
- Complete API documentation
- Monitoring dashboard operational
- System passes security audit
- Mobile app usable on all devices

---

## Task Breakdown

### Phase 1 Tasks

#### Week 1-2: Project Setup & Infrastructure
- [ ] Initialize Git repository
- [ ] Set up project structure
- [ ] Create Docker Compose configuration
- [ ] Set up PostgreSQL + PostGIS
- [ ] Configure Nginx reverse proxy
- [ ] Create database schema
- [ ] Set up Go backend project
- [ ] Set up React frontend project
- [ ] Configure environment variables
- [ ] Create Makefile for common tasks

#### Week 3: Backend - Authentication & User Management
- [ ] Implement user model and repository
- [ ] Implement JWT authentication
- [ ] Create auth service
- [ ] Implement auth handlers (login, register, refresh)
- [ ] Create auth middleware
- [ ] Implement RBAC (roles, permissions)
- [ ] Write unit tests for auth module
- [ ] API documentation for auth endpoints

#### Week 4: Backend - File Management
- [ ] Implement file model and repository
- [ ] Create file upload handler
- [ ] Implement file validation
- [ ] Set up file storage (local)
- [ ] Create file processing service
- [ ] Write Excel parser
- [ ] Write KML parser
- [ ] Write Shapefile parser
- [ ] Write GeoJSON parser
- [ ] Implement coordinate system detection
- [ ] Write unit tests for file module

#### Week 5: Backend - Spatial Processing
- [ ] Implement spatial model and repository
- [ ] Create geometry validation service
- [ ] Implement coordinate transformation
- [ ] Create geometry repair function
- [ ] Write manual coordinate input handler
- [ ] Implement geometry save endpoint
- [ ] Write unit tests for spatial module
- [ ] API documentation for spatial endpoints

#### Week 6: Backend - Layer Management (Basic)
- [ ] Implement layer model and repository
- [ ] Create layer CRUD handlers
- [ ] Implement layer upload handler
- [ ] Write GeoJSON export endpoint
- [ ] Create layer versioning structure
- [ ] Write unit tests for layer module
- [ ] API documentation for layer endpoints

#### Week 7: Backend - Spatial Analysis
- [ ] Implement analysis model and repository
- [ ] Create spatial analysis service
- [ ] Implement intersection analysis
- [ ] Implement containment analysis
- [ ] Create conflict detection logic
- [ ] Implement recommendation generation
- [ ] Create analysis result handlers
- [ ] Write unit tests for analysis module
- [ ] API documentation for analysis endpoints

#### Week 8: Frontend - Setup & Common Components
- [ ] Set up React project structure
- [ ] Install required libraries (OpenLayers, TanStack, etc.)
- [ ] Configure routing (React Router)
- [ ] Set up Redux store
- [ ] Create common components (Button, Input, Modal, Loading)
- [ ] Create layout components (MainLayout, AuthLayout)
- [ ] Implement authentication context
- [ ] Create API service layer
- [ ] Configure Axios with interceptors

#### Week 9: Frontend - Map & Drawing
- [ ] Create Map component with OpenLayers
- [ ] Implement base layer (OSM)
- [ ] Create map controls (zoom, scale, attribution)
- [ ] Implement drawing tools (polygon)
- [ ] Create geometry editor
- [ ] Implement coordinate display
- [ ] Create layer control panel
- [ ] Implement manual coordinate input form

#### Week 10: Frontend - Upload & Analysis
- [ ] Create FileUpload component
- [ ] Implement Drag & Drop zone
- [ ] Create FilePreview component
- [ ] Implement upload status display
- [ ] Create AnalysisResults component
- [ ] Implement result visualization on map
- [ ] Create result list/table display
- [ ] Implement conflict highlighting
- [ ] Create simple report viewer

#### Week 11-12: Integration, Testing & Bug Fixes
- [ ] Integrate frontend with backend API
- [ ] End-to-end testing of upload flow
- [ ] End-to-end testing of drawing flow
- [ ] End-to-end testing of analysis flow
- [ ] Bug fixes and refinements
- [ ] Performance testing
- [ ] Security review
- [ ] Documentation updates
- [ ] Deployment preparation

---

### Phase 2 Tasks

#### Week 13-14: Additional File Formats
- [ ] Write GPX parser
- [ ] Write DXF parser
- [ ] Research DWG parsing options
- [ ] Implement DWG conversion (via GDAL)
- [ ] Add format detection for new formats
- [ ] Update upload validation
- [ ] Write unit tests for new parsers
- [ ] Update documentation

#### Week 15: Batch Upload & Processing
- [ ] Implement batch upload handler
- [ ] Create batch processing service
- [ ] Implement progress tracking
- [ ] Update frontend for batch upload
- [ ] Implement batch status display
- [ ] Add error handling for batch operations
- [ ] Performance testing with large batches

#### Week 16: Advanced Drawing Tools
- [ ] Implement point drawing tool
- [ ] Implement line drawing tool
- [ ] Implement rectangle tool
- [ ] Implement circle tool
- [ ] Create tool selection UI
- [ ] Implement vertex editing (add/move/delete)
- [ ] Add snap to features functionality
- [ ] Implement measurement tools (distance, area, perimeter)

#### Week 17: Layer Management Enhancement
- [ ] Implement layer versioning API
- [ ] Create version diff viewer
- [ ] Implement layer metadata editing
- [ ] Add layer activation/deactivation
- [ ] Implement layer access control
- [ ] Create layer import/export
- [ ] Add layer statistics (feature count, bbox)
- [ ] Build admin layer management UI

#### Week 18: Multi-Layer Analysis
- [ ] Update analysis service for multiple layers
- [ ] Implement layer priority/ordering
- [ ] Create layer selection UI
- [ ] Add layer filtering options
- [ ] Implement custom analysis rules
- [ ] Update result display for multi-layer
- [ ] Add layer-specific conflict highlighting

#### Week 19-20: Background Processing & Caching
- [ ] Implement job queue system (Bull/Agones)
- [ ] Create worker service for processing
- [ ] Implement asynchronous file processing
- [ ] Add Redis for caching
- [ ] Cache layer metadata
- [ ] Cache analysis results
- [ ] Implement cache invalidation
- [ ] Update frontend for async operations
- [ ] Add real-time progress updates (WebSocket/SSE)

#### Week 21-22: PDF Reports & Documentation
- [ ] Implement PDF generation service
- [ ] Create report templates
- [ ] Add report customization options
- [ ] Implement report download
- [ ] Create report viewer UI
- [ ] Write API documentation (Swagger)
- [ ] Update user documentation
- [ ] Create admin guide

---

### Phase 3 Tasks

#### Week 23-24: Monitoring & Observability
- [ ] Set up Prometheus metrics collection
- [ ] Configure Grafana dashboards
- [ ] Implement health check endpoints
- [ ] Add structured logging
- [ ] Set up log aggregation
- [ ] Create alerting rules
- [ ] Implement error tracking (Sentry integration)

#### Week 25: API Documentation & Webhooks
- [ ] Implement Swagger/OpenAPI documentation
- [ ] Create interactive API explorer
- [ ] Design webhook system
- [ ] Implement webhook delivery service
- [ ] Add webhook retry logic
- [ ] Create webhook management UI
- [ ] Document webhooks

#### Week 26-27: Advanced Features
- [ ] Implement advanced search with filters
- [ ] Add data export (Excel, GeoJSON)
- [ ] Create user profile management
- [ ] Implement audit log viewer
- [ ] Add email notification system
- [ ] Implement email templates
- [ ] Create notification preferences UI

#### Week 28-29: Mobile & PWA
- [ ] Improve mobile responsiveness
- [ ] Implement PWA manifest
- [ ] Create service worker for offline mode
- [ ] Add offline sync functionality
- [ ] Optimize for mobile performance
- [ ] Mobile testing on various devices

#### Week 30-32: Performance & Security Hardening
- [ ] Database query optimization
- [ ] Implement query result caching
- [ ] Add map tile generation for layers
- [ ] Optimize bundle size
- [ ] Implement lazy loading
- [ ] Security audit
- [ ] Penetration testing
- [ ] Fix security vulnerabilities
- [ ] Load testing (JMeter/k6)

#### Week 33-34: Final Polish & Launch
- [ ] User acceptance testing
- [ ] Bug fixes and refinements
- [ ] Performance tuning
- [ ] Final documentation
- [ ] Deployment to production
- [ ] Production monitoring setup
- [ ] Launch preparation
- [ ] Go-live

---

## Assumptions & Risks

### Assumptions

1. **Spatial Data Quality**
   - Assumption: Uploaded spatial files contain valid geometries
   - Reality: Files may have errors, self-intersections, invalid coordinates
   - Mitigation: Implement robust validation and repair functions

2. **Coordinate Systems**
   - Assumption: Most files use WGS84 or UTM
   - Reality: Files may use various coordinate systems (local, projected)
   - Mitigation: Auto-detect and support multiple coordinate systems

3. **Official Layer Availability**
   - Assumption: Official RTRW layers are available in standard formats
   - Reality: May need to convert from various formats or coordinate systems
   - Mitigation: Support multiple formats and provide conversion tools

4. **User Technical Expertise**
   - Assumption: Users have basic GIS knowledge
   - Reality: Users may be non-technical
   - Mitigation: Provide clear UI, help documentation, and error messages

5. **File Sizes**
   - Assumption: Uploaded files are reasonably sized (< 50MB)
   - Reality: Some users may upload large files
   - Mitigation: Implement file size limits and suggest alternatives

6. **Browser Performance**
   - Assumption: Modern browsers can handle complex map rendering
   - Reality: Large datasets may cause performance issues
   - Mitigation: Implement geometry simplification and tile-based rendering

7. **GDAL/DWG Support**
   - Assumption: GDAL can read DWG files
   - Reality: DWG support may require additional libraries or conversion
   - Mitigation: Research DWG support and provide alternatives if needed

8. **Analysis Rules**
   - Assumption: Spatial analysis rules are clearly defined
   - Reality: Rules may be complex and require customization
   - Mitigation: Create configurable analysis rules and provide admin interface

### Risks

#### High Priority Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| **Complex file formats fail to parse** | High | Medium | Thorough testing with real data, provide fallback options |
| **Spatial analysis incorrect** | Critical | Medium | Extensive testing, validation against known results |
| **Performance issues with large datasets** | High | High | Implement tiling, pagination, caching, optimization |
| **Security vulnerabilities in file upload** | Critical | Medium | Strict validation, sandboxing, regular security audits |

#### Medium Priority Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| **GDAL/DWG parsing issues** | Medium | High | Research alternatives, provide format conversion tools |
| **Coordinate system transformation errors** | High | Medium | Use PROJ library, test with various coordinate systems |
| **Browser compatibility issues** | Medium | Low | Test on multiple browsers, implement progressive enhancement |
| **Database performance at scale** | High | Medium | Optimize queries, add indexes, implement caching |
| **Data loss during file processing** | High | Low | Regular backups, transaction management, error recovery |

#### Low Priority Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| **Third-party library vulnerabilities** | Medium | Low | Regular updates, dependency scanning |
| **User adoption resistance** | Medium | Medium | Provide training, good documentation, support |
| **Legal compliance issues** | High | Low | Consult legal experts, implement data privacy controls |
| **Infrastructure costs** | Medium | Low | Optimize resource usage, use managed services |

### Unclear Parts / Questions

1. **Analysis Rules**
   - What are the specific spatial analysis rules for RTRW checking?
   - What constitutes a "conflict" vs "warning" vs "compliant"?
   - Are there different rules for different types of permits?

2. **Official Layer Management**
   - Who is responsible for maintaining official layers?
   - What is the update frequency for official layers?
   - How are version changes communicated to users?

3. **User Roles & Permissions**
   - Are there more than 3 roles (admin, user, viewer)?
   - What specific permissions should each role have?
   - Is there an approval workflow for certain actions?

4. **Reporting Requirements**
   - What specific data should be included in reports?
   - Are report templates customizable?
   - Should reports be archived or temporary?

5. **Deployment Environment**
   - What is the target production environment (cloud, on-premise)?
   - What are the availability requirements (SLA)?
   - What is the expected user base size?

6. **Integration Points**
   - Are there external systems to integrate with?
   - Is there an existing user authentication system (SSO)?
   - Are there existing databases or APIs to connect to?

7. **Data Privacy**
   - What user data can be stored?
   - How long should uploaded files be retained?
   - Are there data residency requirements?

8. **GDAL/DWG Support**
   - Is DWG support critical or nice-to-have?
   - If DWG is problematic, what is the alternative?
   - Can we require users to convert DWG to DXF first?

---

## Next Steps

1. **Review this document** with stakeholders to validate assumptions
2. **Clarify unclear parts** and define analysis rules
3. **Prioritize features** based on business requirements
4. **Set up development environment** using provided Docker setup
5. **Begin Phase 1 implementation** starting with project setup
6. **Establish code review process** and quality standards
7. **Set up CI/CD pipeline** (GitHub Actions or GitLab CI)
8. **Define testing strategy** (unit, integration, E2E)
9. **Create user stories** from task breakdown
10. **Schedule regular checkpoints** to review progress

---

**Document End**
