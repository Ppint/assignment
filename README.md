# Multi-language Linter

## Prerequisites

- Node.js 20.9 or later
- pnpm 12.25.1
- Go 1.26.0
- Docker Compose
- Make

Install the project dependencies:

```sh
corepack enable
corepack prepare pnpm@12.25.1 --activate

cd frontend
pnpm install

cd ../backend
go mod download
```

## Overview

a web app where a user pastes a code snippet, selects the language, and the AI identifies logic errors. With typescript, python and go supported

![Example Page](./docs/example.png)

## Environment variables

Copy both .env.example and set the value as followed

`backend/.env`:

| Name | What to set |
| --- | --- |
| `OPENAI_API_KEY` | Your provider API key. |
| `OPENAI_MODEL` | An [OpenAI-compatible model](https://console.groq.com/docs/models), such as `openai/gpt-oss-20b`. |
| `OPENAI_BASE_URL` | OpenAI-compatible endpoint - `https://api.groq.com/openai/v1`. |
| `REDIS_URL` | `redis://redis:6379/0` for compose. `redis://localhost:6379` for local dev. |

`frontend/.env`:

| Name | What to set |
| --- | --- |
| `BACKEND_URL` | `http://api:8080` for compose. `http://localhost:8080` for local dev. |

## Docker Compose

After creating both `.env` start the app using

```sh
docker compose up -d
```

Open [http://localhost:3000](http://localhost:3000).

## Run locally

Start redis container

```sh
docker compose up -d redis
```

Run the backend and frontend on separate terminal.

```sh
cd backend
make run
```

```sh
cd frontend
pnpm dev
```

Open [http://localhost:3000](http://localhost:3000) for web app.

## Backend flow

The handler validates the HTTP request and passes it to the service. The service check if or cache HIT before sending request to AI client; the cache is implemented using Redis.

```mermaid
flowchart LR
    H[Handler] --> S[Service]
    S --> R[Cache HIT]
    R --> D[(Redis)]
    S --> A[AI client]
```

## Backend Architecture
Written in Golang

Framework - Gin
Caching - Redis


## Backend API documentation

The backend API is documented with generated Swagger/OpenAPI at [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

## Frontend Architecture
Written in React

Framework - Nextjs
State Management - Zustand
Server-state Management - Tanstack Query
Validation - Zod
Base Design System - Shadcn
Testing - Vitest
