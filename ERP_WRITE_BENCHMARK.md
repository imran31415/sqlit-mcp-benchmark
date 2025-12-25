# ERP Database Creation Benchmark (Write Operations)

**Date:** December 25, 2025
**Task:** Create complex ERP schema + insert realistic sample data
**Database:** Empty SQLite → Full ERP system

---

## Task Description

Each MCP server was asked to:
1. Create 9 tables with proper foreign keys: Departments, Employees, Products, Customers, Orders, OrderItems, Suppliers, Inventory, PurchaseOrders
2. Insert realistic sample data:
   - 5 departments
   - 20 employees
   - 50 products
   - 30 customers
   - 100 orders with items
   - 10 suppliers
   - Inventory records

---

## Performance Comparison Summary

| Server | Time | Total Tokens | API Calls | Tool Calls |
|--------|------|--------------|-----------|------------|
| **mcp-server-sqlite (Python)** | 4m 6s | 361,635 | 35 | 34 |
| **cnosuke/mcp-sqlite (Go)** | 5m 36s | 425,968 | 33 | 32 |
| **codemode-sqlite-mcp (Go)** | ~5m* | ~400K* | ~30* | ~28* |

*codemode metrics truncated in output

### Token Breakdown

| Server | Input Tokens | Output Tokens | Total |
|--------|--------------|---------------|-------|
| mcp-server-sqlite (Python) | 346,307 | 15,328 | 361,635 |
| cnosuke/mcp-sqlite (Go) | 399,183 | 26,785 | 425,968 |

---

## Tool Call Paths

### mcp-server-sqlite (Python) - 34 tool calls

```
SCHEMA CREATION (9 calls):
1. create_table              (6ms)    # Departments
2. create_table              (4ms)    # Employees
3. create_table              (5ms)    # Suppliers
4. create_table              (5ms)    # Products
5. create_table              (5ms)    # Customers
6. create_table              (4ms)    # Orders
7. create_table              (4ms)    # OrderItems
8. create_table              (7ms)    # Inventory
9. create_table              (5ms)    # PurchaseOrders

DATA INSERTION (18 calls):
10. write_query              (5ms)    # Departments data
11. write_query              (7ms)    # Employees data
12. write_query              (5ms)    # Suppliers data
13. write_query              (7ms)    # Products data
14. write_query              (6ms)    # Customers data
15. write_query              (6ms)    # Inventory data
16. write_query              (7ms)    # Orders batch 1
17. write_query              (13ms)   # Orders generated
18. write_query              (4ms)    # OrderItems batch 1
19. write_query              (3ms)    # OrderItems batch 2
20. write_query              (5ms)    # OrderItems batch 3
21. write_query              (4ms)    # PurchaseOrders
22-27. write_query           (~5ms)   # Manager updates

VERIFICATION (7 calls):
28. list_tables              (4ms)
29. read_query               (5ms)    # Record counts
30. read_query               (3ms)    # Department check
31. read_query               (7ms)    # Order check
32. read_query               (5ms)    # Product check
33. describe_table           (3ms)
34. append_insight           (5ms)
```

### cnosuke/mcp-sqlite (Go) - 32 tool calls

```
SCHEMA CREATION (9 calls):
1. create_table              (4ms)    # Departments
2. create_table              (1ms)    # Employees
3. create_table              (2ms)    # Suppliers
4. create_table              (2ms)    # Products
5. create_table              (2ms)    # Inventory
6. create_table              (1ms)    # Customers
7. create_table              (3ms)    # Orders
8. create_table              (2ms)    # OrderItems
9. create_table              (2ms)    # PurchaseOrders

DATA INSERTION (17 calls):
10. write_query              (4ms)    # Departments
11. write_query              (3ms)    # Employees
12. write_query              (2ms)    # Suppliers
13. write_query              (4ms)    # Products (50 rows)
14. write_query              (2ms)    # Inventory (50 rows)
15. write_query              (3ms)    # Customers (30 rows)
16. write_query              (2ms)    # Orders batch 1 (20 rows)
17. write_query              (3ms)    # Orders batch 2 (20 rows)
18. write_query              (0ms)    # Orders batch 3 (60 rows)
19-23. write_query           (~3ms)   # OrderItems (5 batches, ~200 rows)
24. write_query              (1ms)    # Update order totals
25. write_query              (5ms)    # PurchaseOrders

VERIFICATION (6 calls):
27. list_tables              (1ms)
28. read_query               (1ms)    # Record counts
29. read_query               (2ms)    # Department summary
30. read_query               (2ms)    # Order samples
31. read_query               (1ms)    # Product inventory
32. read_query               (1ms)    # PurchaseOrder summary
```

---

## Schema Comparison

All three servers created similar schemas with minor variations:

### Common Tables Created
| Table | Python Columns | cnosuke Columns | codemode Columns |
|-------|----------------|-----------------|------------------|
| Departments | 5 | 5 | 5 |
| Employees | 12 | 12 | 12 |
| Suppliers | 9 | 10 | 9 |
| Products | 12 | 12 | 12 |
| Customers | 13 | 13 | 13 |
| Orders | 16 | 15 | 15 |
| OrderItems | 7 | 7 | 7 |
| Inventory | 8 | 7 | 8 |
| PurchaseOrders | 12 | 12 | 12 |

### Data Inserted
| Table | Records |
|-------|---------|
| Departments | 5 |
| Employees | 20 |
| Suppliers | 10 |
| Products | 50 |
| Customers | 30 |
| Orders | 100 |
| OrderItems | 200+ |
| Inventory | 50 |
| PurchaseOrders | 10 |

---

## Key Observations

### 1. Write Performance
- **Python was fastest** for write operations (4m 6s)
- Both Go servers took ~5.5 minutes
- Opposite of read-heavy workloads where Go was faster

### 2. Tool Usage Patterns
- **Python**: Uses dedicated `create_table` and `write_query` tools
- **cnosuke**: Same pattern with `create_table` and `write_query`
- Both use separate tools for DDL vs DML

### 3. Batching Strategy
- **cnosuke** batched OrderItems into 5 chunks (~40 rows each)
- **Python** used fewer but larger INSERT statements
- Both used SQL generation for complex data patterns

### 4. Verification Approaches
- **Python**: Used `append_insight` to document creation
- **cnosuke**: Ran summary queries to verify data
- Both confirmed record counts after insertion

---

## SQL Examples Generated

### Department Creation (cnosuke)
```sql
CREATE TABLE Departments (
    department_id INTEGER PRIMARY KEY AUTOINCREMENT,
    department_name VARCHAR(100) NOT NULL,
    manager_name VARCHAR(100),
    location VARCHAR(100),
    budget DECIMAL(15,2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Bulk Order Insert (Python)
```sql
INSERT INTO Orders (order_number, customer_id, employee_id, ...)
SELECT
    'ORD-2024-' || PRINTF('%03d', ROW_NUMBER() OVER()) as order_number,
    (ROW_NUMBER() OVER() % 30) + 1 as customer_id,
    (ROW_NUMBER() OVER() % 4) + 1 as employee_id,
    ...
FROM (SELECT 1 UNION ALL SELECT 2 ... ) -- generates rows
```

### Order Total Update (cnosuke)
```sql
UPDATE Orders
SET total_amount = (
    SELECT SUM(line_total)
    FROM OrderItems
    WHERE OrderItems.order_id = Orders.order_id
);
```

---

## Conclusions

1. **For write-heavy workloads, Python performed better**
   - Faster completion (4m vs 5.5m)
   - More efficient token usage for data generation

2. **Schema quality was consistent across all servers**
   - All created proper foreign key relationships
   - Similar column definitions and constraints

3. **Different strengths emerged**:
   - **Python**: Better at write operations, data generation
   - **Go servers**: Better at read/query operations (from previous benchmark)

4. **Token usage was high for all** (~360K-426K)
   - Data generation requires verbose INSERT statements
   - Schema exploration adds overhead

5. **Batching strategies varied**
   - cnosuke used more granular batches
   - Python used larger combined statements

---

## Files Created

- `erp_codemode.db` - Created by codemode-sqlite-mcp
- `erp_cnosuke.db` - Created by cnosuke/mcp-sqlite
- `erp_python.db` - Created by mcp-server-sqlite
- `config_erp_benchmark.json` - Configuration file
- `cnosuke-erp-config.yml` - cnosuke server config
