# NetworkAI

A full-stack social app for sharing images and videos, with AI image generation and a networking assistant.

## Features

- Sign up and sign in with JWT authentication
- Publish, search, and delete image and video posts
- Generate or edit images with OpenAI, then publish them
- Ask an AI assistant that searches community posts to answer

## Tech stack

| Part | Technologies |
|---|---|
| Backend (`networkai/`) | Go, gorilla/mux, JWT, Elasticsearch, Google Cloud Storage |
| Frontend (`networkai-web/`) | Next.js, React, TypeScript, Tailwind CSS, OpenAI API |
| Deployment | Google App Engine flexible environment (backend) |

## Project structure

```text
.
├── networkai/          # Go backend
│   ├── backend/        # Elasticsearch and Cloud Storage clients
│   ├── conf/           # Configuration
│   ├── handler/        # HTTP routes and handlers
│   ├── model/          # Data models
│   └── service/        # Business logic
└── networkai-web/      # Next.js frontend
    └── src/
        ├── app/        # Pages and API routes
        ├── components/ # UI components
        └── lib/        # API client and server-side AI logic
```

## Run locally

You need Go, Node.js, an Elasticsearch 7 instance, a Google Cloud Storage bucket with Google Cloud credentials, and an OpenAI API key.

### Backend

Copy `networkai/conf/deploy.example.yml` to `networkai/conf/deploy.yml` and fill in your values. Then run:

```bash
cd networkai
go run .
```

The backend listens on port 8080.

### Frontend

Copy `networkai-web/.env.example` to `networkai-web/.env.local` and fill in your values. Then run:

```bash
cd networkai-web
npm install
npm run dev
```

Open <http://localhost:3000>.

## API

| Method | Path | Description | Auth |
|---|---|---|---|
| POST | `/users` | Create an account | No |
| POST | `/auth/login` | Sign in and get a token | No |
| POST | `/posts` | Publish a post | Yes |
| GET | `/posts/search` | Search by `user` or `keywords` | Yes |
| DELETE | `/posts/{id}` | Delete your own post | Yes |
