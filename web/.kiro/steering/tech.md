# Technology Stack

## Frontend Framework
- **React 19.1.0** with TypeScript
- **Vite** as build tool and dev server
- **PNPM** as package manager

## UI & Styling
- **Ant Design 5.26.5** as primary UI component library
- **@ant-design/icons** for iconography
- **Chinese locale (zhCN)** as default
- CSS modules for custom styling

## Routing & State
- **React Router DOM 7.6.3** for client-side routing
- **React Context API** for global state (AuthContext)
- Custom hooks pattern for reusable logic

## HTTP & API
- **Axios 1.10.0** for HTTP requests
- JWT token-based authentication with automatic refresh
- Centralized API service with interceptors
- Base API URL: `http://localhost:8080/api/v1`

## Development Tools
- **TypeScript 5.8.3** with strict configuration
- **ESLint** with React and TypeScript rules
- **Vite** for hot module replacement

## Common Commands

```bash
# Install dependencies
pnpm install

# Start development server (http://localhost:5173)
pnpm dev

# Build for production
pnpm build

# Preview production build
pnpm preview

# Run linting
pnpm lint
```

## Build Configuration
- TypeScript project references (app + node configs)
- Vite with React plugin
- ESLint with recommended TypeScript and React rules
- Target: ES2020, browser globals