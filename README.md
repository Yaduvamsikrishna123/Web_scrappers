# Web Scraper

A Go-based web scraper with REST API support for scraping websites and storing results.

## Prerequisites

- Go 1.25.1 or higher
- MongoDB (optional - can use file storage instead)

## Configuration

The project uses `config/config.yaml` for configuration. You can also use a `.env` file for MongoDB credentials.

### Storage Options

1. **MongoDB** (default): Requires MongoDB running on `localhost:27017`
2. **File Storage**: Set `storage.type: "file"` in config.yaml

## Running the Project

### Option 1: Using MongoDB (Default)

1. Make sure MongoDB is running on `localhost:27017`
2. Run the project:
   ```bash
   go run cmd/main.go
   ```

### Option 2: Using File Storage

1. Edit `config/config.yaml` and change:
   ```yaml
   storage:
     type: "file"
   ```

2. Run the project:
   ```bash
   go run cmd/main.go
   ```

### Option 3: Using Custom Config Path

```bash
go run cmd/main.go -config path/to/your/config.yaml
```

## API Endpoints

Once the server is running (default: `http://localhost:8081`), you can use:

- **POST** `/api/scrape` - Scrape URLs
  ```json
  {
    "urls": ["https://example.com"]
  }
  ```

- **GET** `/api/results` - List all results (with pagination)
  - Query params: `?page=1&limit=10`

- **GET** `/api/results/{url}` - Get result by URL

- **DELETE** `/api/results/{url}` - Delete result by URL

## Environment Variables (Optional)

Create a `.env` file in the project root:

```env
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=Web_scraper
MONGODB_COLLECTION=data
```

## Building

To build the executable:

```bash
go build -o web-scraper cmd/main.go
```

Then run:
```bash
./web-scraper
```

## Testing

A simple test server is available in `test_server.go`:

```bash
go run test_server.go
```

This runs on port `:8082` for basic testing.

