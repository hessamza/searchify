# Searchify 🔍

A production-ready, enterprise-grade search indexing microservice built with Go, implementing **Hexagonal Architecture** (Ports & Adapters) and **Clean Architecture** principles. Searchify provides a generic, scalable solution for indexing and searching multiple entity types (products, users, etc.) with support for Elasticsearch and OpenSearch.

![Go Version](https://img.shields.io/badge/Go-1.25.1-blue)
![License](https://img.shields.io/badge/License-MIT-green)
![Architecture](https://img.shields.io/badge/Architecture-Hexagonal-orange)

## 🎯 Project Overview

Searchify is a microservice designed to serve multiple systems (e.g., e-commerce for products, user management for users) with a unified search infrastructure. It handles bulk indexing from PostgreSQL databases into search engines, provides RESTful APIs for searching, and supports multiple entity types through a generic, extensible architecture.

### Key Highlights

- ✅ **Hexagonal Architecture** - Clean separation of concerns, highly testable
- ✅ **Multi-Entity Support** - Generic design supporting products, users, and easily extensible
- ✅ **Multi-Search Engine** - Supports both Elasticsearch and OpenSearch
- ✅ **Production Ready** - Graceful shutdown, checkpointing, error handling, concurrent safety
- ✅ **Persian/Farsi Text Support** - Optimized search queries for Persian text
- ✅ **Bulk Operations** - Efficient batch processing with checkpointing for resumable jobs

## 🏗️ Architecture

### Hexagonal Architecture (Ports & Adapters)

This project follows **Hexagonal Architecture** principles, ensuring clear separation between business logic and infrastructure:

```
┌─────────────────────────────────────────────────────────────┐
│                        Domain Layer                          │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │ Product  │  │   User   │  │  Entity  │  │Indexing  │   │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘   │
└─────────────────────────────────────────────────────────────┘
                           ▲
                           │
┌─────────────────────────────────────────────────────────────┐
│                    Application Layer                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Use Cases: Index, BulkIndex, Search, Stats          │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
         ▲                                    ▲
         │                                    │
┌────────┴────────┐              ┌────────────┴──────────┐
│  Input Ports    │              │   Output Ports        │
│  (HTTP Handlers)│              │  (Repos, Search)      │
└────────┬────────┘              └────────────┬──────────┘
         │                                    │
┌────────┴────────────────────────────────────┴──────────┐
│              Adapters (Infrastructure)                  │
│  ┌─────────────┐  ┌─────────────┐  ┌──────────────┐  │
│  │ Gin HTTP    │  │ PostgreSQL  │  │ Elasticsearch│  │
│  │             │  │             │  │ OpenSearch   │  │
│  └─────────────┘  └─────────────┘  └──────────────┘  │
└────────────────────────────────────────────────────────┘
```

### Directory Structure

```
searchify/
├── cmd/app/                    # Application entrypoint
│   ├── main.go
│   └── bootstrap.go           # Dependency injection
├── internal/
│   ├── domain/                # Business entities & rules
│   │   ├── entity/           # Generic entity interface
│   │   ├── product/          # Product domain
│   │   ├── user/             # User domain
│   │   └── indexing/         # Checkpoint domain
│   ├── application/           # Use cases (business logic)
│   │   ├── product/          # Product use cases
│   │   └── user/             # User use cases
│   ├── ports/                 # Interfaces (contracts)
│   │   ├── input/http/       # HTTP input ports
│   │   └── output/           # Output ports (repos, search)
│   ├── adapters/              # Infrastructure implementations
│   │   ├── input/http/gin/   # Gin HTTP handlers
│   │   └── output/
│   │       ├── persistence/postgres/  # DB adapter
│   │       └── search/               # Search adapters
│   │           ├── elasticsearch/
│   │           └── opensearch/
│   └── infrastructure/        # Config, factories
│       ├── config/
│       ├── database/factory/
│       └── search/factory/
└── migrations/                # Database migrations
```

## ✨ Features

### Core Features

- **Generic Entity System** - Single search infrastructure for multiple entity types
- **Bulk Indexing** - Efficient batch processing with checkpointing for large datasets
- **Incremental Indexing** - Keyset pagination for resumable bulk operations
- **Full-Text Search** - Advanced search with fuzzy matching, wildcards, and Persian/Farsi support
- **Multi-Engine Support** - Seamlessly switch between Elasticsearch and OpenSearch
- **Graceful Shutdown** - Proper resource cleanup and connection management
- **Checkpoint System** - Resume failed bulk jobs from last successful point
- **Index Statistics** - Get document counts and index health metrics

### Search Features

- **Multi-language Support** - Optimized for Persian/Farsi text search
- **Fuzzy Matching** - AUTO fuzziness for typo tolerance
- **Field Boosting** - Prioritize matches in name over description
- **Pagination** - Efficient result pagination with configurable page sizes
- **Type Filtering** - Filter results by entity type (product, user, etc.)

### Technical Features

- **Dependency Injection** - Explicit dependency management
- **Interface-Driven Design** - Highly testable and extensible
- **Error Handling** - Comprehensive error wrapping and context
- **Context Propagation** - Proper context handling for timeouts and cancellation
- **Concurrent Safety** - Atomic operations for bulk job coordination

## 🛠️ Tech Stack

### Backend
- **Go 1.25.1** - Primary language
- **Gin** - HTTP web framework
- **GORM** - ORM for PostgreSQL
- **PostgreSQL** - Primary database

### Search Engines
- **Elasticsearch 8.x** - Full-text search engine
- **OpenSearch** - Open-source Elasticsearch fork (compatible)

### Architecture Patterns
- **Hexagonal Architecture** (Ports & Adapters)
- **Clean Architecture**
- **Domain-Driven Design (DDD)**
- **Repository Pattern**
- **Factory Pattern**

## 🚀 Quick Start

### Prerequisites

- Go 1.25.1 or higher
- PostgreSQL 12+
- Elasticsearch 8.x or OpenSearch 2.x
- Make (optional, for convenience commands)

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/hessamza/searchify.git
cd searchify
```

2. **Install dependencies**
```bash
go mod download
```

3. **Configure environment**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Set up environment variables**
```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=searchify
DB_SSL_MODE=disable

# Search Engine
SEARCH_TYPE=elasticsearch  # or "opensearch"
SEARCH_URL=http://localhost:9200
SEARCH_USER=elastic
SEARCH_PASSWORD=your_password
SEARCH_WRITE_ALIAS=products
SEARCH_READ_ALIAS=products

# Application
CLIENT_REST_IP=0.0.0.0
CLIENT_REST_PORT=8080
APP_RUN_MIGRATIONS=true
```

5. **Run migrations** (if `APP_RUN_MIGRATIONS=true`)
   The application will automatically run migrations on startup.

6. **Start the service**
```bash
go run cmd/app/main.go
```

The service will start on `http://localhost:8080`

## 📚 API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Products API

#### 1. Index Single Product
Index a single product immediately.

**Endpoint:** `POST /products`

**Request Body:**
```json
{
  "id": "prod-123",
  "name": "Laptop Pro",
  "updatedAt": "2025-01-15T10:30:00Z",
  "createdAt": "2025-01-01T00:00:00Z"
}
```

**Response:**
```json
{
  "status": "indexed"
}
```

#### 2. Bulk Index Products
Trigger bulk indexing of all products from the database. Deletes existing products before reindexing.

**Endpoint:** `POST /products/bulk`

**Response:**
```json
{
  "status": "started"
}
```

**Note:** This operation runs asynchronously. Check logs for progress.

#### 3. Search Products
Search products by name with fuzzy matching and Persian/Farsi support.

**Endpoint:** `GET /products/search`

**Query Parameters:**
- `q` (required) - Search query string
- `from` (optional) - Pagination offset (default: 0)
- `size` (optional) - Page size (default: 20, max: 100)

**Example (Persian/Farsi):**
```bash
curl "http://localhost:8080/api/v1/products/search?q=جامدادی&from=0&size=10"
```

**Example (English):**
```bash
curl "http://localhost:8080/api/v1/products/search?q=laptop&from=0&size=10"
```


**Response (English Product):**
```json
{
  "total": 25,
  "results": [
    {
      "id": "prod-456",
      "type": "product",
      "score": 2.3,
      "source": {
        "id": "prod-456",
        "name": "Laptop Pro 15-inch",
        "description": "High-performance laptop with 16GB RAM and 512GB SSD",
        "type": "product",
        "brand": {
          "id": 2,
          "code": "TECH001",
          "titleEn": "Tech Brand"
        },
        "updatedAt": "2025-01-20T14:30:00Z",
        "createdAt": "2025-01-10T09:00:00Z"
      }
    }
  ]
}
```

#### 4. Get Index Statistics
Get statistics about the product index.

**Endpoint:** `GET /products/stats`

**Response:**
```json
{
  "documentCount": 1250,
  "indexName": "",
  "alias": "products"
}
```

### Users API

#### 1. Bulk Index Users
Trigger bulk indexing of all users from the database.

**Endpoint:** `POST /users/bulk`

**Response:**
```json
{
  "status": "started"
}
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | - |
| `DB_PORT` | PostgreSQL port | - |
| `DB_USER` | Database user | - |
| `DB_PASSWORD` | Database password | - |
| `DB_NAME` | Database name | - |
| `DB_SSL_MODE` | SSL mode | `disable` |
| `SEARCH_TYPE` | Search engine type (`elasticsearch`/`opensearch`) | `elasticsearch` |
| `SEARCH_URL` | Search engine URL | - |
| `SEARCH_USER` | Search engine username | - |
| `SEARCH_PASSWORD` | Search engine password | - |
| `SEARCH_WRITE_ALIAS` | Write alias for indexing | - |
| `SEARCH_READ_ALIAS` | Read alias for searching | - |
| `CLIENT_REST_IP` | HTTP server IP | `0.0.0.0` |
| `CLIENT_REST_PORT` | HTTP server port | `8080` |
| `APP_RUN_MIGRATIONS` | Auto-run migrations on startup | `false` |

## 🏛️ Architecture Details

### Domain Layer
- **Entities**: Pure business objects with no infrastructure dependencies
- **Value Objects**: Immutable objects like `Brand`
- **Domain Services**: Business logic within entities

### Application Layer
- **Use Cases**: Orchestrate domain operations
- **DTOs**: Data transfer objects for input/output
- **No framework dependencies**: Pure business logic

### Ports (Interfaces)
- **Input Ports**: HTTP handler interfaces
- **Output Ports**: Repository and search gateway interfaces

### Adapters (Infrastructure)
- **HTTP Adapters**: Gin framework handlers
- **Database Adapters**: GORM implementations
- **Search Adapters**: Elasticsearch/OpenSearch clients

### Dependency Flow
```
HTTP Request → Gin Handler → Use Case → Repository/Search Gateway
                                     ↓
                              Domain Entity
```

## 🧪 Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/application/product/...
```

### Test Structure
- **Unit Tests**: Test use cases with mocked dependencies
- **Integration Tests**: Test with real database/search engine
- **Table-Driven Tests**: Go best practices for test cases

## 📊 Performance

- **Bulk Indexing**: Processes batches of 5,000 documents
- **Checkpointing**: Allows resuming from last successful batch
- **Keyset Pagination**: Efficient database queries without OFFSET
- **Concurrent Safety**: Atomic operations prevent race conditions
- **Connection Pooling**: Efficient database connection management

## 🔐 Security Considerations

- Environment-based configuration (no hardcoded secrets)
- Input validation on API endpoints
- SQL injection prevention (GORM parameterized queries)
- Context-based timeouts for all operations
- Graceful error handling without exposing internals

## 🚧 Future Enhancements

- [ ] OpenTelemetry tracing integration
- [ ] Prometheus metrics endpoint
- [ ] Rate limiting middleware
- [ ] Authentication/Authorization
- [ ] gRPC API support
- [ ] Redis caching layer
- [ ] Advanced filtering options
- [ ] Search result highlighting
- [ ] Multi-tenancy support

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 👤 Author

**Hessam Zaheri**
- GitHub: [@hessamza](https://github.com/hessamza)
- LinkedIn: [Hessam Zaheri](https://www.linkedin.com/in/hessam-zaheri/)

## 🙏 Acknowledgments

- Inspired by Hexagonal Architecture principles (Alistair Cockburn)
- Built following Go best practices and Clean Architecture guidelines
- Thanks to the Go and Elasticsearch communities

---

⭐ If you found this project helpful, please give it a star!

