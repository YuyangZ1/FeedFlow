# FeedFlow

FeedFlow is a small full-stack social media application with a Go REST API, React frontend, JWT authentication, Elasticsearch search, local or Google Cloud Storage media uploads, and OpenAI-powered post text generation.

## Architecture

- `main.go` starts a Go HTTP server on port `8080`.
- `handler/` exposes REST endpoints with Gorilla Mux and JWT middleware.
- `service/` contains authentication, post, search, and OpenAI generation logic.
- `backend/` wraps Elasticsearch and media storage clients. Media can be stored locally for development or in Google Cloud Storage for deployment.
- `frontend/` contains the React/Vite client.

Data flow:

```text
React client -> Go API -> Elasticsearch
React client -> Go API -> Local storage or Google Cloud Storage
React client -> Go API -> OpenAI Responses API
```

## Features

- Sign up and sign in with JWT authentication.
- Hash passwords with bcrypt before storing users.
- Upload image or video posts to local disk in development or Google Cloud Storage in production.
- Store and search user and post metadata in Elasticsearch.
- Generate social post text from a prompt using the OpenAI Responses API.
- Browse posts with keyword/user filters and pagination.
- Delete posts owned by the authenticated user.

## API

| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/signup` | No | Create a user account. |
| `POST` | `/signin` | No | Validate credentials and return a JWT. |
| `POST` | `/ai/post` | Yes | Generate post text from a prompt. |
| `POST` | `/upload` | Yes | Upload media and create a post. |
| `GET` | `/search` | Yes | Search posts by `keywords`, `user`, `page`, and `pageSize`. |
| `DELETE` | `/post/{id}` | Yes | Delete a post owned by the current user. |

## Environment

Copy `.env.example` and set real values:

```text
JWT_SECRET=replace-with-a-long-random-secret
ES_URL=http://localhost:9200
ES_USERNAME=
ES_PASSWORD=
GCS_BUCKET=your-gcs-bucket
STORAGE_BACKEND=local
LOCAL_STORAGE_DIR=uploads
LOCAL_MEDIA_BASE_URL=http://localhost:8080/media
OPENAI_API_KEY=sk-your-openai-api-key
OPENAI_MODEL=gpt-5
```

Use `STORAGE_BACKEND=local` for local development and load testing without Google Cloud credentials. Uploaded media is written to `LOCAL_STORAGE_DIR` and served at `/media/{object_id}`.

To use Google Cloud Storage instead, remove `STORAGE_BACKEND=local`, set `GCS_BUCKET`, and run the backend with Google Cloud credentials available in the environment.

For the frontend, copy `frontend/.env.example` if the API is not running at `http://localhost:8080`.

## Run Locally

Start Elasticsearch (requires Docker):

```bash
docker compose up -d
```

Backend:

```bash
go run .
```

Frontend:

```bash
cd frontend
npm install
npm run dev
```

## Testing

Unit tests run against mocked Elasticsearch and storage, so they are fast and need nothing installed:

```bash
go test -race -cover ./...
```

Integration tests run the service layer against a real Elasticsearch that [testcontainers](https://golang.testcontainers.org/) starts in Docker. They cover behavior the mocks cannot model, such as the refresh delay, same-id overwrites and atomic create:

```bash
go test -tags=integration -v ./integration/...
```

| Integration test | What it proves |
| --- | --- |
| `TestSaveToES_OverwritesSameID` | A plain index write with an existing id silently replaces the document. This is the root cause of the sign-up race. |
| `TestAddUser_ConcurrentSameUsername` | 20 simultaneous sign-ups for one username create exactly one account, and only the winner's password works. Fails if sign-up goes back to an overwriting write. |
| `TestSignInImmediatelyAfterSignUp` | A new user can sign in right away, without waiting for the index to refresh. |

GitHub Actions ([.github/workflows/test.yml](.github/workflows/test.yml)) runs the unit tests, the integration tests and the frontend build on every push to `main` and on every pull request.

## Deployment

`app.yaml` configures the Go backend for Google App Engine flexible environment with automatic scaling between one and two instances. Deploy with:

```bash
gcloud app deploy
```
