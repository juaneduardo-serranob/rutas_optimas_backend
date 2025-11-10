# Servicio de Rutas Óptimas

Este servicio calcula la ruta más corta entre la base de grúas disponible más cercana y la ubicación de un siniestro en Lima, utilizando el algoritmo de Dijkstra implementado en Go.

## Requisitos

- Go 1.22 o superior (para compilar y ejecutar el servicio).

> Nota: El requerimiento inicial menciona usar Node con Hapi. En esta propuesta se priorizó la implementación solicitada en Go. Si se requiere exponer el servicio mediante Hapi, puede consumirse este ejecutable a través de un cliente HTTP o reescribir el adaptador de transporte en Node manteniendo esta lógica de negocio.

## Ejecución

```bash
go run ./cmd/server
```

Esto inicia el servicio en `http://localhost:8080`.

## Endpoint

- **POST** `/optimal-route`

### Cuerpo de la solicitud

```json
{
  "accidentLocation": "San Isidro",
  "depots": ["Miraflores", "Ate"],
  "graph": {
    "Miraflores": { "San Isidro": 7, "Barranco": 3 },
    "San Isidro": { "Miraflores": 7, "Lince": 4 },
    "Barranco": { "Miraflores": 3, "Surco": 5 },
    "Lince": { "San Isidro": 4, "Surco": 6 },
    "Surco": { "Barranco": 5, "Lince": 6, "Ate": 10 },
    "Ate": { "Surco": 10 }
  }
}
```

### Respuesta exitosa

```json
{
  "fromDepot": "Miraflores",
  "to": "San Isidro",
  "path": ["Miraflores", "San Isidro"],
  "distance": 7
}
```

### Posibles errores controlados

- `400 Bad Request`: datos incompletos o inválidos.
- `404 Not Found`: la ubicación del accidente no es alcanzable desde los depósitos proporcionados.

## Pruebas

```bash
go test ./...
```

Las pruebas unitarias cubren los casos exitosos y los principales escenarios de error (nodos inexistentes, rutas no alcanzables).

