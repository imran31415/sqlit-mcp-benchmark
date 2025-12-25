# MCP SQLite Server Benchmark

A Go CLI tool for benchmarking and comparing multiple MCP (Model Context Protocol) SQLite server implementations.

## Overview

This project provides:
- **Multi-server MCP client** that can query multiple SQLite MCP servers in parallel or sequentially
- **Comprehensive metrics tracking** (tokens, time, tool calls, generated SQL)
- **Benchmark documentation** comparing different MCP server implementations

## MCP Servers Tested

| Server | Language | Repository |
|--------|----------|------------|
| **codemode-sqlite-mcp** | Go | [github.com/codemaestro-dev/codemode-sqlite-mcp](https://github.com/codemaestro-dev/codemode-sqlite-mcp) |
| **cnosuke/mcp-sqlite** | Go | [github.com/cnosuke/mcp-sqlite](https://github.com/cnosuke/mcp-sqlite) |
| **mcp-server-sqlite** | Python | [PyPI: mcp-server-sqlite](https://pypi.org/project/mcp-server-sqlite/) |

## Installation

### Prerequisites

- Go 1.21+
- [Anthropic API key](https://console.anthropic.com/)
- At least one MCP SQLite server installed

### Install MCP Servers

```bash
# codemode-sqlite-mcp (Go)
go install github.com/codemaestro-dev/codemode-sqlite-mcp@latest

# cnosuke/mcp-sqlite (Go)
go install github.com/cnosuke/mcp-sqlite@latest

# mcp-server-sqlite (Python)
pip install mcp-server-sqlite
# or use uvx: uvx mcp-server-sqlite
```

### Build the CLI

```bash
git clone https://github.com/yourusername/mcp-sqlite-benchmark.git
cd mcp-sqlite-benchmark
go build -o mcp-chat .
```

## Usage

### Single Database Mode

```bash
export ANTHROPIC_API_KEY="your-key"
./mcp-chat --db=/path/to/database.db
```

### Multi-Server Mode

Create a `config.json`:

```json
{
  "servers": [
    {
      "name": "codemode-sqlite-mcp",
      "command": "codemode-sqlite-mcp",
      "args": ["--mode=stdio", "--db=/path/to/db1.db"]
    },
    {
      "name": "cnosuke/mcp-sqlite",
      "command": "mcp-sqlite",
      "args": ["server", "-c", "/path/to/config.yml"]
    }
  ]
}
```

Run with multiple servers:

```bash
./mcp-chat --config=config.json
```

### CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--db` | - | Path to SQLite database (single server mode) |
| `--config` | - | Path to multi-server config JSON |
| `--metrics` | true | Show detailed metrics after each query |
| `--sequential` | false | Run servers sequentially instead of parallel |
| `--delay` | 0 | Delay between API calls in ms (rate limiting) |

## Benchmark Results

### Summary

| Benchmark | Winner | Key Finding |
|-----------|--------|-------------|
| [Read Operations](MCP_SERVER_COMPARISON.md) | Go servers | 2-3x faster than Python |
| [Write Operations](ERP_WRITE_BENCHMARK.md) | Python | Faster for schema creation |
| [Complex Workflows](GO_MCP_BENCHMARK.md) | codemode | 2x faster, 4x fewer tokens |

### Detailed Results

#### Go vs Python (Read-Heavy Workloads)

| Server | Time | Tokens | Tool Calls |
|--------|------|--------|------------|
| codemode-sqlite-mcp (Go) | 27.7s | 29,976 | 7 |
| cnosuke/mcp-sqlite (Go) | 29.7s | 35,476 | 7 |
| mcp-server-sqlite (Python) | 1m 2s | 57,929 | 10 |

**Finding:** Go servers are 2-3x faster for read operations.

#### Go vs Python (Write-Heavy Workloads)

| Server | Time | Tokens | Tool Calls |
|--------|------|--------|------------|
| mcp-server-sqlite (Python) | 4m 6s | 361,635 | 34 |
| cnosuke/mcp-sqlite (Go) | 5m 36s | 425,968 | 32 |

**Finding:** Python is faster for write-heavy workloads.

#### Go-Only Comparison (Complex 3-Phase Workflow)

| Server | Time | Tokens | Efficiency |
|--------|------|--------|------------|
| codemode-sqlite-mcp | ~6 min | ~1M | WITH RECURSIVE CTEs |
| cnosuke/mcp-sqlite | ~12 min | ~4M | Granular INSERTs |

**Finding:** codemode is 2x faster and uses 4x fewer tokens due to more efficient SQL generation.

## Benchmark Documentation

- [MCP_SERVER_COMPARISON.md](MCP_SERVER_COMPARISON.md) - Chinook database read benchmark
- [ERP_WRITE_BENCHMARK.md](ERP_WRITE_BENCHMARK.md) - ERP schema creation benchmark
- [WEBSOCKET_BENCHMARK.md](WEBSOCKET_BENCHMARK.md) - WebSocket metrics benchmark (all 3 servers)
- [GO_MCP_BENCHMARK.md](GO_MCP_BENCHMARK.md) - Detailed Go server comparison

## Metrics Tracked

The CLI tracks comprehensive metrics for each query:

- **Total Duration** - End-to-end time
- **API Calls** - Number of Claude API requests
- **Token Usage** - Input, output, and total tokens
- **Tool Call Path** - Sequence of MCP tools invoked with timing
- **Generated Code** - SQL queries extracted from tool inputs

Example output:

```
┌─────────────────────────────────────────────────────────────┐
│                        METRICS                              │
├─────────────────────────────────────────────────────────────┤
│ Total Time:      27.7s                                      │
│ API Calls:       5                                          │
│ Input Tokens:    28,432                                     │
│ Output Tokens:   1,544                                      │
│ Total Tokens:    29,976                                     │
│ Tool Calls:      7                                          │
├─────────────────────────────────────────────────────────────┤
│                    TOOL CALL PATH                           │
├─────────────────────────────────────────────────────────────┤
│ → list_tables               (4ms)                           │
│ → get_table_schema          (2ms)                           │
│ → query                     (8ms)                           │
│ ⇒ query                     (5ms)                           │
└─────────────────────────────────────────────────────────────┘
```

## License

MIT
