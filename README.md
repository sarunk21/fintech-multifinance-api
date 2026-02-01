# Fintech Multifinance API

API untuk sistem pembiayaan multifinance dengan fitur customer management dan transaction processing.

## Architecture

![Clean Architecture](docs/images/architecture.png)

## Database Design

![Entity Relationship Diagram](docs/images/erd.png)

## Tech Stack

- **Language:** Go 1.23
- **Framework:** Gin
- **Database:** PostgreSQL
- **ORM:** GORM
- **DI:** Wire
- **Deployment:** Docker & Docker Compose

## Quick Start

### Option 1: Docker (Recommended)

```bash
docker-compose up -d
```

API akan berjalan di `http://localhost:8080`

### Option 2: Manual Setup

1. Install dependencies:
```bash
go mod download
```

2. Setup database:
```bash
psql -U postgres -c "CREATE DATABASE multifinance_db;"
psql -U postgres -d multifinance_db -f migrations/schema.sql
```

3. Configure `.env` (copy from `.env.sample`):
```bash
cp .env.sample .env
# Edit .env with your database credentials
```

4. Run application:
```bash
go run cmd/main.go cmd/wire_gen.go
```

## API Endpoints

### Customer Management

**Register Customer**
```bash
POST /api/v1/customers
```

**Get Customer Profile**
```bash
GET /api/v1/customers/:nik
```

**Create Transaction**
```bash
POST /api/v1/customers/:nik/transactions
```

**Get Customer Transactions**
```bash
GET /api/v1/customers/:nik/transactions
```
