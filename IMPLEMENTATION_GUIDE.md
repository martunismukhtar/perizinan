# Implementation Guide

This document provides step-by-step guidance for implementing the WebGIS Building Permit Management System.

## 📋 Pre-Implementation Checklist

Before starting implementation, ensure you have:

- [ ] Docker and Docker Compose installed
- [ ] Go 1.21+ installed (for local development)
- [ ] Node.js 18+ installed (for local development)
- [ ] Git installed
- [ ] Access to PostgreSQL/PostGIS (or use Docker)
- [ ] Basic understanding of Go, React, and GIS concepts

## 🎯 Development Phases

### Phase 1: MVP (Minimum Viable Product)

#### Backend Implementation

1. **Core Setup** ✅
   - [x] Go project structure
   - [x] Database schema (PostgreSQL + PostGIS)
   - [x] Docker configuration
   - [x] Environment configuration

2. **API Infrastructure** (Next Steps)
   - [ ] Complete HTTP server setup
   - [ ] Implement middleware (CORS, logging, auth)
   - [ ] Set up routing with Gorilla Mux or Gin
   - [ ] Implement database connection pool

3. **Authentication Module**
   - [ ] User registration endpoint
   - [ ] User login endpoint with JWT
   - [ ] Password hashing (bcrypt)
   - [ ] JWT token generation and validation
   - [ ] Auth middleware

4. **File Upload Module**
   - [ ] File upload endpoint (multipart/form-data)
   - [ ] Format validation (Excel, KML, Shapefile, GeoJSON, etc.)
   - [ ] Coordinate system detection
   - [ ] File storage (local/S3)
   - [ ] Geometry extraction using GDAL/OGR

5. **Drawing Module**
   - [ ] Save drawing endpoint (GeoJSON format)
   - [ ] Get drawings endpoint
   - [ ] Update/Delete drawing endpoints
   - [ ] Geometry validation

6. **Analysis Module**
   - [ ] Spatial analysis endpoint
   - [ ] Overlay logic with official layers
   - [ ] Intersection detection
   - [ ] Containment check
   - [ ] Zoning match logic
   - [ ] Result generation

7. **Layer Management Module** (Admin)
   - [ ] Upload official layer endpoint
   - [ ] List layers endpoint
   - [ ] Get layer details endpoint
   - [ ] Update/Delete layer endpoints
   - [ ] Layer metadata management

#### Frontend Implementation

1. **Core Setup** ✅
   - [x] React project structure
   - [x] Redux store setup
   - [x] Routing setup
   - [x] Tailwind CSS configuration
   - [x] API service setup
   - [x] Basic layout
   - [x] Placeholder pages

2. **Authentication Pages**
   - [ ] Login form with validation
   - [ ] Register form (if needed)
   - [ ] Logout functionality
   - [ ] Protected route wrapper
   - [ ] Token storage and refresh

3. **Dashboard Page**
   - [ ] Statistics cards (files, analyses, reports)
   - [ ] Recent activity list
   - [ ] Quick action buttons
   - [ ] Charts/graphs for analytics

4. **Upload Page**
   - [ ] Drag & drop file upload component
   - [ ] File type validation
   - [ ] Upload progress indicator
   - [ ] File preview (map preview if possible)
   - [ ] Batch upload support
   - [ ] Error handling and display

5. **Drawing Page**
   - [ ] OpenLayers map integration
   - [ ] Drawing tools (Point, Line, Polygon, Rectangle, Circle)
   - [ ] Drawing mode toggle
   - [ ] Geometry editing (add/move/delete vertices)
   - [ ] Measurement tools (distance, area, perimeter)
   - [ ] Save drawing to backend
   - [ ] Clear drawing functionality
   - [ ] Layer switcher

6. **Analysis Page**
   - [ ] Select geometry (uploaded or drawn)
   - [ ] Trigger analysis button
   - [ ] Loading state indicator
   - [ ] Results display (table/cards)
   - [ ] Conflict visualization on map
   - [ ] Recommendations display
   - [ ] Export results (PDF/Excel)

7. **Results Page**
   - [ ] Analysis history list
   - [ ] Detailed analysis view
   - [ ] Report generation
   - [ ] Download reports

### Phase 2: Enhanced Features

#### Backend Enhancements

- [ ] Batch file processing
- [ ] Advanced spatial analysis (buffer, dissolve, union)
- [ ] Report generation (PDF, Excel)
- [ ] Webhook notifications
- [ ] Audit logging
- [ ] Rate limiting
- [ ] Caching (Redis)

#### Frontend Enhancements

- [ ] Advanced drawing tools (snapping, freehand)
- [ ] Real-time analysis progress
- [ ] Interactive report builder
- [ ] Data export/import
- [ ] User preferences
- [ ] Dark mode
- [ ] Mobile responsiveness

### Phase 3: Advanced Features

#### Backend Advanced

- [ ] Real-time collaboration (WebSocket)
- [ ] Background job processing
- [ ] Advanced analytics
- [ ] Machine learning integration
- [ ] Government system integration APIs

#### Frontend Advanced

- [ ] Real-time collaboration UI
- [ ] Advanced analytics dashboard
- [ ] Mobile app (React Native)
- [ ] Offline support

## 🚀 Quick Start Commands

### Initial Setup

```bash
# Clone and setup
git clone <repository-url>
cd perizinan
make setup
```

### Development Workflow

```bash
# Start all services
make up

# View logs
make logs

# Access database shell
make db-shell

# Restart services
make restart
```

### Local Development (without Docker)

```bash
# Terminal 1 - Backend
cd backend
go run cmd/api/main.go

# Terminal 2 - Frontend
cd frontend
npm run dev
```

## 📝 Implementation Notes

### File Format Support

**Excel (.xlsx, .csv)**
- Use `xlsx` library for Excel files
- Parse CSV with standard Go CSV reader
- Extract lat/long columns
- Create Point geometries

**KML/KMZ**
- Use `github.com/paulmach/orb` for KML parsing
- Extract features and convert to GeoJSON

**Shapefile**
- Use GDAL/OGR bindings or `github.com/terraswap/go-shapefile`
- Read .shp, .dbf, .shx files
- Convert to GeoJSON

**GeoJSON**
- Native format, direct storage
- Validate GeoJSON structure

**GPX**
- Parse XML structure
- Extract track points
- Create LineString or Point features

**DXF/DWG**
- Use `github.com/xyproto/golang-dxf` for DXF
- For DWG, may need external converter (libredwg)
- Extract geometry and convert

### Spatial Analysis Logic

**Intersection Check**
```sql
SELECT COUNT(*) FROM official_layers
WHERE ST_Intersects(
  official_layers.geom,
  ST_GeomFromText('$input_geom', 4326)
);
```

**Containment Check**
```sql
SELECT * FROM official_layers
WHERE ST_Contains(
  official_layers.geom,
  ST_GeomFromText('$input_geom', 4326)
);
```

**Area Calculation**
```sql
SELECT ST_Area(ST_Transform(geom, 3857)) / 10000 as hectares
FROM spatial_files WHERE id = $id;
```

### OpenLayers Integration

**Map Initialization**
```javascript
import Map from 'ol/Map'
import View from 'ol/View'
import TileLayer from 'ol/layer/Tile'
import OSM from 'ol/source/OSM'

const map = new Map({
  target: 'map',
  layers: [
    new TileLayer({
      source: new OSM()
    })
  ],
  view: new View({
    center: [0, 0],
    zoom: 2
  })
})
```

**Drawing Tools**
```javascript
import Draw from 'ol/interaction/Draw'
import VectorSource from 'ol/source/Vector'
import VectorLayer from 'ol/layer/Vector'

const source = new VectorSource()
const vector = new VectorLayer({ source })
const draw = new Draw({ source, type: 'Polygon' })

map.addInteraction(draw)
```

## 🧪 Testing Strategy

### Backend Testing

```bash
# Unit tests
go test ./internal/...

# Integration tests
go test ./tests/...

# With coverage
go test -cover ./...
```

### Frontend Testing

```bash
# Unit tests
npm test

# E2E tests (with Cypress)
npm run test:e2e
```

## 📊 Performance Considerations

### Database Optimization
- Add spatial indexes: `CREATE INDEX idx_geom ON spatial_files USING GIST (geom);`
- Use connection pooling
- Implement query caching
- Optimize complex spatial queries

### Backend Optimization
- Use goroutines for concurrent processing
- Implement response caching
- Use streaming for large file uploads
- Optimize GDAL/OGR operations

### Frontend Optimization
- Implement lazy loading for map layers
- Use Web Workers for heavy computations
- Implement virtual scrolling for large lists
- Optimize bundle size with code splitting

## 🔒 Security Considerations

- Always validate and sanitize user inputs
- Use parameterized queries to prevent SQL injection
- Implement rate limiting on API endpoints
- Use HTTPS in production
- Secure file uploads (validate types, scan for malware)
- Implement proper CORS configuration
- Use environment variables for secrets
- Regular security audits

## 🐛 Common Issues & Solutions

### GDAL Installation Issues
```bash
# Ubuntu/Debian
sudo apt-get install gdal-bin libgdal-dev

# macOS
brew install gdal
```

### PostGIS Extension Issues
```sql
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS postgis_topology;
```

### CORS Issues
Configure `ALLOWED_ORIGINS` in backend `.env` file

### File Size Limits
Adjust `client_max_body_size` in nginx.conf
Adjust multipart file size limits in Go server

## 📚 Additional Resources

- [PostGIS Documentation](https://postgis.net/documentation/)
- [OpenLayers Documentation](https://openlayers.org/en/latest/doc/)
- [Go Database/SQL](https://go.dev/database/sql)
- [React Router](https://reactrouter.com/)
- [TanStack Query](https://tanstack.com/query/latest)

## 🤝 Contribution Guidelines

1. Follow existing code style
2. Write tests for new features
3. Update documentation
4. Create meaningful commit messages
5. Ensure all tests pass before submitting PR

## 📞 Support

For implementation questions:
1. Check existing issues
2. Review SYSTEM_DESIGN.md
3. Consult API documentation
4. Create new issue with detailed description

---

**Note**: This is a living document. Update it as implementation progresses and new patterns emerge.
