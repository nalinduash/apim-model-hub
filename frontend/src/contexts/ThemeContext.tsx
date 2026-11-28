/*
 * Copyright (c) 2026, WSO2 LLC. (https://www.wso2.com).
 *
 * WSO2 LLC. licenses this file to you under the Apache License,
 * Version 2.0 (the "License"); you may not use this file except
 * in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

import {
  createContext,
  useContext,
  useEffect,
  useCallback,
  useMemo,
  ReactNode,
} from 'react';
import {
  OxygenUIThemeProvider,
  ChoreoLabsTheme,
  CssBaseline,
  useColorScheme,
} from '@wso2/oxygen-ui';
import githubLightCss from 'highlight.js/styles/github.css?inline';
import githubDarkCss from 'highlight.js/styles/github-dark.css?inline';

type ThemeMode = 'light' | 'dark';

// Default to dark mode on first visit; once the user toggles, MUI persists their choice under this key
try {
  if (!localStorage.getItem('mui-mode'))
    localStorage.setItem('mui-mode', 'dark');
} catch {
  // storage unavailable - fall back to the provider's default
}

interface ThemeContextValue {
  mode: ThemeMode;
  toggleTheme: () => void;
  setTheme: (mode: ThemeMode) => void;
}

const ThemeContext = createContext<ThemeContextValue | undefined>(undefined);

export function useTheme() {
  const context = useContext(ThemeContext);
  if (context === undefined) {
    throw new Error('useTheme must be used within ThemeProvider');
  }
  return context;
}

interface ThemeProviderProps {
  children: ReactNode;
}

export function ThemeProvider({ children }: ThemeProviderProps) {
  return (
    <OxygenUIThemeProvider theme={ChoreoLabsTheme}>
      <CssBaseline />
      <ColorModeBridge>{children}</ColorModeBridge>
    </OxygenUIThemeProvider>
  );
}

// Exposes Oxygen's color scheme through the app's existing useTheme() API
function ColorModeBridge({ children }: ThemeProviderProps) {
  const {
    mode: schemeMode,
    systemMode,
    setMode: setSchemeMode,
  } = useColorScheme();
  const mode: ThemeMode =
    (schemeMode === 'system' ? systemMode : schemeMode) === 'dark'
      ? 'dark'
      : 'light';

  // Dynamically swap highlight.js CSS theme for syntax highlighting in code blocks
  useEffect(() => {
    const styleId = 'hljs-theme';
    let styleEl = document.getElementById(styleId) as HTMLStyleElement | null;
    if (!styleEl) {
      styleEl = document.createElement('style');
      styleEl.id = styleId;
      document.head.appendChild(styleEl);
    }
    styleEl.textContent = mode === 'dark' ? githubDarkCss : githubLightCss;
  }, [mode]);

  const setTheme = useCallback(
    (newMode: ThemeMode) => setSchemeMode(newMode),
    [setSchemeMode]
  );
  const toggleTheme = useCallback(
    () => setSchemeMode(mode === 'light' ? 'dark' : 'light'),
    [mode, setSchemeMode]
  );

  const value = useMemo<ThemeContextValue>(
    () => ({ mode, toggleTheme, setTheme }),
    [mode, toggleTheme, setTheme]
  );

  return (
    <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
  );
}
