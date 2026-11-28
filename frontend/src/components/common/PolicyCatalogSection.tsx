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

import { useMemo, useCallback, useEffect } from 'react';
import { Box, Container, Grid, useMediaQuery } from '@wso2/oxygen-ui';
import { useTheme } from '@wso2/oxygen-ui';
import { useQueryParams } from '@/hooks/state/useQueryParams';
import { useAsyncData } from '@/hooks/data/useAsyncData';
import { useAppData } from '@/contexts/AppDataContext';

import { apiClient } from '@/lib/apiClient';
import { filterStateToParams } from '@/lib/utils';

import { SearchInput } from '@/components/common/SearchInput';
import { PolicyList } from '@/components/policies/PolicyList';
import { FilterPanel } from '@/components/policies/FilterPanel';

type Props = {
  /** If you want the search input to appear inside this section (useful for HomePage). */
  showSearchBar?: boolean;
};

export function PolicyCatalogSection({ showSearchBar = false }: Props) {
  const { filters, updateFilters, resetFilters } = useQueryParams();
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const { categories, providers, ensureLoaded } = useAppData();

  useEffect(() => {
    ensureLoaded();
  }, [ensureLoaded]);

  const {
    data: policiesResponse,
    loading: policiesLoading,
    error: policiesError,
  } = useAsyncData(
    () => {
      const params = filterStateToParams(filters);
      return apiClient.listPolicies(params);
    },
    [filters],
    { immediate: true }
  );

  const policies = policiesResponse?.data ?? [];
  const pagination = policiesResponse?.pagination;

  const filterOptions = useMemo(
    () => ({
      categories,
      providers,
    }),
    [categories, providers]
  );

  const handleOffsetChange = useCallback(
    (offset: number) => updateFilters({ offset }),
    [updateFilters]
  );

  const handleLimitChange = useCallback(
    (limit: number) => updateFilters({ limit, offset: 0 }),
    [updateFilters]
  );

  const handleSearchChange = useCallback(
    (search: string) => updateFilters({ search, offset: 0 }),
    [updateFilters]
  );

  const handleFilterChange = useCallback(
    (newFilters: Partial<typeof filters>) => updateFilters(newFilters),
    [updateFilters]
  );

  return (
    <Box sx={{ flex: 1, py: 4 }}>
      {/* Main Content Grid */}
      <Container
        maxWidth={false}
        sx={{ maxWidth: '1600px', mx: 'auto', px: { xs: 2, sm: 3, md: 4 } }}
      >
        <Grid
          container
          spacing={{ xs: 3, md: 4 }}
          columns={{ xs: 1, lg: 12 }}
          sx={{ minHeight: '60vh' }}
        >
          {/* Filter Sidebar */}
          <Grid size={{ xs: 1, lg: 3 }}>
            <Box
              sx={{
                position: { lg: 'sticky' },
                top: '2rem',
                maxHeight: { lg: 'calc(100vh - 200px)' },
                overflowY: { lg: 'auto' },
                borderRight: { lg: '1px solid' },
                borderColor: 'divider',
              }}
            >
              <FilterPanel
                filters={filters}
                availableCategories={filterOptions.categories.filter(
                  (cat): cat is string => cat !== undefined
                )}
                availableProviders={filterOptions.providers}
                onChange={handleFilterChange}
                isLoading={policiesLoading}
              />
            </Box>
          </Grid>

          {/* Policy List */}
          <Grid size={{ xs: 1, lg: 9 }}>
            {showSearchBar && (
              <SearchInput
                value={filters.search}
                onChange={handleSearchChange}
                placeholder={
                  isMobile
                    ? 'Search policies'
                    : 'Search policies by name, description, or category...'
                }
                size="medium"
              />
            )}
            <PolicyList
              policies={policies}
              isLoading={policiesLoading}
              error={policiesError}
              pagination={pagination}
              onOffsetChange={handleOffsetChange}
              onLimitChange={handleLimitChange}
              onClearFilters={resetFilters}
            />
          </Grid>
        </Grid>
      </Container>
    </Box>
  );
}
