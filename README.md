# Artha

![Version](https://img.shields.io/badge/version-0.1.0-blue?style=flat-square)
![License](https://img.shields.io/badge/license-TBD-lightgrey?style=flat-square)
![Go](https://img.shields.io/badge/Go-1.26.3-00ADD8?style=flat-square&logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-supported-4169E1?style=flat-square&logo=postgresql)

Artha is a Go-based land valuation and report generation API for managing valuation cases, supporting documents, land assessments, and PDF reports. The backend follows a ports-and-adapters layout with domain-focused feature modules and HTTP/PostgreSQL/Cloudinary adapters.

## Architecture

Artha runs as a Gin HTTP service from `backend/cmd/api`. At startup it loads environment configuration, opens a PostgreSQL connection pool, initializes shared services such as Cloudinary and PDF rendering, wires each feature module, and exposes versioned HTTP routes under `/api/v1`.

The codebase is organized around feature domains. Each domain keeps business models in `domain`, transport contracts in `dto`, HTTP entry points in `handler`, application use cases in `service`, and persistence adapters in `repository`.

```text
backend/
|-- cmd/
|   `-- api/                         # Application entry point
|-- internal/
|   |-- config/                      # Environment configuration
|   |-- database/                    # PostgreSQL pool setup
|   |-- features/
|   |   |-- cases/
|   |   |   |-- domain/              # Case entity
|   |   |   |-- dto/                 # Request/response payloads
|   |   |   |-- handler/             # HTTP adapter
|   |   |   |-- repository/          # PostgreSQL adapter
|   |   |   `-- service/             # Application service
|   |   |-- documents/               # Cloudinary-backed document workflow
|   |   |-- land/                    # Land measurement and valuation logic
|   |   `-- reports/                 # HTML template to PDF report generation
|   |-- middleware/                  # Error handling middleware
|   |-- pkg/                         # Shared response, validation, Cloudinary helpers
|   `-- server/                      # Router and HTTP server lifecycle
|-- migrations/                      # PostgreSQL schema migrations
`-- templates/reports/               # Report templates and styles
```

| Domain | Primary Responsibility | Inbound Adapter | Outbound Adapters |
|---|---|---|---|
| Cases | Register and retrieve valuation cases | HTTP | PostgreSQL |
| Documents | Sign and confirm document uploads | HTTP | PostgreSQL, Cloudinary |
| Land | Convert measurements and calculate valuation outputs | HTTP | PostgreSQL |
| Reports | Render, upload, and redirect to generated PDF reports | HTTP | PostgreSQL, Cloudinary, Chromedp |
| Health | Database readiness check | HTTP | PostgreSQL |

## Tech Stack

### Backend

| Concern | Library |
|---|---|
| Language | Go 1.26.3 |
| HTTP Framework | `github.com/gin-gonic/gin` |
| Database | PostgreSQL |
| PostgreSQL Driver/Pool | `github.com/jackc/pgx/v5` |
| Configuration | `github.com/joho/godotenv`, environment variables |
| Validation | `github.com/go-playground/validator/v10` |
| File Storage | `github.com/cloudinary/cloudinary-go/v2` |
| PDF Rendering | `github.com/chromedp/chromedp` |
| IDs | `github.com/google/uuid` |
| Version Validation | `github.com/Masterminds/semver/v3` |
| Logging | Go `log/slog` plus internal logger package |

### Frontend

| Concern | Library |
|---|---|
| Application Shell | Reserved in `frontend/` |
| Framework | Not configured yet |
| Build Tool | Not configured yet |
| Styling | Not configured yet |
| State Management | Not configured yet |

## Prerequisites & Getting Started

| Requirement | Version/Notes |
|---|---|
| Go | 1.26.3 or compatible with `backend/go.mod` |
| PostgreSQL | Required for cases, documents, land assessments, and reports |
| Cloudinary Account | Required for document uploads and generated PDF storage |
| Chrome/Chromium | Required by Chromedp report rendering |
| Git | Required for cloning the repository |

1. Clone the repository.

```bash
git clone https://github.com/aklesh-dev/artha.git
cd artha
```

2. Configure the backend environment.

```bash
cd backend
cp .env.example .env
```

3. Update `.env` with local credentials.

```yaml
app:
  env: development
  port: 8080
  log_level: info

database:
  url: postgresql://user:password@localhost:5432/artha?sslmode=disable
  max_conns: 10
  min_conns: 2

cloudinary:
  cloud_name: your_cloud_name
  api_key: your_api_key
  api_secret: your_api_secret
  upload_preset: hamro_valuation_unsigned
```

Environment variable equivalent:

```env
APP_ENV=development
APP_PORT=8080
DBURL=postgresql://user:password@localhost:5432/artha?sslmode=disable
DB_MAX_CONNS=10
DB_MIN_CONNS=2
LOG_LEVEL=info
CLOUDINARY_CLOUD_NAME=your_cloud_name
CLOUDINARY_API_KEY=your_api_key
CLOUDINARY_API_SECRET=your_api_secret
CLOUDINARY_UPLOAD_PRESET=hamro_valuation_unsigned
```

4. Apply database migrations.

```bash
psql "$DBURL" -f migrations/001_create_cases.up.sql
psql "$DBURL" -f migrations/002_create_documents.up.sql
psql "$DBURL" -f migrations/003_create_land_valuation.up.sql
psql "$DBURL" -f migrations/004_create_reports.up.sql
```

5. Download dependencies and run the API.

```bash
go mod download
go run ./cmd/api
```

6. Verify readiness.

```bash
curl http://localhost:8080/health/ready
```

## API Reference

### Health

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health/ready` | Checks whether the API can reach PostgreSQL. |

### Cases

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/cases` | Creates a valuation case with bank, branch, client, and kitta details. |
| GET | `/api/v1/cases/{id}` | Retrieves a case by ID. |

### Documents

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/cases/{id}/documents/sign` | Generates a Cloudinary upload signature for a case document. |
| POST | `/api/v1/cases/{id}/documents/confirm` | Confirms a completed Cloudinary upload and stores document metadata. |

### Land

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/cases/{id}/land` | Creates a land assessment and returns valuation calculations. |

### Reports

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/cases/{id}/reports/generate` | Generates a PDF valuation report from a named template and version. |
| GET | `/api/v1/cases/{id}/reports/{report_id}/download` | Redirects to the generated PDF URL when the report is ready. |

## Development

| Task | Command |
|---|---|
| Run API | `cd backend && go run ./cmd/api` |
| Format code | `cd backend && gofmt -w .` |
| Run tests | `cd backend && go test ./...` |
| Run tests with coverage | `cd backend && go test ./... -coverprofile=coverage.out` |
| View coverage | `cd backend && go tool cover -html=coverage.out` |
| Build binary | `cd backend && go build -o api.exe ./cmd/api` |
| Tidy modules | `cd backend && go mod tidy` |
| Apply migrations | `cd backend && psql "$DBURL" -f migrations/001_create_cases.up.sql` |

Mock generation and API documentation generation are not configured in the repository yet. Recommended future additions:

| Concern | Suggested Command |
|---|---|
| Mock generation | `mockgen -source=internal/features/<domain>/service/<file>.go -destination=internal/features/<domain>/mocks/<file>_mock.go` |
| OpenAPI documentation | `swag init -g cmd/api/main.go -o docs` |
