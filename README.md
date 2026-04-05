# Personal Blog (roadmap.sh)

A modern personal blog application built with **Go** and **React**. This project is based on the [Personal Blog](https://roadmap.sh/projects/personal-blog) project from roadmap.sh.

## Features

- **Guest Section**:
  - Home Page: List of all published articles.
  - Article Page: Detailed view of an article with full Markdown support.
- **Admin Section** (Authenticated):
  - Dashboard: Manage all articles (Add, Edit, Delete).
  - Content Editor: Rich Markdown editor with real-time preview.
- **Premium Design**: Modern, responsive UI with glassmorphism, smooth animations, and refined typography.
- **Filesystem Storage**: Articles are stored locally in JSON format for simplicity and performance.

## Tech Stack

- **Backend**: Go (Standard Library, net/http)
- **Frontend**: React (Vite, React Router, React Markdown)
- **Styling**: Vanilla CSS (Premium, Custom Design System)
- **Authentication**: JWT-based secure admin login.

## Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) (1.20 or later)
- [Node.js](https://nodejs.org/) (v18 or later)

### Installation & Setup

1. **Clone the repository**:
   ```bash
   git clone https://github.com/Ahad-41/Personal-Blog.git
   cd Personal-Blog
   ```

2. **Backend Setup**:
   ```bash
   cd backend
   # Create .env file if it doesn't exist
   # HTTP_PORT=8000
   # JWT_SECRET_KEY=your_secret_key
   # DATA_DIR=data/articles
   go run main.go
   ```

3. **Frontend Setup**:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

4. **Access the application**:
   - Frontend: `http://localhost:5173`
   - Admin Login: `http://localhost:5173/login`
   - Default Credentials: `admin` / `123` (Configurable in backend `.env`)

## Project Structure

```text
.
├── backend          # Go backend service
│   ├── cmd          # Entry points
│   ├── config       # Configuration management
│   ├── domain       # Business models
│   ├── repo         # Filesystem repository
│   └── rest         # HTTP handlers and server
└── frontend         # React SPA
    ├── src
    │   ├── pages    # Application pages
    │   └── assets   # Static assets
    └── index.html
```

## Roadmap.sh Project
This project was built as part of the roadmap.sh project collection to practice backend and frontend integration, filesystem operations, and authentication.

---
Built with ❤️ by [Ahad](https://github.com/Ahad-41)
