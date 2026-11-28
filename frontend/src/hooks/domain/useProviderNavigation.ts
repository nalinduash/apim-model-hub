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

import { useCallback } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';

interface UseProviderNavigationReturn {
  handleVersionChange: (version: string) => void;
}

/**
 * Hook for handling provider version navigation
 * Used by ProviderDetailPage for version switching via query params
 */
export function useProviderNavigation(
  latestVersion: string | undefined
): UseProviderNavigationReturn {
  const navigate = useNavigate();
  const location = useLocation();

  const handleVersionChange = useCallback(
    (version: string) => {
      const searchParams = new URLSearchParams(location.search);

      if (version === latestVersion) {
        // Remove version param for latest version
        searchParams.delete('version');
      } else {
        // Set version param for specific version
        searchParams.set('version', version);
      }

      const queryString = searchParams.toString();
      const newPath = queryString
        ? `${location.pathname}?${queryString}`
        : location.pathname;
      navigate(newPath);
    },
    [latestVersion, navigate, location]
  );

  return {
    handleVersionChange,
  };
}
