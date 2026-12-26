# NetworkAI

A full-stack social app for sharing images and videos, with AI image generation and a networking assistant.

## Demo

[![Watch the NetworkAI demo](https://img.youtube.com/vi/Rcn5aT2WoyU/maxresdefault.jpg)](https://youtu.be/Rcn5aT2WoyU)

[Watch the demo on YouTube](https://youtu.be/Rcn5aT2WoyU)

## Features

- **Accounts:** Sign up and sign in. The backend issues a JWT that expires after 24 hours.
- **Posts:** Publish images and videos with captions, and delete your own posts.
- **Search:** Find posts by caption keywords or by exact creator name.
- **AI Studio:** Generate an image from a prompt, or edit a reference image, then publish the result.
- **Networking assistant:** Describe a goal and your interests. The assistant can search community posts before it answers, and it shows the searches it ran.

## Architecture

```mermaid
flowchart TD
    Browser["Browser (React)"]
    Next["Next.js API routes"]
    Go["Go backend"]
    ES[("Elasticsearch")]
    GCS[("Google Cloud Storage")]
    OpenAI["OpenAI API"]

    Browser -->|"Accounts, posts, search"| Go
    Browser -->|"AI requests"| Next
    Next -->|"Check session, search posts"| Go
    Next -->|"Generate images and answers"| OpenAI
    Go -->|"Users and posts"| ES
    Go -->|"Media files"| GCS
```

- The browser calls the Go backend directly for accounts and posts.
- AI requests go through Next.js API routes, so the OpenAI key stays on the server.
- Before calling OpenAI, the API routes check the user's token with the Go backend.
- Elasticsearch stores users and post data. Google Cloud Storage stores the media files.

### How the assistant works

The assistant uses the OpenAI Responses API with one tool, `search_posts`. The model decides whether to search and which keywords to use. Each request allows at most two searches before the model must answer. The assistant can only read posts. It cannot publish, generate images, or save memories.

## Tech stack

| Part | Technologies |
|---|---|
| Frontend | Next.js 16, React 19, TypeScript, Tailwind CSS 4 |
| Backend | Go, gorilla/mux, JWT (HS256) |
| Data | Elasticsearch 7, Google Cloud Storage |
| AI | OpenAI Responses API, `gpt-image-2` |
| Deployment | Google App Engine flexible environment (backend) |

## Project structure

```text
.
├── networkai/                # Go backend
│   ├── main.go               # Entry point, listens on port 8080
│   ├── app.yaml              # App Engine configuration
│   ├── backend/              # Elasticsearch and Cloud Storage clients
│   ├── conf/                 # Configuration template
│   ├── constants/            # Elasticsearch index names
│   ├── handler/              # Routes, JWT checks, and HTTP handlers
│   ├── model/                # User and Post types
│   ├── service/              # Business logic
│   └── util/                 # Configuration loader
└── networkai-web/            # Next.js frontend
    ├── .env.example          # Environment variable template
    └── src/
        ├── app/              # Page, layout, and API routes
        ├── components/       # UI components
        └── lib/              # API client and server-side AI logic
```

## Run locally

### Prerequisites

- Go 1.27.3 or later
- Node.js 20.9 or later
- An Elasticsearch 7 instance that your computer can reach
- A Google Cloud project with a Cloud Storage bucket
- The [Google Cloud CLI](https://cloud.google.com/sdk/docs/install)
- An OpenAI API key

The backend makes each uploaded file publicly readable through object ACLs. The bucket must therefore use fine-grained access control and allow public access. Use a separate bucket for this app.

### 1. Clone the repository

```bash
git clone https://github.com/ziluqin/networkai.git
cd networkai
```

### 2. Start the backend

Create your configuration file:

```bash
cd networkai
cp conf/deploy.example.yml conf/deploy.yml
```

Edit `conf/deploy.yml`:

| Setting | Description |
|---|---|
| `elasticsearch.address` | Elasticsearch URL, including the port |
| `elasticsearch.username` | Elasticsearch username |
| `elasticsearch.password` | Elasticsearch password |
| `gcs.bucket` | Cloud Storage bucket name |
| `token.secret` | Long random string used to sign login tokens |

Sign in to Google Cloud, then start the server:

```bash
gcloud auth application-default login
go run .
```

The backend runs at `http://localhost:8080`. It creates the `user` and `post` indexes on first start. Opening the root URL returns `404 page not found`, which is expected because the backend has no home page.

### 3. Start the frontend

Open a second terminal in the repository root:

```bash
cd networkai-web
cp .env.example .env.local
npm install
```

Edit `.env.local`:

| Variable | Required | Description |
|---|---|---|
| `NEXT_PUBLIC_API_BASE_URL` | No | Go backend URL. Defaults to `http://localhost:8080`. |
| `OPENAI_API_KEY` | For AI features | OpenAI API key, used only on the server |
| `OPENAI_AGENT_MODEL` | For the assistant | OpenAI model name, such as `gpt-4.1-mini` |
| `NETWORKAI_APP_ORIGIN` | No | Public URL of the web app when it runs behind a proxy |

Start the development server:

```bash
npm run dev
```

Open `http://localhost:3000` in your browser. This address works only on your own computer while the server is running.

## API

### Go backend

Protected endpoints need an `Authorization: Bearer <token>` header.

| Method | Path | Auth | Input | Success response |
|---|---|---|---|---|
| POST | `/users` | No | JSON: `username`, `password` | Empty |
| POST | `/auth/login` | No | JSON: `username`, `password` | Token as plain text |
| POST | `/posts` | Yes | Form data: `message`, `media_file` | Empty |
| GET | `/posts/search` | Yes | Query: `user` or `keywords` | JSON array of posts, or `null` if none match |
| DELETE | `/posts/{id}` | Yes | Post ID in the path | Empty |

If a search includes both `user` and `keywords`, the backend uses only `user`.

### Next.js API routes

| Method | Path | Auth | Input | Success response |
|---|---|---|---|---|
| POST | `/api/image` | Yes | Form data: `prompt`, optional `size`, optional `image` | JSON: `image`, `model` |
| POST | `/api/agent` | Yes | JSON: `goal`, optional `interests` | JSON: `reply`, `posts`, `searches` |

### Limits

| Item | Limit |
|---|---|
| Post media in the web app | JPG, PNG, GIF, MP4, or MOV, up to 10 MB |
| AI reference image | PNG, JPEG, or WebP, up to 10 MB |
| Image prompt | 4,000 characters |
| Image size | `1024x1024`, `1536x1024`, or `1024x1536` |

## Deploy the backend

Create `conf/deploy.yml` with your production values. In `app.yaml`, check that the runtime version supports the Go version in `go.mod`. Then run:

```bash
cd networkai
gcloud app deploy
```

The App Engine service needs network access to Elasticsearch and permission to write to the Cloud Storage bucket. Set `NEXT_PUBLIC_API_BASE_URL` to the deployed backend URL before you build the frontend.

## Keep secrets out of Git

`conf/deploy.yml` and `.env.local` contain real credentials, so `.gitignore` excludes them. Commit only the example files. Any variable that starts with `NEXT_PUBLIC_` is visible in the browser, so never put a secret in one.
