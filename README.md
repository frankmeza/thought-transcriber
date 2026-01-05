# Thought Transcriber

A full-stack application for recording thoughts via audio, transcribing them using OpenAI Whisper, and generating various creative formats using Anthropic Claude.

## Features

- **Audio Recording**: Record audio directly in the browser
- **Transcription**: Automatic transcription using OpenAI Whisper API
- **Multiple Formats**: Generate 6 different formats from your transcripts:
  - Bullet points summary
  - Tweet (280 chars)
  - Haiku
  - Limerick
  - The Onion-style headline
  - Five paragraph persuasive essay

## Tech Stack

### Backend
- **Go** - API server
- **PostgreSQL** - Database for metadata and transcriptions
- **Cloudflare R2** - Object storage for audio files
- **OpenAI Whisper API** - Speech-to-text transcription
- **Anthropic Claude API** - Format generation

### Frontend
- **React** - UI framework
- **TypeScript** - Type safety
- **Vite** - Build tool
- **Web Audio API** - Audio recording

### Infrastructure
- **Docker** - Containerization
- **Fly.io** - Deployment platform

## Project Structure

```
.
├── backend/
│   ├── main.go            # Main application entry point
│   ├── internal/
│   │   ├── handlers/      # HTTP request handlers
│   │   ├── services/      # Business logic (Whisper, Claude, Storage)
│   │   ├── models/        # Data models
│   │   └── database/      # Database connection
│   ├── migrations/        # SQL migrations
│   ├── Dockerfile
│   ├── go.mod
│   └── Makefile
├── frontend/
│   ├── src/
│   │   ├── components/    # React components
│   │   ├── services/      # API client
│   │   ├── hooks/         # Custom React hooks
│   │   └── types/         # TypeScript types
│   ├── package.json
│   └── vite.config.ts
├── docker-compose.yml
├── fly.toml
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+
- Docker (for PostgreSQL)

### API Keys Required

1. **OpenAI API Key** - Get from https://platform.openai.com/api-keys
2. **Anthropic API Key** - Get from https://console.anthropic.com/
3. **Cloudflare R2** - Get from https://dash.cloudflare.com/

## Quick Start Guide

Follow these steps to get the app running locally in minutes:

```bash
# 1. Start PostgreSQL with Docker
docker run -d \
  --name thought-postgres \
  -e POSTGRES_USER=thought_user \
  -e POSTGRES_PASSWORD=thought_password \
  -e POSTGRES_DB=thought_transcriber \
  -p 5432:5432 \
  postgres:16-alpine

# 2. Configure environment variables
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env

# Edit backend/.env and add your API keys:
# - OPENAI_API_KEY
# - ANTHROPIC_API_KEY
# - R2_* credentials (can skip for now if testing without audio storage)

# 3. Install backend dependencies & run migrations
cd backend
go mod download
make migrate-up

# 4. Start backend server (in terminal 1)
make run
# Backend runs on http://localhost:8080

# 5. Install frontend dependencies & start dev server (in terminal 2)
cd frontend
npm install
npm run dev
# Frontend runs on http://localhost:3000
```

Open http://localhost:3000 in your browser and start recording!

### Local Development Setup

#### 1. Clone and Setup Environment

```bash
# Copy environment files
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env

# Edit backend/.env with your API keys
# DATABASE_URL=postgres://thought_user:thought_password@localhost:5432/thought_transcriber?sslmode=disable
# OPENAI_API_KEY=sk-...
# ANTHROPIC_API_KEY=sk-ant-...
# R2_ACCOUNT_ID=...
# R2_ACCESS_KEY_ID=...
# R2_SECRET_ACCESS_KEY=...
# R2_BUCKET_NAME=thought-transcriber-audio
```

#### 2. Start PostgreSQL

```bash
# Using Docker
docker run -d \
  --name thought-postgres \
  -e POSTGRES_USER=thought_user \
  -e POSTGRES_PASSWORD=thought_password \
  -e POSTGRES_DB=thought_transcriber \
  -p 5432:5432 \
  postgres:16-alpine

# Run migrations
cd backend
make migrate-up
```

#### 3. Start Backend

```bash
cd backend
go mod download
make run
# Server starts on http://localhost:8080
```

#### 4. Start Frontend

```bash
cd frontend
npm install
npm run dev
# App starts on http://localhost:3000
```

### Using Docker Compose

```bash
# Start all services (PostgreSQL + API)
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

Note: The frontend is not included in docker-compose for development. Run it separately with `npm run dev`.

## API Endpoints

### POST `/api/v1/recordings`
Upload audio file, returns transcription

**Request:**
- Form data with `audio` file

**Response:**
```json
{
  "recording": {
    "id": "uuid",
    "audio_url": "https://...",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "transcription": {
    "id": "uuid",
    "recording_id": "uuid",
    "transcript_text": "Your transcribed text...",
    "language": "en"
  }
}
```

### POST `/api/v1/transcriptions/{id}/formats`
Generate all formats for a transcription

**Response:**
```json
[
  {
    "id": "uuid",
    "transcription_id": "uuid",
    "format_type": "bullet_points",
    "content": "- Point 1\n- Point 2",
    "created_at": "2024-01-01T00:00:00Z"
  }
]
```

### GET `/api/v1/recordings/{id}`
Get recording with transcription and formats

### GET `/api/v1/recordings`
List all recordings (max 50, newest first)

## Database Schema

### recordings
- `id` (UUID, PK)
- `user_id` (VARCHAR, nullable)
- `audio_url` (VARCHAR)
- `file_size_bytes` (BIGINT)
- `duration_seconds` (DECIMAL)
- `created_at`, `updated_at` (TIMESTAMP)

### transcriptions
- `id` (UUID, PK)
- `recording_id` (UUID, FK)
- `transcript_text` (TEXT)
- `language` (VARCHAR)
- `confidence` (DECIMAL)
- `transcription_service` (VARCHAR)
- `created_at` (TIMESTAMP)

### formats
- `id` (UUID, PK)
- `transcription_id` (UUID, FK)
- `format_type` (VARCHAR)
- `content` (TEXT)
- `llm_service` (VARCHAR)
- `created_at` (TIMESTAMP)

## Deployment to Fly.io

### Prerequisites
```bash
# Install flyctl
brew install flyctl

# Login to Fly.io
flyctl auth login
```

### Deploy Backend

```bash
# Create app
flyctl apps create thought-transcriber

# Create Postgres database
flyctl postgres create --name thought-transcriber-db

# Attach database
flyctl postgres attach thought-transcriber-db

# Set secrets
flyctl secrets set \
  OPENAI_API_KEY=sk-... \
  ANTHROPIC_API_KEY=sk-ant-... \
  R2_ACCOUNT_ID=... \
  R2_ACCESS_KEY_ID=... \
  R2_SECRET_ACCESS_KEY=... \
  R2_BUCKET_NAME=thought-transcriber-audio

# Deploy
flyctl deploy

# View logs
flyctl logs
```

### Deploy Frontend

Deploy the frontend to Vercel, Netlify, or Cloudflare Pages:

```bash
cd frontend
npm run build

# Update VITE_API_URL in .env to your Fly.io app URL
# Then deploy the dist/ folder
```

## Cost Estimation

### Monthly costs (assuming moderate usage):

- **Fly.io**: ~$5/mo (shared-cpu-1x, 256MB RAM)
- **Fly Postgres**: ~$2/mo (smallest instance)
- **Cloudflare R2**: ~$0.50/mo (10GB storage, free egress)
- **OpenAI Whisper**: ~$0.006/minute ($6 per 1000 minutes)
- **Anthropic Claude**: ~$0.001/request with Haiku (~$1 per 1000 requests)

**Total infrastructure**: ~$7.50/mo + usage-based API costs

## Development

### Adding a new format type

1. Add constant in `backend/internal/models/models.go`:
```go
const FormatNewType = "new_type"
```

2. Add prompt in `backend/internal/services/claude.go`:
```go
prompts := map[string]string{
    models.FormatNewType: `Your prompt here...`,
}
```

3. Add to format list in `backend/internal/handlers/handlers.go`:
```go
formatTypes := []string{
    // ...
    models.FormatNewType,
}
```

4. Add label in `frontend/src/components/AudioRecorder.tsx`:
```typescript
const formatTypeLabels = {
    new_type: 'New Type Label',
}
```

## Troubleshooting

### "Failed to upload audio"
- Check R2 credentials in `.env`
- Verify bucket exists and credentials have write permissions

### "Failed to transcribe"
- Verify OPENAI_API_KEY is correct
- Check audio file format is supported (webm, mp3, wav, etc.)

### "Failed to generate format"
- Verify ANTHROPIC_API_KEY is correct
- Check API rate limits and quota

### Database connection errors
- Ensure PostgreSQL is running
- Verify DATABASE_URL connection string
- Check migrations have been run

## License

MIT
