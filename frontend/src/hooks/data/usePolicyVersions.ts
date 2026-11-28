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

import { useMemo } from 'react';
import { useAsyncData } from './useAsyncData';
import { useAppData } from '@/contexts/AppDataContext';
import { apiClient } from '@/lib/apiClient';
import { Policy, PaginatedResponse } from '@/lib/types';
import { PAGINATION_DEFAULTS } from '@/lib/constants';

interface UsePolicyVersionsReturn {
  versions: Policy[];
  latestVersion: string | undefined;
  versionsLoading: boolean;
  versionsError: Error | null;
}

/**
 * Hook for fetching and managing policy versions with caching
 * Used by PolicyDetailPage
 */
export function usePolicyVersions(policyName: string): UsePolicyVersionsReturn {
  const { getVersionsCache, setVersionsCache } = useAppData();

  // Fetch policy versions with caching
  const {
    data: versionsResponse,
    loading: versionsLoading,
    error: versionsError,
  } = useAsyncData<PaginatedResponse<Policy[]>>(
    async () => {
      // Check cache first
      const cached = getVersionsCache(policyName);
      if (cached) {
        return {
          count: cached.length,
          data: cached,
          pagination: { offset: 0, limit: cached.length, total: cached.length },
          meta: { trace_id: '', timestamp: '', request_id: '' },
        };
      }

      // Fetch from API
      const response = await apiClient.listPolicyVersions(policyName, {
        limit: PAGINATION_DEFAULTS.MAX_LIMIT,
      });

      // Cache the versions
      if (response.data) {
        setVersionsCache(policyName, response.data);
      }

      return response;
    },
    [policyName, getVersionsCache, setVersionsCache],
    { immediate: true, cacheKey: `versions-${policyName}` }
  );

  // Derive versions array
  const versions = useMemo(
    () => versionsResponse?.data || [],
    [versionsResponse]
  );

  // Find latest version
  const latestVersion = useMemo(
    () =>
      versions.find((v: Policy) => v.isLatest)?.version || versions[0]?.version,
    [versions]
  );

  return {
    versions,
    latestVersion,
    versionsLoading,
    versionsError: versionsError || null,
  };
}
