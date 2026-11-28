# WSO2 Model Hub Frontend

A modern React 19 application for browsing the LLM providers and models the WSO2 AI Gateway supports.

[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-blue.svg)](https://www.typescriptlang.org/)
[![React](https://img.shields.io/badge/React-19.2-61dafb.svg)](https://react.dev/)
[![Material-UI](https://img.shields.io/badge/MUI-7.3-007FFF.svg)](https://mui.com/)
[![Vite](https://img.shields.io/badge/Vite-7.2-646CFF.svg)](https://vitejs.dev/)

## ✨ Features

- 🔍 **Provider Discovery** - Search and filter LLM providers by hosting and wire format
- 💲 **Models and Pricing** - Browse, sort, and compare the models of every provider
- 📄 **Definitions and Templates** - View provider definitions and templates with syntax highlighting
- 🔄 **Version Management** - Browse different provider versions
- 🎨 **Theme Support** - Light/dark mode with persistent preferences
- 📱 **Fully Responsive** - Optimized for all screen sizes

## 🛠️ Tech Stack

- **React** 19.2.1 - UI framework
- **React DOM** 19.2.1 - DOM rendering
- **TypeScript** 5.9.3 - Type safety
- **Material-UI** 7.3.6 - Component library
- **Vite** 7.2.6 - Build tool
- **React Router** 7.10.1 - Routing
- **React Markdown** 10.1.0 - Markdown rendering
- **Emotion** 11.14.0 - CSS-in-JS

## 📋 Prerequisites

- **Node.js**: v18.x or higher (tested with v22.14.0)
- **npm**: v9.x or higher (tested with v10.9.2)

## 🚀 Quick Start

```bash
# 1. Clone repository
git clone <repository-url>
cd apim-model-hub/frontend

# 2. Install dependencies
npm install

# 3. Configure API endpoint
# Edit public/config.js and set your backend API URL
# For local development: http://localhost:8080/api/v1
# For Choreo deployment: Update the apiUrl in config.js after deployment

# 4. Start development server
npm run dev
```

Application runs at `http://localhost:3000`

### Run Tests
```bash
npm test
```

### Change Port
Edit `vite.config.ts` to use a different port:
```typescript
server: {
  port: 4000,  // Change to your desired port
}
```

## 📁 Project Structure

```
src/
├── components/          # UI Components
│   ├── common/         # Reusable components (Badge, EmptyState, etc.)
│   ├── layout/         # Layout components (Header, Footer)
│   ├── nav/            # Navigation (Breadcrumb, Tabs)
│   ├── models/         # Model-specific components
│   └── providers/      # Provider-specific components
├── contexts/           # React Context providers
│   ├── AppDataContext.tsx
│   └── ThemeContext.tsx
├── hooks/              # Custom hooks
│   ├── data/          # Data fetching (useAsyncData, useProviderVersions)
│   ├── domain/        # Business logic (useProviderNavigation)
│   ├── state/         # State management (useLocalStorage, useQueryParams)
│   └── ui/            # UI utilities (useDebouncedValue, useResponsive)
├── lib/               # Core utilities
│   ├── constants/     # App constants
│   ├── apiClient.ts   # API client
│   ├── theme.ts       # MUI theme
│   ├── types.ts       # TypeScript types
│   └── utils.ts       # Utility functions
├── pages/             # Route components
│   ├── HomePage.tsx
│   ├── ProvidersPage.tsx
│   ├── ProviderDetailPage.tsx
│   ├── ModelsPage.tsx
│   ├── ModelDetailPage.tsx
│   ├── ComparePage.tsx
│   └── ProviderDevelopmentGuidePage.tsx
├── App.tsx            # Main component
└── main.tsx           # Entry point
```

## 🎯 Code Conventions

### Import Rules
```typescript
// ✅ Always use @/ alias
import { useAsyncData } from '@/hooks/data/useAsyncData';
import { ROUTES } from '@/lib/constants';

// ❌ Never use relative imports
import { useAsyncData } from '../../hooks/data/useAsyncData';
```

### File Naming
- **Components**: `PascalCase.tsx` (e.g., `ProviderCard.tsx`)
- **Hooks**: `useCamelCase.ts` (e.g., `useAsyncData.ts`)
- **Utils**: `camelCase.ts` (e.g., `apiClient.ts`)

---

Built with ❤️ by the WSO2 Community
