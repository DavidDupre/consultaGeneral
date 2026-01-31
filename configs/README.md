# Configuración de ms-consultaGeneral

Copia `example.env` a `.env` en la raíz del proyecto:
```bash
cp configs/example.env .env
```

Variables disponibles:
- `APP_NAME` - Nombre de la app (default: `ms-consultaGeneral`)
- `APP_PORT` - Puerto en Docker Compose (default: `8081`)
- `HTTP_ADDR` - Dirección de escucha (default: `:8081`)
- `LOG_LEVEL` - Nivel de log: `debug`, `info`, `warn`, `error` (default: `info`)
