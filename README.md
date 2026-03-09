# ESSTS — Elasticsearch Search Service

ระบบ Search Service สำหรับค้นหาข้อมูลสินค้า สาขา และความสนใจ โดยใช้ **Elasticsearch** เป็น Search Engine หลัก พร้อม **RabbitMQ** สำหรับ Event-Driven sync ข้อมูลจาก **MySQL** ไปยัง Elasticsearch แบบ Real-time

---

## Tech Stack

| ชั้น | เทคโนโลยี |
|---|---|
| Language | Go 1.24 |
| Web Framework | Gin |
| Database | MySQL (GORM) |
| Search Engine | Elasticsearch 8.15 |
| Message Broker | RabbitMQ 3.13 |
| Containerization | Docker / Docker Compose |

---

## Architecture

```
REST API (Gin :8080)
     │
     ├── MySQL  ─── CRUD (branches, products, interests, product-options)
     │                └── Publish event → RabbitMQ (topic exchange)
     │
     └── Elasticsearch ─── Search endpoint
                 ▲
                 │  consume & index
            Worker (RabbitMQ consumer)
```

---

## Project Structure

```
ESSTS/
├── cmd/
│   ├── api/           # REST API server (port 8080)
│   ├── worker/        # RabbitMQ consumer → sync data to Elasticsearch
│   └── bulk_index/    # One-time bulk import from MySQL → Elasticsearch
├── internal/
│   ├── config/        # Environment config
│   ├── database/      # MySQL connection (GORM)
│   ├── elastic/       # Elasticsearch client & index management
│   ├── events/        # Domain events & RabbitMQ producer
│   ├── handlers/      # HTTP handlers (Gin)
│   ├── models/        # GORM models
│   ├── mq/            # RabbitMQ producer & consumer
│   ├── repository/    # Database repositories
│   └── service/       # Business logic
└── pkg/
    └── utils/         # Shared utilities
```

---

## Getting Started

### 1. Clone Repository

```bash
git clone https://github.com/kunaaa123/Elasticsearch.git
cd Elasticsearch
```

### 2. Start Infrastructure (Docker)

```bash
docker-compose up -d
```

Services ที่จะรัน:
- **Elasticsearch** → `http://localhost:9201`
- **Kibana** → `http://localhost:5601`
- **RabbitMQ** → `localhost:5673` | Management UI → `http://localhost:15673`

### 3. ตั้งค่า Environment

สร้างไฟล์ `.env` ที่ root ของโปรเจก:

```env
# MySQL
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASS=root
MYSQL_DB=TESTES

# RabbitMQ
MQ_URL=amqp://guest:guest@localhost:5673/
MQ_EXCHANGE=domain.events
MQ_EX_TYPE=topic
MQ_ROUTING_KEY=domain.events
MQ_QUEUE=domain.events.queue

# Elasticsearch
ES_URL=http://localhost:9201
ES_BRANCH_INDEX=branches
ES_PRODUCT_INDEX=products
ES_INTEREST_INDEX=interests
```

### 4. รัน Services

**API Server**
```bash
go run ./cmd/api
```

**Worker** (sync events จาก RabbitMQ → Elasticsearch)
```bash
go run ./cmd/worker
```

**Bulk Index** (import ข้อมูลทั้งหมดจาก MySQL → Elasticsearch ครั้งแรก)
```bash
go run ./cmd/bulk_index
```

---

## API Endpoints

### Branches
| Method | Path | Description |
|---|---|---|
| PUT | `/branches/:id` | Update branch |
| DELETE | `/branches/:id` | Delete branch |

### Products
| Method | Path | Description |
|---|---|---|
| PUT | `/products/:id` | Update product |
| DELETE | `/products/:id` | Delete product |

### Interests
| Method | Path | Description |
|---|---|---|
| PUT | `/interests/:id` | Update interest |
| DELETE | `/interests/:id` | Delete interest |

### Product Options
| Method | Path | Description |
|---|---|---|
| PUT | `/product-options/:id` | Update product option |
| DELETE | `/product-options/:id` | Delete product option |

### Search
| Method | Path | Description |
|---|---|---|
| GET | `/search/products?q={keyword}` | Search products by keyword (name EN/TH) |

**ตัวอย่าง:**
```bash
curl "http://localhost:8080/search/products?q=coffee"
```

---

## Event Flow

เมื่อมีการ Update/Delete ข้อมูลผ่าน API:

1. API handler เรียก Service layer → บันทึกลง MySQL
2. Service publish **Domain Event** ไปยัง RabbitMQ (topic exchange: `domain.events`)
3. **Worker** consume event → อัปเดต / ลบ document ใน Elasticsearch

---

## Dependencies

```
github.com/gin-gonic/gin
github.com/rabbitmq/amqp091-go
gorm.io/gorm
gorm.io/driver/mysql
github.com/elastic/go-elasticsearch/v8
github.com/joho/godotenv
```
