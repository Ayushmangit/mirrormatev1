# Mirrormate frontend

React + TypeScript + Vite + Tailwind v4, React Router, Redux Toolkit, Axios, React Hook Form, Lucide.
Only features the Go backend already supports: register, login, create post, view a user's posts, follow/unfollow.

    cp .env.example .env     # VITE_API_BASE_URL=http://localhost:8080/v1
    npm install
    npm run dev              # http://localhost:5173 (matches the backend's default CORS origin)
    npm run build
