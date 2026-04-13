---
name: Frontend Architecture
description: React 18 + TypeScript frontend in the improve-admin-ui worktree — patterns, styling, state, routing
type: project
---

Stack: React 18, TypeScript, Vite, react-router-dom v6. No CSS framework — all styling via inline `React.CSSProperties` objects defined as a `styles` const at the bottom of each file.

Color palette: dark theme — background #0f0f0f, card #1a1a1a, border #2a2a2a, accent indigo #6366f1, purple #a78bfa, text #ffffff/#cccccc/#888888, error #f87171.

Key files:
- `src/api/client.ts` — all fetch calls, exports typed interface `AdminMe`, throws Error on non-OK
- `src/App.tsx` — BrowserRouter with three routes: /login, /admin, / -> /admin
- `src/pages/LoginPage.tsx` — username/password form, useState for fields + error + loading
- `src/pages/AdminPage.tsx` — useEffect on mount calls getMe(), redirects to /login on 401
- `src/main.tsx` — StrictMode entry

State management: plain useState/useEffect per page, no global state or context.

Error pattern: api functions throw `new Error(message)`, callers catch in try/catch and set local error state string.

API pattern: fetch to `/api/*`, JSON body, checks `res.ok` or specific status codes, returns parsed JSON.
