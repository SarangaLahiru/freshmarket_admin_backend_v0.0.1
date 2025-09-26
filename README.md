## FreshMarket Admin Backend

Go (Gin + GORM + MySQL) backend for FreshMarket admin.

### Requirements
- Go 1.22+
- MySQL 8+
- Docker (optional)

### Environment
Create a `.env` in the project root or set env vars:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=grocery_store
```

Create database (first time):
```sql
CREATE DATABASE grocery_store CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### Run locally
```bash
make tidy
make run
```

Server listens on `:8080` by default.

### Common tasks
```bash
make build      # compile
make vet        # static analysis
make test       # run tests (if present)
```

### Docker
Build image:
```bash
make docker-build
```

Run container (connect to host MySQL on Windows/macOS):
```bash
make docker-run
```

Or with `docker` directly:
```bash
docker build -t freshmarket-admin-backend:latest .
docker run --rm -p 8080:8080 \
  -e PORT=8080 \
  -e DB_HOST=host.docker.internal \
  -e DB_PORT=3306 \
  -e DB_USER=root \
  -e DB_PASSWORD=your_password \
  -e DB_NAME=grocery_store \
  freshmarket-admin-backend:latest
```

### Notes
- Auto-migrations run on startup for entities under `internal/domain/entities`.
- CORS allows localhost frontend ports (`3000`, `3001`, `5173`, `4173`).
- Dashboard endpoints mix real counts with placeholder analytics until order tables exist.

### License
This project is licensed under the MIT License. See `LICENSE`.


