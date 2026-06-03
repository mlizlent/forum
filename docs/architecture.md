This typical execution flow is also subject to adjustments as we progress

Browser
   ↓
POST /register
   ↓
Handler
   ↓
Service
   ↓
Repository
   ↓
SQLite

Templates render data passed from handlers.
Database access is isolated to services/database packages.