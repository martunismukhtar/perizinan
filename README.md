# Perizinan - WebGIS Building Permit Management System

A comprehensive WebGIS platform for building permit management, focusing on automation, transparency, and process efficiency.

## 🎯 System Overview

This platform allows users to upload, draw, and manage spatial data, then automatically overlay submitted geometries with official spatial layers (e.g., RTRW) and return analysis results.

## 🧩 Core Features

### Multi-Format Spatial Input
- **Upload Support**: Excel (.xlsx, .csv), KML/KMZ, Shapefile, GeoJSON, GPX, DXF/DWG
- **Drawing Tools**: Point, polyline, polygon, rectangle, circle, freehand drawing
- **Interactive Features**: Edit vertices, snap to features, measurement tools

### Spatial Analysis
- Automatic overlay with official spatial layers (RTRW, zoning, boundaries)
- Spatial checks (intersection, containment, zoning match)
- Visualization of results on map and structured reports

### Admin Features
- Upload and manage official spatial datasets
- Layer management with metadata and version control
- Access control

## 🧱 Tech Stack

### Backend
- **Language**: Go (Golang)
- **Database**: PostgreSQL + PostGIS
- **API**: RESTful API

### Frontend
- **Framework**: React JS (JavaScript)
- **Map Library**: OpenLayers
- **State Management**: TanStack (React Query + Redux Toolkit)
- **Styling**: Tailwind CSS

### Infrastructure
- **Containerization**: Docker & Docker Compose
- **Web Server**: Nginx
- **Development**: Local PostgreSQL/PostGIS

## 📁 Project Structure

```
perizinan/
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go           # Backend entry point
│   ├── internal/
│   │   ├── config/               # Configuration management
│   │   ├── db/                   # Database connection
│   │   ├── handlers/             # HTTP handlers
│   │   ├── models/               # Data models
│   │   ├── services/             # Business logic
│   │   └── middleware/           # Middleware
│   ├── db/
│   │   └── migrations/           # SQL migrations
│   ├── go.mod                    # Go dependencies
│   ├── go.sum
│   ├── .env.example              # Environment variables template
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── components/           # React components
│   │   ├── pages/                # Page components
│   │   ├── layouts/              # Layout components
│   │   ├── store/                # Redux store
│   │   ├── services/             # API services
│   │   ├── App.jsx               # Main app component
│   │   └── main.jsx              # Entry point
│   ├── public/                   # Static assets
│   ├── package.json
│   ├── vite.config.js
│   ├── tailwind.config.js
│   ├── .env.example              # Environment variables template
│   └── Dockerfile
├── nginx/
│   └── nginx.conf                # Nginx configuration
├── docker-compose.yml            # Docker Compose configuration
├── Makefile                      # Development commands
└── SYSTEM_DESIGN.md              # Comprehensive system design
```

## 🚀 Getting Started

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for local development)
- Make (optional, for convenience commands)

### Quick Start with Docker

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd perizinan
   ```

2. **Set up environment variables**
   ```bash
   cp backend/.env.example backend/.env
   cp frontend/.env.example frontend/.env
   ```

3. **Build and start services**
   ```bash
   make build
   make up
   ```

4. **Run database migrations**
   ```bash
   make db-migrate
   ```

5. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Nginx (Production): http://localhost:80

### Development Setup

For local development without Docker:

**Backend:**
```bash
cd backend
go mod download
go run cmd/api/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

## 📋 Available Make Commands

```bash
make help          # Show all available commands
make build         # Build all Docker containers
make up            # Start all services
make down          # Stop all services
make restart       # Restart all services
make logs          # View logs from all services
make db-migrate    # Run database migrations
make db-seed       # Seed database with sample data
make db-shell      # Open PostgreSQL shell
make clean         # Remove all containers, volumes, and images
make setup         # Complete development environment setup
```

## 🔧 Configuration

### Backend Environment Variables

Create `backend/.env` from `.env.example`:

```env
APP_NAME=perizinan
APP_ENV=development
APP_PORT=8080
APP_URL=http://localhost:8080

DB_HOST=localhost
DB_PORT=5432
DB_NAME=perizinan_db
DB_USER=perizinan_user
DB_PASSWORD=perizinan_password

JWT_SECRET=your-secret-key-change-this
JWT_EXPIRATION=24h

ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

### Frontend Environment Variables

Create `frontend/.env` from `.env.example`:

```env
VITE_API_URL=http://localhost:8080/api/v1
```

## 📊 Database Schema

The application uses PostgreSQL with PostGIS extension for spatial data handling.

Key tables:
- `users` - User accounts and authentication
- `spatial_files` - Uploaded spatial files
- `official_layers` - Official spatial datasets (RTRW, zoning, etc.)
- `analyses` - Spatial analysis results
- `reports` - Generated reports

See `backend/db/migrations/001_init.sql` for the complete schema.

## 🗺️ API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/logout` - User logout
- `GET /api/v1/auth/me` - Get current user

### Files
- `POST /api/v1/files/upload` - Upload spatial file
- `GET /api/v1/files` - List all files
- `GET /api/v1/files/:id` - Get file details
- `DELETE /api/v1/files/:id` - Delete file

### Drawing
- `POST /api/v1/drawings` - Create drawing
- `GET /api/v1/drawings` - List drawings
- `GET /api/v1/drawings/:id` - Get drawing details
- `PUT /api/v1/drawings/:id` - Update drawing
- `DELETE /api/v1/drawings/:id` - Delete drawing

### Analysis
- `POST /api/v1/analyses` - Create analysis
- `GET /api/v1/analyses` - List analyses
- `GET /api/v1/analyses/:id` - Get analysis details
- `GET /api/v1/analyses/:id/results` - Get analysis results

### Layers (Admin)
- `POST /api/v1/layers` - Upload official layer
- `GET /api/v1/layers` - List layers
- `GET /api/v1/layers/:id` - Get layer details
- `PUT /api/v1/layers/:id` - Update layer
- `DELETE /api/v1/layers/:id` - Delete layer

## 🧪 Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### Frontend Tests
```bash
cd frontend
npm test
```

### All Tests
```bash
make test
```

## 📦 Deployment

### Production Deployment

1. **Update environment variables** for production
2. **Build Docker images**
   ```bash
   docker-compose -f docker-compose.prod.yml build
   ```
3. **Start services**
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   ```

### Production Considerations
- Use strong JWT secrets
- Enable HTTPS/TLS
- Configure proper CORS origins
- Set up database backups
- Configure monitoring and logging
- Implement rate limiting
- Use environment-specific configurations

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 📞 Support

For support and questions, please open an issue in the repository.

## 🗺️ Roadmap

### MVP (Current)
- Basic file upload support
- Simple drawing tools
- Basic spatial analysis
- User authentication

### Phase 2
- Advanced drawing tools (snapping, measurement)
- Multi-layer analysis
- Report generation (PDF, Excel)
- Batch processing

### Phase 3
- Real-time collaboration
- Advanced analytics dashboard
- Mobile application
- Integration with government systems

## 📚 Documentation

For detailed system architecture, API specifications, and development guidelines, see `SYSTEM_DESIGN.md`.
