# NetPulse

NetPulse is a full-stack API uptime and OWASP security header monitoring platform. It tracks endpoint availability and response latency on a scheduled background worker pool, supports on-demand scans, and audits five core HTTP security headers with a clear 0–100 scoring system.

The frontend uses a **Hard-Edge Security** interface design: an industrial, flat, mobile-first console built without external chart, icon, or router libraries.

---

## Key Features

### Backend (Go + MySQL)
- **Authentication & Authorization:** User registration, login, and session verification (`GET /api/v1/auth/me`) backed by JWT bearer tokens and ownership checks (anti-IDOR).
- **Monitors CRUD:** Create, list, inspect, update, and delete HTTP/HTTPS targets with configurable polling intervals and active/paused state.
- **Automated Background Scanning:** Concurrent worker pool and scheduler execute periodic checks, persist check logs, and shut down gracefully.
- **Manual On-Demand Scan:** Trigger immediate checks via `POST /api/v1/monitors/{id}/scan` with in-flight conflict protection (`409 scan_in_progress`).
- **OWASP Security Header Grading:** Scores five response headers (20 points each) and stores sanitized header snapshots per check.
- **Security Hardening:** Anti-SSRF scanner protections, IP-based rate limiting (10 req/min on auth and scan routes), strict CORS origin enforcement, and `Access-Control-Expose-Headers: Retry-After` for cross-origin `429` responses.

### Frontend (React + Vite + Tailwind CSS)
- **Zero-Bloat Dependency Footprint:** Built with React 19, Vite, and Tailwind CSS only—no third-party charting, icon, or routing packages.
- **Hash Routing:** Lightweight navigation (`#/login`, `#/`, `#/monitors/:id`) supporting browser Back/Forward and page refreshes.
- **Hard-Edge Security UI:** High-contrast off-white canvas (`#F4F4F0`), `#111111` structural borders, `#C2410C` focus/active accent, `IBM Plex Sans` & `IBM Plex Mono`, `0px` corner radius, zero shadows/gradients, and `tabular-nums` on all numeric telemetry.
- **Mobile-First Views:** Stacked flat monitor cards below `md` and a spec-sheet table at `md` and above, unified KPI summary matrix, and inline delete confirmations.
- **Interactive Latency Chart:** Lightweight inline SVG bar chart displaying up to 20 recent check logs chronologically with hover, keyboard focus, and click readout bars (safely handles zero logs and `0 ms` latency).
- **Resilient Error Handling:** Explicit UI states for `400`/`422` validation (preserving user input), `401` session expiration, `403`, `404`, `409`, `429` (reads `Retry-After` when exposed, no auto-retry), `503`, `504`, and network failures.
- **XSS Prevention:** Renders all API-sourced strings (`name`, `url`, `error_message`, `headers_snapshot`) strictly as plain text JSX and restricts external monitor links to `http://` and `https://` with `rel="noopener noreferrer"`.

---

## Tech Stack

| Layer | Technologies |
| :--- | :--- |
| **Backend** | Go 1.23+, MySQL, JWT Bearer Auth, Worker Pool & Scheduler |
| **Frontend** | React 19.3.1, Vite 8.4.4, Tailwind CSS 4.3.5, ESLint (flat config) |
| **Typography** | IBM Plex Sans, IBM Plex Mono |
| **API Format** | JSON envelope `{ "data", "meta", "errors" }` (`204 No Content` on delete) |

---

## Project Structure

```text
netpulse/
├── backend/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── domain/
│   │   ├── handler/
│   │   ├── middleware/       # CORS (with Retry-After exposure) & rate limiter
│   │   ├── repository/
│   │   ├── scanner/          # HTTP probing & OWASP header grading
│   │   ├── service/
│   │   └── worker/           # Worker pool & scheduler
│   └── .env.example
├── frontend/
│   ├── src/
│   │   ├── components/       # Layout, StatusBadge, MonitorFormModal, LatencyChart
│   │   ├── context/          # AuthContext (sessionStorage + boot verification)
│   │   ├── lib/              # api.js (error mapping, null-safety, URL validation)
│   │   ├── pages/            # AuthPage, DashboardPage, MonitorDetailPage
│   │   ├── App.jsx
│   │   ├── index.css         # Tailwind v4 @theme design tokens
│   │   └── main.jsx
│   ├── .env.example
│   ├── eslint.config.js
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
└── .gitignore
```

---

## OWASP Security Header Audit

Each scanned endpoint is evaluated against five headers. A header scores **20 points** (`PASS`) if its value contains at least one non-whitespace, non-control character, and **0 points** (`MISS`) otherwise.

| Header | Present (`PASS`) | Missing (`MISS`) |
| :--- | :---: | :---: |
| `Strict-Transport-Security` | 20 | 0 |
| `Content-Security-Policy` | 20 | 0 |
| `X-Frame-Options` | 20 | 0 |
| `X-Content-Type-Options` | 20 | 0 |
| `Referrer-Policy` | 20 | 0 |

**Grade Scale:** `A` (90–100) · `B` (75–89) · `C` (60–74) · `D` (40–59) · `F` (0–39)

---

## API Reference

All JSON responses follow the envelope `{ "data": ..., "meta": null, "errors": [] }`. Errors return `"data": null` with `{ "code", "message" }` items.

| Method | Endpoint | Auth | Notes |
| :--- | :--- | :---: | :--- |
| `POST` | `/api/v1/auth/register` | No | `{ name, email, password }` → `201` User object (no token returned) |
| `POST` | `/api/v1/auth/login` | No | `{ email, password }` → `200` `{ token, user }` |
| `GET` | `/api/v1/auth/me` | Bearer | Returns the authenticated user |
| `GET` | `/api/v1/monitors` | Bearer | Returns `{ monitors, summary: { total, up, down, avg_latency_ms } }` |
| `POST` | `/api/v1/monitors` | Bearer | `{ name, url, interval_seconds, is_active? }` → `201` Monitor |
| `GET` | `/api/v1/monitors/{id}` | Bearer | Returns `{ monitor, headers_snapshot, check_logs }` |
| `PUT` | `/api/v1/monitors/{id}` | Bearer | `{ name, url, interval_seconds, is_active? }` → `200` Monitor |
| `DELETE` | `/api/v1/monitors/{id}` | Bearer | `204 No Content` |
| `POST` | `/api/v1/monitors/{id}/scan` | Bearer | Returns `{ scan_result, check_log }` |

**Common Error Statuses:** `401 unauthorized` · `403 origin_not_allowed` · `404 not_found` · `409 scan_in_progress` / `conflict` · `422 invalid_input` · `429 rate_limited` (includes `Retry-After`) · `503 service_unavailable` · `504 request_timeout`

---

## Security Controls

- **Anti-IDOR:** Monitor reads, updates, deletes, and manual scans are scoped to the authenticated user.
- **Anti-SSRF:** Scanner restricts targets from hitting disallowed internal or private network addresses.
- **Rate Limiting & CORS:** Auth and manual scan endpoints enforce 10 requests/minute per IP. `Access-Control-Expose-Headers: Retry-After` is attached strictly to allowed origins, while disallowed origins receive `403 origin_not_allowed`.
- **Client Session Handling:** Bearer tokens live in `sessionStorage` (cleared on tab close) and automatically clear on `401` responses from authenticated endpoints without retry loops.

---

## Local Development

### 1. Clone the Repository

```bash
git clone [https://github.com/nafishh-dev/netpulse.git](https://github.com/nafishh-dev/netpulse.git)
cd netpulse
```

### 2. Backend Setup

Create `backend/.env` from `backend/.env.example` and configure your local MySQL instance and JWT secret:

```bash
cp backend/.env.example backend/.env
```

Required environment variables (read by `backend/internal/config/config.go`):

```env
APP_PORT=8080
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=netpulse
JWT_SECRET=replace-with-a-long-random-secret-key
JWT_EXPIRY_HOURS=24
CORS_ALLOWED_ORIGINS=http://localhost:5173
```

Run the API server from `backend/` (ensure your MySQL database and schema are running first):

```bash
cd backend
go run ./cmd/api
```

### 3. Frontend Setup

Create `frontend/.env` from `frontend/.env.example` (default points to the local Go API):

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

Open `http://localhost:5173` in your browser. Note that Vite exposes all `VITE_*` variables to client-side JavaScript—only place public API URLs in `frontend/.env`, never secrets.

---

## Verification

### Backend

```bash
cd backend
go vet ./...
go test -race ./...
go build ./...
```

### Frontend

```bash
cd frontend
npm run lint
npm run build
```