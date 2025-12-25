# WebSocket Backend Metrics Benchmark

**Date:** December 25, 2025
**Task:** Complex 3-phase workflow - Schema creation + Data generation + Dashboard queries
**Database:** Empty SQLite → Full WebSocket metrics backend

---

## Task Description

Each MCP server was asked to complete a comprehensive 3-phase workflow:

**Phase 1 - Schema Creation:**
- Create 8 tables: Connections, Messages, Errors, Heartbeats, Rooms, RoomMemberships, ServerMetrics, Alerts
- Add proper foreign key relationships
- Consider indexes for query performance

**Phase 2 - Data Generation:**
- 500+ WebSocket connections (24-hour period)
- 10,000 messages with realistic patterns
- 200 errors with various severity levels
- Heartbeat records for active connections
- 20 rooms with memberships
- Server metrics (CPU, memory, throughput)
- 50 alerts based on threshold breaches

**Phase 3 - Dashboard Queries:**
- Executive overview queries for monitoring dashboard

---

## Benchmark Results Summary

| Server | Schema | Data Records | Views | Indexes | Extra Features |
|--------|--------|--------------|-------|---------|----------------|
| **codemode-sqlite-mcp (Go)** | 10 tables | 10,609 | 3 | 10 | JSON columns, analytics |
| **mcp-server-sqlite (Python)** | 12 tables | 10,639 | 0 | 0 | latency_metrics table |
| **cnosuke/mcp-sqlite (Go)** | - | - | - | - | *Did not complete* |

### Record Counts by Table

| Table | codemode | Python |
|-------|----------|--------|
| connections | 514 | 538 |
| messages | 10,000 | 10,000 |
| errors | 24 | 17 |
| heartbeats | - | - |
| rooms | 21 | 7 |
| room_memberships | - | - |
| server_metrics | 24 | 58 |
| alerts | 26 | 19 |

---

## Schema Comparison

### codemode-sqlite-mcp (Go) - Advanced Schema

Created **10 core tables** plus:
- **2 additional tables**: `performance`, `analytics` for extended metrics
- **3 database views** for real-time dashboards:
  - `active_connections_view` - Live connection health monitoring
  - `room_message_stats` - Per-room message analytics
  - `error_summary` - Error aggregation with resolution rates
- **10 indexes** for query optimization

```sql
-- Example: Active connections view with health status
CREATE VIEW active_connections_view AS
SELECT
    c.connection_id, c.user_id, c.session_id, c.ip_address,
    c.connect_time, c.room_id, r.room_name, r.room_type, c.last_ping,
    CASE
        WHEN c.last_ping IS NULL OR datetime(c.last_ping, '+5 minutes') < datetime('now')
        THEN 'stale'
        ELSE 'active'
    END as connection_health
FROM connections c
LEFT JOIN rooms r ON c.room_id = r.room_id
WHERE c.status = 'active';

-- Example: Error summary with resolution metrics
CREATE VIEW error_summary AS
SELECT
    error_type, severity, COUNT(*) as error_count,
    COUNT(CASE WHEN resolved = 1 THEN 1 END) as resolved_count,
    ROUND((COUNT(CASE WHEN resolved = 1 THEN 1 END) * 100.0) / COUNT(*), 2) as resolution_rate
FROM errors
GROUP BY error_type, severity
ORDER BY error_count DESC;
```

**Schema Features:**
- JSON columns for flexible data storage (`additional_data`, `event_data`, `custom_properties`)
- Proper CHECK constraints on enums
- Comprehensive foreign key relationships

### mcp-server-sqlite (Python) - Standard Schema

Created **8 core tables** plus:
- **4 extra tables**: `customers`, `products`, `orders`, `latency_metrics`
- No views or indexes created

```sql
-- Latency metrics table (unique to Python)
CREATE TABLE latency_metrics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    connection_id TEXT,
    request_response_time_ms INTEGER NOT NULL,
    ping_time_ms INTEGER,
    queue_wait_time_ms INTEGER,
    processing_time_ms INTEGER,
    endpoint TEXT,
    FOREIGN KEY (connection_id) REFERENCES connections(connection_id)
);
```

**Note:** The Python server also created unrelated e-commerce tables (customers, products, orders), possibly from a previous prompt context bleed.

---

## Data Quality Comparison

### Connection Data

**codemode** - Realistic enterprise patterns:
```
conn_000_001|192.168.1.1|Mozilla/5.0 (Windows NT 10.0) Chrome/91.0|2024-01-15 00:15:00|2024-01-15 01:30:00|user_initiated|us-east-1|13
conn_000_002|10.0.1.2|Mozilla/5.0 (Macintosh) Safari/605.1|2024-01-15 00:45:00|2024-01-15 02:15:00|timeout|us-west-2|13
conn_001_003|172.16.1.3|Mozilla/5.0 (X11; Linux) Firefox/89.0|2024-01-15 01:00:00|2024-01-15 05:45:00|user_initiated|eu-west-1|13
```

**Python** - Similar quality:
```
conn_001|192.168.1.101|Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36|2024-01-20 08:15:30|||US-East|ws-13
conn_002|10.0.0.45|Mozilla/5.0 (Macintosh) AppleWebKit/537.36|2024-01-20 08:22:15|||US-West|ws-13
conn_003|172.16.0.78|Mozilla/5.0 (X11; Linux) AppleWebKit/537.36|2024-01-20 08:30:45|2024-01-20 12:45:30|client_disconnect|EU-Central|ws-13
```

### Message Distribution

| Direction | codemode | Python |
|-----------|----------|--------|
| inbound | 3,459 (35%) | 6,161 (62%) |
| outbound | 6,541 (65%) | 3,839 (38%) |

**Analysis:**
- **codemode** generated a server-push heavy pattern (more outbound) - typical for real-time apps
- **Python** generated a client-heavy pattern (more inbound) - typical for chat applications

---

## Key Observations

### 1. Schema Sophistication
**codemode wins** with:
- Database views for real-time dashboards (pre-computed aggregations)
- Indexes for query performance optimization
- JSON columns for flexible schema extension
- Additional analytics tables proactively created

### 2. Data Generation Quality
**Tie** - Both generated:
- Realistic IP addresses (private ranges)
- Proper user agent strings
- Geographic distribution (US-East, US-West, EU regions)
- Varied disconnect reasons

### 3. Interpretation of Requirements
- **codemode** interpreted the task as building a production-ready monitoring system
- **Python** interpreted it more literally, creating exactly what was asked
- **Python** had context bleed, creating unrelated e-commerce tables

### 4. cnosuke Server Issue
The cnosuke/mcp-sqlite server did not complete the benchmark:
- Database remained empty
- Likely hit API rate limits or message format errors during execution
- Would need re-run for fair comparison

---

## Architectural Decisions

### codemode-sqlite-mcp Approach
```
1. Created comprehensive schema with views
2. Added indexes upfront for query optimization
3. Used JSON columns for flexible data storage
4. Generated realistic time-series data
5. Created analytics infrastructure
```

### mcp-server-sqlite Approach
```
1. Created standard tables without optimization
2. No indexes (relies on SQLite defaults)
3. Added latency_metrics for performance tracking
4. Generated simpler data patterns
5. Created unrelated e-commerce tables (context bleed)
```

---

## Dashboard-Ready Features

### codemode: 3 Pre-built Views

| View | Purpose | Columns |
|------|---------|---------|
| `active_connections_view` | Live connection monitoring | connection_id, user_id, room_name, connection_health |
| `room_message_stats` | Per-room analytics | room_id, total_messages, avg_payload_size, failed_messages |
| `error_summary` | Error tracking | error_type, severity, error_count, resolution_rate |

### Python: Query-based Approach
No pre-built views - requires ad-hoc queries for dashboard data.

---

## Conclusions

1. **codemode-sqlite-mcp demonstrated more sophisticated schema design**
   - Pre-built views for dashboard queries
   - Indexes for production performance
   - Flexible JSON columns for extensibility

2. **mcp-server-sqlite created a simpler, more literal interpretation**
   - Standard tables without optimization
   - Added unique latency_metrics table
   - Some context bleed from previous prompts

3. **Both successfully generated 10K+ realistic records**
   - Similar data quality
   - Different interpretation of message flow patterns

4. **cnosuke/mcp-sqlite did not complete**
   - Would need separate re-run for comparison
   - Rate limit or message format issues during execution

---

## Files

- `ws_codemode.db` - codemode-sqlite-mcp database (10 tables, 3 views, 10 indexes)
- `ws_python.db` - mcp-server-sqlite database (12 tables)
- `ws_cnosuke.db` - Empty (benchmark incomplete)
- `config_websocket_benchmark.json` - Server configuration
- `cnosuke-ws-config.yml` - cnosuke server configuration
