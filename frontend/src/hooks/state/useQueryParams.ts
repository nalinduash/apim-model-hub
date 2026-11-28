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

import { useNavigate, useLocation } from 'react-router-dom';
import { useMemo, useCallback } from 'react';
import { FilterState } from '@/lib/types';
import { paramsToFilterState, updateUrlParams } from '@/lib/utils';
import { PAGINATION_DEFAULTS } from '@/lib/constants';

interface UseQueryParamsReturn {
  filters: FilterState;
  updateFilters: (newFilters: Partial<FilterState>) => void;
  resetFilters: () => void;
  searchParams: URLSearchParams;
}

/**
 * Hook for managing URL query parameters as React state
 */
export function useQueryParams(): UseQueryParamsReturn {
  const navigate = useNavigate();
  const location = useLocation();

  const searchParams = useMemo(() => {
    return new URLSearchParams(location.search);
  }, [location.search]);

  const filters = useMemo(() => {
    return paramsToFilterState(searchParams);
  }, [searchParams]);

  const updateFilters = useCallback(
    (newFilters: Partial<FilterState>) => {
      const updatedFilters: FilterState = {
        ...filters,
        ...newFilters,
        // Reset offset when other filters change (except when explicitly updating offset)
        offset: 'offset' in newFilters ? newFilters.offset || 0 : 0,
      };

      updateUrlParams(updatedFilters, navigate, location.pathname);
    },
    [filters, navigate, location.pathname]
  );

  const resetFilters = useCallback(() => {
    const defaultFilters: FilterState = {
      search: '',
      hostingTypes: [],
      outboundTemplates: [],
      offset: 0,
      limit: PAGINATION_DEFAULTS.LIMIT,
    };

    updateUrlParams(defaultFilters, navigate, location.pathname);
  }, [navigate, location.pathname]);

  return {
    filters,
    updateFilters,
    resetFilters,
    searchParams,
  };
}
