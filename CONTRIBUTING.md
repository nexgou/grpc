> **[English](#contributing-to-nexgou)** | **[Español](#contribuir-a-nexgou)**

---

# Contributing to Nexgou

Thank you for your interest in contributing to Nexgou. Contributions of all kinds are welcome — bug fixes, new features, documentation improvements, and sample applications.

> Nexgou is under active development. The API is not yet stable, so please open an issue first before starting any significant work.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Running Tests](#running-tests)
- [Commit Conventions](#commit-conventions)
- [Submitting a Pull Request](#submitting-a-pull-request)
- [Acceptance Criteria](#acceptance-criteria)

---

## Prerequisites

| Tool | Minimum version |
|------|----------------|
| Go | 1.21 |
| Git | 2.34 |
| protoc | 3.x (only for generating .pb.go files) |

---

## Project Structure

```
.
├── nexgou.go              # Public API — re-exports from src/
├── src/                   # Internal packages
│   ├── app/               # App bootstrap (CreateApp, Listen, ListenGRPC)
│   ├── common/            # Shared types (Context, Route, exceptions, …)
│   ├── core/              # IoC container + Module system
│   ├── router/            # HTTP router
│   ├── middleware/        # Built-in middleware (CORS, rate limit, …)
│   ├── guard/             # Guard execution pipeline
│   ├── interceptor/       # Interceptor pipeline
│   ├── filter/            # Exception filters
│   ├── pipe/              # Pipes (ParseInt, ParseUUID, …)
│   ├── config/            # ConfigService
│   ├── logger/            # LoggerService
│   ├── websocket/         # WebSocket support
│   ├── sse/               # Server-Sent Events support
│   └── grpc/              # gRPC support
├── test/                  # All tests (mirrors src/ structure)
├── samples/               # Runnable example applications
│   ├── api/               # REST + WebSocket + SSE sample
│   ├── chat/              # WebSocket chat sample
│   ├── sse/               # SSE metrics sample
│   └── grpc/              # gRPC greeter sample
└── docs/                  # Extended documentation
```

---

## Getting Started

### 1. Fork and clone

```bash
git clone https://github.com/<your-username>/server.git
cd server
```

### 2. Install git hooks

**Linux / macOS:**
```bash
./scripts/install-hooks.sh
```

**Windows (PowerShell):**
```powershell
./scripts/install-hooks.ps1
```

### 3. Install dependencies

```bash
go mod download
```

### 4. Verify everything is working

```bash
go build ./...
go test ./test/...
```

---

## Development Workflow

1. **Open an issue** — describe the bug or feature you want to work on.
2. **Create a branch** from `main`:
   ```bash
   git checkout -b feat/my-feature
   ```
3. **Make your changes** and add tests in `test/<package>/`.
4. **Run the full suite** locally.
5. **Commit** following the [Commit Conventions](#commit-conventions).
6. **Open a Pull Request** against `main`.

---

## Running Tests

```bash
go test ./test/...
go test -race ./test/...
go test -race -coverprofile=coverage.out -covermode=atomic ./test/...
go tool cover -html=coverage.out
```

> **Coverage threshold:** CI enforces a minimum of **80%** total coverage.

---

## Commit Conventions

This project uses [Conventional Commits](https://www.conventionalcommits.org/).

### Format

```
<type>(<scope>): <short description>
```

### Examples

```
feat(grpc): add server-streaming RPC support
fix(grpc): handle concurrent Stop/ForceStop
docs(grpc): add TLS configuration example
test(grpc): add Dial error test
feat!: rename ListenGRPC to StartGRPC
```

---

## Submitting a Pull Request

1. Ensure CI is green before requesting review.
2. Fill in the pull request template.
3. One feature or bug fix per PR.
4. Update `README.md` if the public API changes.

---

## Acceptance Criteria

- [ ] `go build ./...` passes
- [ ] `go vet ./...` passes
- [ ] `golangci-lint run` passes
- [ ] `go test -race ./test/...` passes
- [ ] Total coverage does not drop below **80%**
- [ ] Commit messages follow Conventional Commits
- [ ] Public API changes are reflected in `README.md`

---

---

# Contribuir a Nexgou

Gracias por tu interés en contribuir a Nexgou. Son bienvenidas contribuciones de todo tipo — corrección de bugs, nuevas funcionalidades, mejoras de documentación y aplicaciones de ejemplo.

---

## Tabla de contenidos

- [Requisitos previos](#requisitos-previos)
- [Estructura del proyecto](#estructura-del-proyecto)
- [Primeros pasos](#primeros-pasos)
- [Flujo de desarrollo](#flujo-de-desarrollo)
- [Ejecutar los tests](#ejecutar-los-tests)
- [Convenciones de commits](#convenciones-de-commits)
- [Enviar un Pull Request](#enviar-un-pull-request)
- [Criterios de aceptación](#criterios-de-aceptación)

---

## Requisitos previos

| Herramienta | Versión mínima |
|-------------|---------------|
| Go | 1.21 |
| Git | 2.34 |
| protoc | 3.x (solo para generar archivos .pb.go) |

---

## Primeros pasos

### 1. Fork y clona el repositorio

```bash
git clone https://github.com/<tu-usuario>/server.git
cd server
```

### 2. Instala las dependencias

```bash
go mod download
```

### 3. Verifica que todo funciona

```bash
go build ./...
go test ./test/...
```

---

## Flujo de desarrollo

1. **Abre un issue** — describe el bug o feature en el que quieres trabajar.
2. **Crea una rama** desde `main`.
3. **Realiza tus cambios** y añade tests en `test/<paquete>/`.
4. **Ejecuta la suite completa** localmente.
5. **Confirma los cambios** siguiendo las convenciones.
6. **Abre un Pull Request** contra `main`.

---

## Convenciones de commits

```
<tipo>(<alcance>): <descripción corta>
```

### Ejemplos

```
feat(grpc): añadir soporte para RPCs server-streaming
fix(grpc): manejar Stop/ForceStop concurrentes
docs(grpc): añadir ejemplo de configuración TLS
test(grpc): añadir test de error en Dial
feat!: renombrar ListenGRPC a StartGRPC
```

---

## Criterios de aceptación

- [ ] `go build ./...` pasa
- [ ] `go vet ./...` pasa
- [ ] `golangci-lint run` pasa
- [ ] `go test -race ./test/...` pasa
- [ ] La cobertura total no cae por debajo del **80%**
- [ ] Los mensajes de commit siguen Conventional Commits
- [ ] Los cambios en la API pública se reflejan en `README.md`
