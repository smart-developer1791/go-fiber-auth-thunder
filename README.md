# ⚡ Thunder Auth

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org)
[![Fiber](https://img.shields.io/badge/Fiber-v2.52-00ACD7?style=for-the-badge&logo=go&logoColor=white)](https://gofiber.io)
[![GORM](https://img.shields.io/badge/GORM-ORM-00ADD8?style=for-the-badge)](https://gorm.io)
[![SQLite](https://img.shields.io/badge/SQLite-CGO_Free-003B57?style=for-the-badge&logo=sqlite&logoColor=white)](https://github.com/glebarez/sqlite)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind-3.x-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)](https://tailwindcss.com)
[![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)](https://alpinejs.dev)
[![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)](https://render.com)

**Electric Storm — Immersive 3D thunderstorm authentication with dynamic lightning bolts, rain particles, charged clouds, and electrifying atmosphere.**

## ✨ Features

- 🌩️ **Dynamic Lightning Bolts** — SVG lightning with realistic flash timing
- 🌧️ **Rain Particle System** — 100+ animated rain drops with parallax
- ☁️ **Animated Storm Clouds** — Drifting, pulsing cloud formations
- ⚡ **Electric Sparks** — Random floating charged particles
- 🔮 **Glassmorphism UI** — Frosted glass cards with electric borders
- 🎯 **Real-time Validation** — Async field validation with debounce
- 💪 **Password Strength Meter** — Visual 5-level strength indicator
- 🚫 **No Page Reloads** — All errors handled via Alpine.js
- 📱 **Fully Responsive** — Mobile-first storm experience
- 🔐 **Secure Auth** — bcrypt password hashing

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go 1.21+ with Fiber v2 |
| ORM | GORM with Pure Go SQLite |
| Frontend | Alpine.js 3.x |
| Styling | Tailwind CSS (CDN) |
| Security | bcrypt password hashing |
| Templates | Go HTML Templates |

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-thunder
cd go-fiber-auth-thunder
```

Install dependencies and run:

```bash
go mod tidy
go run .
```

Open [http://localhost:3000](http://localhost:3000)

## 🔑 Demo Credentials

| Field | Value |
|-------|-------|
| Email | `demo@thunder.io` |
| Password | `demo123456` |
| Phone | `+1 (555) 867-5309` |

## 📁 Project Structure

```text
go-fiber-auth-thunder/
├── main.go              # Fiber server, routes, auth handlers
├── go.mod               # Go module definition
├── render.yaml          # Render deployment config
├── thunder_auth.db      # SQLite database (auto-created)
└── templates/
    ├── login.html       # Login page with storm effects
    ├── register.html    # Registration with live validation
    └── dashboard.html   # Protected dashboard
```

## 🎨 Storm Effects

### Lightning System
- SVG-based lightning bolts with gradient fills
- Staggered animation timing (4s cycle)
- Gaussian blur glow filter
- 3 independent lightning channels

### Rain Particles
- 100 procedurally generated rain drops
- Variable heights (10-30px)
- Random animation delays
- 15° angle with motion blur

### Cloud Layer
- 4 animated cloud formations
- Slow drift animation (8s cycle)
- Scale breathing effect
- Multiple depth layers

## 🔒 Security Features

- **bcrypt** password hashing with cost factor 10
- **HTTP-only** session cookies
- **Server-side** validation
- **SQL injection** protection via GORM
- **XSS** protection with templating

## 🌐 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Redirect to login |
| GET | `/login` | Login page |
| GET | `/register` | Registration page |
| POST | `/api/login` | Authenticate user |
| POST | `/api/register` | Create account |
| POST | `/api/validate` | Field validation |
| GET | `/dashboard` | Protected area |
| POST | `/logout` | End session |

## ☁️ Deployment

### Render

The project includes `render.yaml` for one-click deployment.

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 3000 | Server port |

## 📊 Performance

- **No CGO required** — Pure Go SQLite driver
- **Single binary** — Easy deployment
- **Minimal dependencies** — Fast builds
- **CDN assets** — Cached Tailwind & Alpine.js

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
