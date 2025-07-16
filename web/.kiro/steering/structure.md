# Project Structure

## Root Directory
```
├── src/                    # Source code
├── public/                 # Static assets
├── .kiro/                  # Kiro configuration
├── .vscode/                # VS Code settings
├── node_modules/           # Dependencies
├── package.json            # Project configuration
├── vite.config.ts          # Vite configuration
├── tsconfig.json           # TypeScript root config
├── tsconfig.app.json       # App TypeScript config
├── tsconfig.node.json      # Node TypeScript config
└── eslint.config.js        # ESLint configuration
```

## Source Structure
```
src/
├── components/             # Reusable UI components
│   ├── Login.tsx          # Authentication component
│   └── Layout.tsx         # Main application layout
├── contexts/              # React Context providers
│   └── AuthContext.tsx    # Authentication state management
├── hooks/                 # Custom React hooks
│   └── useAuth.ts         # Authentication hook
├── pages/                 # Route-level page components
│   ├── Dashboard.tsx      # Main dashboard
│   ├── Namespaces.tsx     # Network namespace management
│   ├── Interfaces.tsx     # WireGuard interface management
│   └── IPPools.tsx        # IP address pool management
├── services/              # API and external services
│   ├── api.ts             # Main API service class
│   └── mockApi.ts         # Mock API for development
├── types/                 # TypeScript type definitions
│   └── api.ts             # API-related types
├── styles/                # Component-specific CSS
├── config/                # Configuration files
├── assets/                # Static assets (images, etc.)
├── App.tsx                # Root application component
├── main.tsx               # Application entry point
└── vite-env.d.ts          # Vite type definitions
```

## Architecture Patterns

### Component Organization
- **Pages**: Route-level components in `/pages`
- **Components**: Reusable UI components in `/components`
- **Layout**: Single main layout component with nested routing

### State Management
- **Context API**: Global state (authentication, user data)
- **Custom Hooks**: Encapsulate stateful logic and API calls
- **Local State**: Component-level state with useState/useReducer

### API Layer
- **Centralized Service**: Single ApiService class in `/services/api.ts`
- **Type Safety**: All API responses typed in `/types/api.ts`
- **Interceptors**: Automatic token refresh and error handling

### Routing Structure
- **Protected Routes**: Authentication wrapper component
- **Nested Routes**: Layout component with Outlet for page content
- **Route Guards**: Automatic redirects based on auth state

### File Naming Conventions
- **Components**: PascalCase (e.g., `Dashboard.tsx`)
- **Hooks**: camelCase with `use` prefix (e.g., `useAuth.ts`)
- **Types**: camelCase interfaces (e.g., `ApiResponse`)
- **Services**: camelCase classes (e.g., `apiService`)

### Import Organization
- External libraries first
- Internal imports grouped by type (components, hooks, types, services)
- Relative imports last