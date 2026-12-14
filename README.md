# Task App (Laravel Go)
APP REST y frontend web basica para Gestion de Tareas.

## Requisitos
- Go 1.27+
- Docker y Docker Compose
- Laravel CLI

## Instalacion rapida
1. `docker compose up -d`
2. Configurar `.env`. Adjusta el DATABASE_URL y los puertos o URL del app
3. `laravel migrate`
4. `laravel dev`

## API Test 
### Crear 
`curl -X POST http://127.0.0.1:8088/api/tasks \
-H "Content-Type:application/json" \
-d '{"title":"Tarea 1: Aprendiendo Laravel Go"}'`

### Listar todas
`curl http://127.0.0.1:8088/api/tasks`

### Ver una Tarea
`curl http://127.0.0.1:8088/api/tasks/1`

### Modificar
`curl -X PUT http://127.0.0.1:8088/api/tasks/1 \
-H "Content-Type:application/json" \
-d '{"completed":true}'`

### Eliminar
`curl -X DELETE http://127.0.0.1:8088/api/tasks/1`

### Testear el api - Crear muchas Tareas 
`for i in $(seq 1 20); do
  curl -s -X POST http://127.0.0.1:8088/api/tasks \
    -H "Content-Type: application/json" \
    -d "{\"title\":\"Tarea #${i}\"}"
  echo ""
done`


## Frontend
La aplicación incluye una interfaz web para gestionar tareas desde el navegador.

### Funcionalidades
- Crear tareas nuevas.
- Visualizar todas las tareas.
- Marcar tareas como completadas.
- Eliminar tareas.
