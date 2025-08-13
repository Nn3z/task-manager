# Task Manager

Proyecto simple de gestión de tareas (Task Manager) construido con Go, Fiber y PostgreSQL.

---

## Tecnologías usadas

<p align="center">
  <img src="https://cdn.jsdelivr.net/gh/devicons/devicon/icons/go/go-original.svg" alt="Go" width="50" height="50" />
  <img src="https://raw.githubusercontent.com/gofiber/website/main/public/fiber-logo.svg" alt="Fiber" width="50" height="50" />
  <img src="https://cdn.jsdelivr.net/gh/devicons/devicon/icons/postgresql/postgresql-original.svg" alt="PostgreSQL" width="50" height="50" />
</p>

---

## Instalación y uso

1. Clona el repositorio:
    ```bash
    git clone https://github.com/Nn3z/task-manager.git
    cd task-manager
    ```

2. Instala las dependencias con Go Modules:
    ```bash
    go mod tidy
    ```

3. Configura la base de datos PostgreSQL con la siguiente tabla:
    ```sql
    CREATE TABLE task (
      id VARCHAR(16) NOT NULL PRIMARY KEY,
      title VARCHAR(55) NOT NULL,
      priority TEXT NOT NULL CHECK (priority IN ('urgente', 'medio', 'ligero')),
      state BOOLEAN NOT NULL
    );
    ```

4. Crea un archivo `.env` en la raíz con tus variables de entorno, por ejemplo:

    ```
    PORT=8080
    DB_URL=postgres://user:password@localhost:5432/dbname?sslmode=disable
    ```

5. Corre el servidor:
    ```bash
    go run main.go
    ```
    O si tienes configurado el módulo principal, también:
    ```bash
    go run .
    ```

---

## Configuración

- **Puerto:** Puedes definir el puerto en el archivo `.env` con la variable `PORT`. Si no, usará el puerto por defecto (configurado en el código).

- **Base de datos:** Modifica la conexión en la variable `DB_URL` para apuntar a tu instancia de PostgreSQL.

---

## Endpoints principales

- `GET /all` - Listar todas las tareas
- `GET /complete` - listar todas las tareas completadas
- `GET /incomplete` - listar todas las tareas incompletas
- `POST /add` - agregar una tarea
- `PUT /complete/:id` - completa una tarea


