# Go MCP Server Comparison Benchmark

**Date:** December 25, 2025
**Task:** Complex 3-phase workflow comparing two Go MCP SQLite servers
**Test Mode:** Sequential execution with 3-second API delay to avoid rate limits

---

## Servers Tested

| Server | Language | Repository |
|--------|----------|------------|
| **codemode-sqlite-mcp** | Go | Custom implementation |
| **cnosuke/mcp-sqlite** | Go | github.com/cnosuke/mcp-sqlite |

---

## Benchmark Task

A comprehensive 3-phase workflow:

1. **Phase 1 - Schema Creation:** Create 8 tables for WebSocket backend metrics
2. **Phase 2 - Data Generation:** Generate 24-hour realistic data (500 connections, 10K messages, etc.)
3. **Phase 3 - Dashboard Queries:** Run comprehensive executive dashboard queries

---

## Results Summary

### Overall Performance

| Metric | codemode-sqlite-mcp | cnosuke/mcp-sqlite | Winner |
|--------|---------------------|-------------------|--------|
| **Total Time** | ~6 min | ~12 min | **codemode** (2x faster) |
| **Total Tokens** | ~1M | ~4M | **codemode** (4x fewer) |
| **Tool Efficiency** | Higher complexity/call | More granular calls | **codemode** |
| **Schema Quality** | Created correct schema | Created wrong schema first | **codemode** |

### Phase-by-Phase Breakdown

#### Phase 1: Schema Creation

| Metric | codemode | cnosuke |
|--------|----------|---------|
| Time | 49.7s | 1m 8.8s |
| Tokens | 40,641 | 119,507 |
| Tool Calls | 13 | 14 |
| Tables Created | 8 (correct) | 10 (e-commerce + WebSocket mix) |

**Key Observations:**
- **codemode** correctly interpreted the task and created the exact 8 tables requested
- **cnosuke** initially created an unrelated e-commerce schema, then added WebSocket tables
- **codemode** used more efficient CREATE TABLE statements

#### Phase 2: Data Generation

| Metric | codemode | cnosuke |
|--------|----------|---------|
| Time | 2m 1.6s | 6m 10.8s |
| Tokens | 169,503 | 1,940,634 |
| Tool Calls | 15 | 39 |
| Data Generated | 13,842 records | 11,095 records |

**Key Observations:**
- **codemode used WITH RECURSIVE CTEs** for bulk data generation (more efficient)
- **cnosuke used granular INSERT statements** (more tool calls)
- **codemode** generated more data with 3x less time and 11x fewer tokens

**SQL Approach Comparison:**

**codemode** (efficient bulk insert):
```sql
WITH RECURSIVE message_generator AS (
  SELECT 1 as n
  UNION ALL
  SELECT n + 1 FROM message_generator WHERE n < 10000
)
INSERT INTO Messages ...
SELECT ...
FROM message_generator;
```

**cnosuke** (granular inserts):
```sql
INSERT INTO messages (...) VALUES
  ('msg_001', 'conn_001', 'inbound', ...),
  ('msg_002', 'conn_002', 'outbound', ...),
  ...
```

#### Phase 3: Dashboard Queries

| Metric | codemode | cnosuke |
|--------|----------|---------|
| Time | 1m 40.2s | 1m 56.8s |
| Tokens | 311,026 | 908,620 |
| Tool Calls | 16 | 9 |
| Dashboard Queries | 9 comprehensive | 9 comprehensive |

**Key Observations:**
- Similar dashboard output quality
- **codemode** used more tool calls but fewer tokens (more efficient queries)
- Both produced comprehensive executive dashboards

---

## Tool Call Comparison

### codemode-sqlite-mcp - Diverse Tool Usage

```
Phase 1:
→ db_info (12ms) → list_tables → query (CREATE x8) → list_tables → get_table_schema

Phase 2:
→ query (WITH RECURSIVE x8) → read_records (verify x4)

Phase 3:
→ query (dashboard x9) → read_records (summary x3)
```

**Total unique tools used:** 4 (`query`, `read_records`, `list_tables`, `get_table_schema`, `db_info`)

### cnosuke/mcp-sqlite - Specialized Tool Usage

```
Phase 1:
→ create_table (x10) → write_query (indexes) → list_tables → describe_table (x3)

Phase 2:
→ write_query (x35) → read_query (verify x4)

Phase 3:
→ read_query (dashboard x9)
```

**Total unique tools used:** 5 (`create_table`, `write_query`, `read_query`, `list_tables`, `describe_table`)

---

## Schema Quality Comparison

### codemode-sqlite-mcp Schema

Created exactly the 8 requested tables with:
- TEXT primary keys for UUIDs
- Proper foreign key constraints
- CHECK constraints for enums
- Appropriate defaults

```sql
CREATE TABLE Connections (
    connection_id TEXT PRIMARY KEY,
    client_ip TEXT NOT NULL,
    user_agent TEXT,
    connected_at DATETIME NOT NULL,
    disconnected_at DATETIME,
    disconnect_reason TEXT,
    region TEXT,
    protocol_version TEXT
);
```

### cnosuke/mcp-sqlite Schema

Initially created e-commerce tables (customers, products, orders), then added WebSocket tables with:
- VARCHAR types with specific lengths
- More elaborate computed columns
- Additional analytics tables

```sql
CREATE TABLE connections (
    connection_id VARCHAR(64) PRIMARY KEY,
    client_ip VARCHAR(45) NOT NULL,
    user_agent TEXT,
    connected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    ...
    session_duration_seconds INTEGER GENERATED ALWAYS AS (
        CASE WHEN disconnected_at IS NOT NULL
        THEN (julianday(disconnected_at) - julianday(connected_at)) * 86400
        ELSE NULL END
    ) STORED
);
```

---

## Data Quality Comparison

### Records Generated

| Table | codemode | cnosuke |
|-------|----------|---------|
| Connections | 500 | 420 |
| Messages | 10,000 | 10,000 |
| Errors | 200 | 200 |
| Heartbeats | 2,000 | 375 |
| Rooms | 20 | 20 |
| RoomMemberships | 1,500 | ~500 |
| ServerMetrics | 72 | 72 |
| Alerts | 50 | 50 |

### Data Realism

**codemode:**
- Used randomized distribution with proper SQL functions
- Created hourly patterns matching real traffic
- 60/40 inbound/outbound message split

**cnosuke:**
- Created detailed individual records
- Added connection_events and message_analytics tables
- More metadata per record

---

## Conclusions

### Winner: codemode-sqlite-mcp

**Performance Advantages:**
1. **2x faster overall execution**
2. **4x fewer tokens consumed** (significant cost savings)
3. **More efficient SQL** using WITH RECURSIVE for bulk operations
4. **Correct task interpretation** - created requested schema without errors

### cnosuke/mcp-sqlite Strengths

1. **More specialized tools** (create_table, write_query, read_query)
2. **Richer schema features** (computed columns, more constraints)
3. **Additional analytics tables** for extended monitoring
4. **Detailed error handling** in responses

### Recommendations

| Use Case | Recommended Server |
|----------|-------------------|
| **High-volume operations** | codemode-sqlite-mcp |
| **Cost-sensitive workloads** | codemode-sqlite-mcp |
| **Complex schema features** | cnosuke/mcp-sqlite |
| **General-purpose use** | codemode-sqlite-mcp |

---

## Benchmark Configuration

```json
{
  "servers": [
    {
      "name": "codemode-sqlite-mcp (Go)",
      "command": "codemode-sqlite-mcp",
      "args": ["--mode=stdio", "--db=/path/to/go_ws_codemode.db"]
    },
    {
      "name": "cnosuke/mcp-sqlite (Go)",
      "command": "mcp-sqlite",
      "args": ["server", "-c", "/path/to/cnosuke-go-ws-config.yml"]
    }
  ]
}
```

**CLI Flags Used:**
- `--sequential` - Run servers one at a time
- `--delay=3000` - 3 second delay between API calls

---

## Files Generated

- `go_ws_codemode.db` - codemode database (8 tables, 13,842 records)
- `go_ws_cnosuke.db` - cnosuke database (10+ tables, 11,095 records)
- `config_go_benchmark.json` - Server configuration
- `cnosuke-go-ws-config.yml` - cnosuke server config
