# 5G User Equipment Metrics Collector

This project collects, processes, and serves OAI 5G UE telemetry metrics.
More details can be found at the link:
[My Notion](https://gravel-stream-c9a.notion.site/abce5fbc39b64dcfa3ab0bb77983cfc4)

## Data Flow
1. OAI sends binary telemetry data through Unix Domain Socket
2. Reader deserializes data and sends `RawTelemetry` to channel
3. Aggregator groups data by time windows and processes
4. Processed metrics stored in memory and broadcast via WebSocket
5. Clients receive both historical and real-time data

##  Prerequisites

- Go 1.22.2 or higher
- OpenAirInterface 5G  UE running and configured to send telemetry data

## Installation

### Clone the Repository

```bash
git clone https://github.com/vladimir-ponomarenko/ue-metrics-collector-5g.git
cd ue-metrics-collector-5g
```

### Build the Application

```bash
# Build the collector
go build -o bin/collector ./cmd/collector/main.go

# Build the test client (optional)
go build -o bin/client_test ./cmd/client_test/main.go
```

Or use Go directly:

```bash
# Run collector directly
go run cmd/collector/main.go

# Run test client directly
go run cmd/client_test/main.go
```

## Usage

### Starting the Collector

```bash
# Start the collector (listens on Unix socket and HTTP port 8080)
./bin/collector

# Or run directly with Go
go run cmd/collector/main.go
```

The collector will:
- Create a Unix Domain Socket at `/tmp/oai_ue_telemetry.sock`
- Start an HTTP server on port 8080
- Begin listening for telemetry data

### Running the Test Client

```bash
# Run the test client to view metrics
./bin/client_test

# Or run directly with Go
go run cmd/client_test/main.go
```

The client will:
- Fetch historical data from the REST API
- Connect to the WebSocket for real-time updates
- Display metrics in a tabular format

### Configuration

The collector is configured with these hardcoded constants:

| Configuration | Default Value | Description |
|---------------|---------------|-------------|
| Unix Socket Path | `/tmp/oai_ue_telemetry.sock` | Path for OAI telemetry input |
| HTTP Port | `8080` | Port for API and WebSocket |
| Aggregation Window | `1 second` | Time window for metric aggregation |
| History Size | `300 entries` | Number of historical entries (~5 minutes) |

## API Endpoints

### REST API

- `GET /api/history` - Retrieve all historical metrics
- Response: Array of `ProcessedMetric` objects in JSON format

### WebSocket

- `WS /ws` - Real-time metric updates
- Messages: `ProcessedMetric` objects in JSON format
