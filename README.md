# Company Service (Go)

Microservice for managing company profiles, team members, and statistics.

## Features

- **Company Management**: CRUD operations for company profiles
- **Member Management**: Add, remove, update team members with role-based access
- **Statistics Tracking**: Track jobs posted, applications received, active positions
- **Access Control**: Owner and member permissions
- **Email Invitations**: Invite members to join company (TODO)
- **gRPC Support**: Inter-service communication (TODO)

## Architecture

- **Framework**: Gin (HTTP), gRPC
- **Database**: MongoDB (primary storage)
- **Auth**: Links to Supabase user IDs

## Port

- HTTP: `8001`
- gRPC: `50052`

## Routes

### Companies (`/companies/v1`)

- `POST /create` - Create company profile
- `GET /list` - List all companies (paginated)
- `GET /:id` - Get company by ID
- `GET /user/:userId` - Get companies for a user
- `PATCH /:id` - Update company profile
- `DELETE /:id` - Soft delete company

### Members (`/members/v1`)

- `POST /add` - Add member to company
- `PATCH /:memberId` - Update member role/permissions
- `DELETE /:memberId` - Remove member from company
- `GET /company/:companyId` - Get all members of a company

### Stats (`/stats/v1`)

- `GET /company/:companyId` - Get company statistics
- `PATCH /company/:companyId/increment` - Increment stat counters

## Environment Variables

```bash
APP_PORT=8001
GRPC_PORT=50052
ENVIRONMENT=dev

# MongoDB
MONGODB_URI=mongodb://localhost:27017
MONGO_DB=hush

# gRPC Clients
AUTH_GRPC_HOST=localhost:50051
JOB_GRPC_HOST=localhost:50054

# SMTP (for member invitations)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_EMAIL=your-email@gmail.com
SMTP_PASSWORD=your-app-password

# Frontend
FRONTEND_URL=http://localhost:3000
```

## Setup

1. Copy environment variables:
   ```bash
   cp .env.example .env
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Run the service:
   ```bash
   go run main.go
   ```
