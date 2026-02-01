# Platform OpenCV

Web-based image processing application that captures photos via webcam and converts them to grayscale using OpenCV.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│               Frontend (React/Vite/TypeScript)              │
│                     Port 3000 (Nginx)                       │
└─────────────────────────────┬───────────────────────────────┘
                              │ /api/* proxied
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                   Backend (Go/Fiber)                        │
│                        Port 8080                            │
│           Handles uploads, orchestrates processing          │
└─────────────────────────────┬───────────────────────────────┘
                              │ POST /process
                              ▼
┌─────────────────────────────────────────────────────────────┐
│              OpenCV Service (Python/FastAPI)                │
│                        Port 5000                            │
│                 Grayscale image conversion                  │
└─────────────────────────────────────────────────────────────┘
```

**Data flow:** User captures webcam photo → Frontend sends to `/api/upload` → Backend saves original, calls OpenCV service → OpenCV returns grayscale → Backend saves processed image and returns to frontend.

## Tech Stack

- **Frontend:** React 19, Vite, TypeScript, Tailwind CSS
- **Backend:** Go 1.23, Fiber v2
- **OpenCV Service:** Python 3.11, FastAPI, opencv-python-headless

## Quick Start (Docker)

### Prerequisites
- Docker
- Docker Compose

### Run
```bash
docker-compose up
```

Access the application at [http://localhost:3000](http://localhost:3000)

To stop:
```bash
docker-compose down
```

## Local Development

### Frontend

**Prerequisites:** Node.js 20+

```bash
cd frontend/anime-camera
npm install
npm run dev
```

Runs on [http://localhost:3000](http://localhost:3000)

**Other commands:**
- `npm run build` - Production build
- `npm run lint` - ESLint

### Backend

**Prerequisites:** Go 1.23+

```bash
cd backend
go mod download
go build -o server .
./server
```

Runs on [http://localhost:8080](http://localhost:8080)

### OpenCV Service

**Prerequisites:** Python 3.11+

```bash
cd opencv-service
pip install -r requirements.txt
uvicorn main:app --host 0.0.0.0 --port 5000
```

Runs on [http://localhost:5000](http://localhost:5000)

**CLI mode:**
```bash
python main.py input.jpg output.jpg
```

## Project Structure

```
platform-opencv/
├── frontend/anime-camera/    # React frontend
│   ├── src/
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── backend/                  # Go backend
│   ├── main.go
│   ├── go.mod
│   ├── Dockerfile
│   └── uploads/              # Image storage (auto-created)
│       ├── original/         # Original images
│       └── processed/        # Grayscale images
├── opencv-service/           # Python OpenCV service
│   ├── main.py
│   ├── requirements.txt
│   └── Dockerfile
└── docker-compose.yml        # Orchestration
```

## API Endpoints

### Backend (Port 8080)

- `POST /upload` - Upload image, returns processed grayscale image
  - Content-Type: multipart/form-data
  - Field: `image` (file)
  - Max size: 10MB

- `GET /health` - Health check with OpenCV service status

### OpenCV Service (Port 5000)

- `POST /process` - Process image to grayscale
  - Content-Type: multipart/form-data
  - Field: `image` (file)

- `GET /health` - Health check

## Configuration

### Environment Variables

- `OPENCV_SERVICE_URL` - URL of OpenCV service (default: `http://opencv-service:5000` in Docker)

### File Storage

Backend manages the `uploads/` directory:
- `uploads/original/` - Original uploaded images
- `uploads/processed/` - Grayscale processed images (named `{original}_gray{ext}`)

## Notes

- UI is in Russian
- Nginx proxies `/api/*` to backend
- Maximum upload size: 10MB
