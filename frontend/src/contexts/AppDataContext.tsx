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
  useState,
  useCallback,
  useRef,
  useMemo,
  ReactNode,
} from 'react';
import { apiClient } from '@/lib/apiClient';
import { Provider } from '@/lib/types';
import { TIMING } from '@/lib/constants';

interface AppDataState {
  hostingTypes: string[];
  outboundTemplates: string[];
  totalProviders: number;
  loading: boolean;
  error: string | null;
  initialized: boolean;
}

// Cache for provider versions to avoid redundant API calls
interface ProviderVersionCache {
  [providerName: string]: {
    versions: Provider[];
    timestamp: number;
  };
}

interface AppDataContextValue extends AppDataState {
  refresh: () => Promise<void>;
  ensureLoaded: () => Promise<void>;
  getVersionsCache: (providerName: string) => Provider[] | null;
  setVersionsCache: (providerName: string, versions: Provider[]) => void;
}

const AppDataContext = createContext<AppDataContextValue | undefined>(
  undefined
);

export function useAppData() {
  const context = useContext(AppDataContext);
  if (context === undefined) {
    throw new Error('useAppData must be used within an AppDataProvider');
  }
  return context;
}

// Cache duration: 5 minutes
const CACHE_DURATION = TIMING.CACHE_DURATION;

interface AppDataProviderProps {
  children: ReactNode;
}

export function AppDataProvider({ children }: AppDataProviderProps) {
  const [state, setState] = useState<AppDataState>({
    hostingTypes: [],
    outboundTemplates: [],
    totalProviders: 0,
    loading: false,
    error: null,
    initialized: false,
  });

  const [versionCache, setVersionCache] = useState<ProviderVersionCache>({});

  // Track ongoing load request to prevent duplicates
  const loadingPromiseRef = useRef<Promise<void> | null>(null);

  const loadData = useCallback(async () => {
    if (state.initialized && !state.loading) {
      return; // Already loaded, skip
    }

    // If already loading, return existing promise
    if (loadingPromiseRef.current) {
      return loadingPromiseRef.current;
    }

    const loadPromise = (async () => {
      setState(prev => ({ ...prev, loading: true, error: null }));

      try {
        // Load all shared data in parallel
        const [hostingTypesRes, outboundTemplatesRes, providersRes] =
          await Promise.all([
            apiClient.getHostingTypes(),
            apiClient.getOutboundTemplates(),
            apiClient.listProviders({ limit: 1 }), // Minimal data to get total count
          ]);

        setState({
          hostingTypes: hostingTypesRes.data ?? [],
          outboundTemplates: outboundTemplatesRes.data ?? [],
          totalProviders: providersRes.pagination.total,
          loading: false,
          error: null,
          initialized: true,
        });
      } catch (err) {
        console.error('Failed to load app data:', err);
        setState(prev => ({
          ...prev,
          loading: false,
          error: err instanceof Error ? err.message : 'Failed to load data',
          initialized: true,
        }));
      } finally {
        loadingPromiseRef.current = null;
      }
    })();

    loadingPromiseRef.current = loadPromise;
    return loadPromise;
  }, [state.initialized, state.loading]);

  // Lazy load function - only loads when explicitly called
  const ensureLoaded = useCallback(async () => {
    if (!state.initialized) {
      await loadData();
    }
  }, [state.initialized, loadData]);

  const refresh = useCallback(async () => {
    setState(prev => ({ ...prev, initialized: false }));
    await loadData();
  }, [loadData]);

  // Version cache management - no useCallback needed for simple setState wrappers
  const getVersionsCache = useCallback(
    (providerName: string): Provider[] | null => {
      const cached = versionCache[providerName];
      if (!cached) return null;

      // Check if cache is still valid
      const now = Date.now();
      if (now - cached.timestamp > CACHE_DURATION) {
        return null; // Cache expired
      }

      return cached.versions;
    },
    [versionCache]
  );

  const setVersionsCacheInternal = useCallback(
    (providerName: string, versions: Provider[]) => {
      setVersionCache(prev => ({
        ...prev,
        [providerName]: {
          versions,
          timestamp: Date.now(),
        },
      }));
    },
    []
  );

  const value = useMemo<AppDataContextValue>(
    () => ({
      ...state,
      refresh,
      ensureLoaded,
      getVersionsCache,
      setVersionsCache: setVersionsCacheInternal,
    }),
    [state, refresh, ensureLoaded, getVersionsCache, setVersionsCacheInternal]
  );

  return (
    <AppDataContext.Provider value={value}>{children}</AppDataContext.Provider>
  );
}
