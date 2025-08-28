# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based Bark push notification scheduler application that allows users to schedule delayed push notifications to be sent via the Bark API. The application consists of:

- A web interface for managing scheduled tasks
- A REST API for task CRUD operations  
- A background scheduler that processes tasks at their scheduled time
- SQLite database for task persistence

## Build and Development Commands

```bash
# Build for Linux deployment
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bark-pusher .

# Run locally for development
go run main.go

# Install dependencies
go mod tidy
```

The application runs on port 8090 by default and serves both the web UI at `/` and REST API at `/api/*`.

## Architecture

### Core Components

- **main.go**: Application entry point, sets up Gin router and starts scheduler
- **config/**: Configuration management with hardcoded Bark server URL
- **db/**: Database initialization using GORM with SQLite
- **models/**: Task data model with GORM annotations
- **api/**: REST API handlers for task CRUD operations
- **scheduler/**: Background task scheduler with minute-level precision
- **templates/**: Single HTML file with embedded JavaScript for web UI

### Task Processing Flow

1. Tasks are created via web UI or API with future push_time
2. Background scheduler runs every minute checking for due tasks
3. Due tasks are sent to Bark API using either GET (single device) or POST (multiple devices) methods
4. Successfully sent tasks are marked as `is_pushed = true`

### Key Design Patterns

- The scheduler uses goroutines for concurrent task processing
- Tasks support multiple device keys separated by commas
- The system automatically chooses between GET and POST Bark API methods based on device count
- Database uses GORM's AutoMigrate for schema management

### Configuration

The Bark server URL is hardcoded in `config/config.go` as `https://bark.860724.xyz`. This should be modified for different deployments.

### Database Schema

Tasks contain:
- `device_keys`: Comma-separated Bark device keys
- `title`, `subtitle`, `body`: Message content
- `push_time`: UTC timestamp for when to send
- `is_pushed`: Boolean tracking completion status