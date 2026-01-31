# ms-consultaGeneral

Microservicio reutilizable para consultas multi-flujo con arquitectura hexagonal.

## Requisitos

- Go 1.22+
- Docker Desktop / Engine + Docker Compose v2 (opcional)

## Inicio Rápido

### 1. Preparación
```bash
go mod download
```

### 2. Ejecutar localmente
```bash
make run
# o
APP_PORT=8082 go run ./cmd/server
```

La aplicación carga automáticamente `.env` y escucha en `http://localhost:8082`.

### 3. Compilar
```bash
make build
```

Genera binario en `bin/ms-consultaGeneral`.

## Con Docker

```bash
# Build y run con Docker Compose
make docker-up

# Ver logs
make docker-logs

# Detener
make docker-down

# Limpiar volúmenes
make docker-clean
```

O manualmente:
```bash
docker build -t ms-consultageneral .
docker run --rm -p 8082:8082 -e HTTP_ADDR=:8082 ms-consultageneral
```

## Makefile

```bash
make run              # Ejecutar localmente
make build            # Compilar binario
make test             # Ejecutar tests
make tidy             # Actualizar go.mod
make lint             # Lint (requiere golangci-lint)

make docker-up        # Docker Compose up
make docker-down      # Docker Compose down
make docker-logs      # Ver logs
make docker-clean     # Limpiar volúmenes
```

## Endpoints

- `GET /health` - Health check
- `GET /flows` - Listar flows
- `GET /flows/{flowId}/schema` - Esquema del flow
- `GET /flows/{flowId}/filters` - Filtros disponibles
- `GET /consultas?flowId=...` - Listar consultas (con filtros, paginación)
- `GET /consultas/{id}?flowId=...` - Detalle de consulta
- `GET /consultas/{flowId}/counts` - Conteos por estado
- `GET /consultas/{flowId}/export?format=csv` - Exportar (jobId + storage)

## Configuración

Edita `.env` para cambiar puerto, nivel de log, etc. Variables:
- `HTTP_ADDR` - Dirección de escucha (default: `:8082`)
- `LOG_LEVEL` - Nivel de log (default: `info`)

Más ejemplos en [configs/example.env](configs/example.env) (si existe).
