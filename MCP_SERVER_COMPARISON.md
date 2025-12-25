# MCP SQLite Server Comparison Results

**Date:** December 25, 2025
**Database:** Chinook (Music Store) - 11 tables, ~1MB
**Query:** Complex multi-step analysis (top artists, genre popularity by country, top customers, business insights)

---

## Servers Tested

| Server | Language | Tools Available |
|--------|----------|-----------------|
| codemode-sqlite-mcp | Go | 8 |
| cnosuke/mcp-sqlite | Go | 5 |
| mcp-server-sqlite | Python | 6 |

---

## Performance Comparison Summary

| Server | Time | Total Tokens | API Calls | Tool Calls |
|--------|------|--------------|-----------|------------|
| **cnosuke/mcp-sqlite (Go)** | 1m 3.3s | 39,692 | 14 | 13 |
| **codemode-sqlite-mcp (Go)** | 1m 4.5s | 56,152 | 12 | 11 |
| **mcp-server-sqlite (Python)** | 2m 26.2s | 462,689 | 32 | 31 |

### Token Breakdown

| Server | Input Tokens | Output Tokens | Total |
|--------|--------------|---------------|-------|
| cnosuke/mcp-sqlite | 36,903 | 2,789 | 39,692 |
| codemode-sqlite-mcp | 53,357 | 2,795 | 56,152 |
| mcp-server-sqlite | 455,711 | 6,978 | 462,689 |

---

## Tool Call Paths

### cnosuke/mcp-sqlite (Go) - 13 tool calls

```
1. list_tables               (2ms)    # Get all tables
2. describe_table            (0s)     # Schema exploration
3. describe_table            (0s)
4. describe_table            (0s)
5. describe_table            (0s)
6. describe_table            (1ms)
7. describe_table            (1ms)    # 6 tables described
8. read_query                (6ms)    # Top artists by revenue
9. read_query                (0s)     # Genre by country (CTE)
10. read_query               (7ms)    # Genre by country results
11. read_query               (1ms)    # Top customers
12. read_query               (1ms)    # Country performance
13. read_query               (2ms)    # Genre sales analysis
```

**SQL Queries Executed:**
1. Top 5 artists by revenue (JOIN Artist, Album, Track, InvoiceLine)
2. Genre revenue by country using CTE
3. Most popular genre per country
4. Top spending customers
5. Country performance metrics
6. Genre sales analysis

### codemode-sqlite-mcp (Go) - 11 tool calls

```
1. db_info                   (7ms)    # Database metadata first
2. list_tables               (0s)     # Get all tables
3. get_table_schema          (0s)     # Schema exploration
4. get_table_schema          (0s)
5. get_table_schema          (0s)
6. get_table_schema          (1ms)    # 4 key tables described
7. query                     (8ms)    # Top artists + sales count
8. query                     (7ms)    # Genre by country
9. query                     (7ms)    # Top customers with details
10. query                    (1ms)    # Country performance
11. query                    (1ms)    # Monthly revenue trends
```

**SQL Queries Executed:**
1. Top artists with revenue, sales count, and tracks sold
2. Genre popularity by country with revenue
3. Top customers with location and purchase history
4. Country-level performance metrics
5. Monthly revenue trends analysis

### mcp-server-sqlite (Python) - 31 tool calls

```
1. list_tables               (7ms)
2. describe_table            (3ms)
3. describe_table            (3ms)
4. describe_table            (4ms)
5. describe_table            (4ms)
6. read_query                (12ms)   # Top artists
7. append_insight            (3ms)
8-27. read_query             (0s each) # 20 individual queries
28. read_query               (0s)
29. append_insight           (0s)
30. append_insight           (0s)
31. append_insight           (0s)
```

**Notable:** Made 22 separate SQL queries vs 5-6 for Go servers, including many retry attempts for complex CTEs.

---

## Key Differences

| Aspect | cnosuke | codemode | Python |
|--------|---------|----------|--------|
| **Schema Discovery** | 6 `describe_table` | 4 `get_table_schema` | 4 `describe_table` |
| **DB Metadata** | None | `db_info` first | None |
| **Query Tool Name** | `read_query` | `query` | `read_query` |
| **Insight Tool** | None | None | `append_insight` |
| **Query Strategy** | 6 queries | 5 queries | 22 queries |
| **CTE Support** | Good | Good | Struggled (retries) |

---

## Analysis Results (All Servers Agreed)

### Top 5 Artists by Revenue
| Rank | Artist | Revenue |
|------|--------|---------|
| 1 | Iron Maiden | $138.60 |
| 2 | U2 | $105.93 |
| 3 | Metallica | $90.09 |
| 4 | Led Zeppelin | $86.13 |
| 5 | Lost | $81.59 |

### Top 5 Customers by Spending
| Rank | Customer | Country | Total Spent |
|------|----------|---------|-------------|
| 1 | Helena Holý | Czech Republic | $49.62 |
| 2 | Richard Cunningham | USA | $47.62 |
| 3 | Luis Rojas | Chile | $46.62 |
| 4 | Ladislav Kovács | Hungary | $45.62 |
| 5 | Hugh O'Reilly | Ireland | $45.62 |

### Genre Popularity
- **Rock dominates globally** - #1 genre in 14 of 15 major markets
- Notable exception: Sweden prefers Latin music

### Market Performance
| Country | Customers | Revenue | Revenue/Customer |
|---------|-----------|---------|------------------|
| USA | 13 | $523.06 | $40.24 |
| Canada | 8 | $303.96 | $37.99 |
| France | 5 | $195.10 | $39.02 |
| Brazil | 5 | $190.10 | $38.02 |
| Germany | 4 | $156.48 | $39.12 |

---

## Conclusions

1. **Go servers are significantly more efficient** than Python for complex queries
   - 2.5x faster
   - 10x fewer tokens
   - 3x fewer API calls

2. **cnosuke/mcp-sqlite** was most token-efficient (39,692 tokens)

3. **codemode-sqlite-mcp** used fewest tool calls (11) by:
   - Starting with `db_info` for context
   - Describing fewer tables
   - Running more comprehensive queries

4. **mcp-server-sqlite (Python)** struggled with:
   - Complex CTEs (required retries)
   - Made many small queries instead of comprehensive ones
   - Has `append_insight` tool that adds overhead

5. **Response quality was comparable** across all servers - all provided accurate data and actionable business insights

---

## Configuration Files

### config.json
```json
{
  "servers": [
    {
      "name": "codemode-sqlite-mcp (Go)",
      "command": "codemode-sqlite-mcp",
      "args": ["--mode=stdio", "--db=/path/to/chinook.db"]
    },
    {
      "name": "cnosuke/mcp-sqlite (Go)",
      "command": "mcp-sqlite",
      "args": ["server", "-c", "/path/to/cnosuke-config.yml"]
    },
    {
      "name": "mcp-server-sqlite (Python)",
      "command": "uvx",
      "args": ["mcp-server-sqlite", "--db-path", "/path/to/chinook.db"]
    }
  ]
}
```

### cnosuke-config.yml
```yaml
log: ''
debug: false

sqlite:
  path: '/path/to/chinook.db'
```

---

## Installation Commands

```bash
# codemode-sqlite-mcp (Go)
go install github.com/imran31415/codemode-sqlite-mcp@latest

# cnosuke/mcp-sqlite (Go)
go install github.com/cnosuke/mcp-sqlite@latest

# mcp-server-sqlite (Python)
pip install mcp-server-sqlite
# or use: uvx mcp-server-sqlite
```
