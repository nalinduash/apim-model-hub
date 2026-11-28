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
  Box,
  Card,
  CardContent,
  Stack,
  Typography,
  IconButton,
  Divider,
  Tooltip,
  Skeleton,
  Grid,
  useMediaQuery,
} from '@wso2/oxygen-ui';
import { LayoutGrid, List } from '@wso2/oxygen-ui-icons-react';
import { useTheme } from '@wso2/oxygen-ui';
import type { Provider, ViewMode, PaginationMeta } from '@/lib/types';
import { ProviderCard } from './ProviderCard';
import { useLocalStorage } from '@/hooks/state/useLocalStorage';
import { ErrorDisplay } from '@/components/common/ErrorDisplay';
import { PaginationControls } from '@/components/common/PaginationControls';
import { EmptyState } from '@/components/common/EmptyState';

interface ProviderListProps {
  providers: Provider[];
  isLoading: boolean;
  error?: Error | null;
  pagination?: PaginationMeta;
  onOffsetChange?: (offset: number) => void;
  onLimitChange?: (limit: number) => void;
  onClearFilters?: () => void;
}

export function ProviderList({
  providers,
  isLoading,
  error,
  pagination,
  onOffsetChange,
  onLimitChange,
  onClearFilters,
}: ProviderListProps) {
  const { value: viewMode, setValue: setViewMode } = useLocalStorage<ViewMode>(
    'providerListViewMode',
    'grid'
  );
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));

  if (error) {
    return (
      <Box sx={{ py: 4 }}>
        <ErrorDisplay
          error={error}
          title="Error loading providers"
          variant="standard"
          severity="error"
        />
      </Box>
    );
  }

  const hasResults = providers.length > 0;
  const totalPages = pagination
    ? Math.ceil(pagination.total / pagination.limit)
    : 0;
  const showPagination = pagination && (totalPages > 1 || hasResults);

  return (
    <Box>
      <Box
        sx={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          mt: 2,
          mb: 2,
        }}
      >
        <Typography variant="h6" sx={{ fontWeight: 600 }}>
          {isLoading
            ? 'Loading providers...'
            : pagination
              ? `${pagination.total} providers`
              : `${providers.length} providers`}
        </Typography>

        {!isMobile && (
          <Stack
            direction="row"
            spacing={1}
            alignItems="center"
            divider={
              <Divider
                orientation="vertical"
                flexItem
                sx={{ opacity: 0.4, my: 0.5 }}
              />
            }
          >
            <Tooltip title="Grid view">
              <IconButton
                onClick={() => setViewMode('grid')}
                color={viewMode === 'grid' ? 'primary' : 'default'}
                size="small"
              >
                <LayoutGrid />
              </IconButton>
            </Tooltip>
            <Tooltip title="List view">
              <IconButton
                onClick={() => setViewMode('list')}
                color={viewMode === 'list' ? 'primary' : 'default'}
                size="small"
              >
                <List />
              </IconButton>
            </Tooltip>
          </Stack>
        )}
      </Box>
      {(isLoading || hasResults) &&
        (!isMobile && viewMode === 'grid' ? (
          <Grid
            container
            spacing={{ xs: 3, sm: 4, md: 3, lg: 3, xl: 3 }}
            columns={{ xs: 1, sm: 2, md: 4, lg: 4, xl: 4 }}
            sx={{
              minHeight: providers.length === 0 ? '400px' : 'auto',
              alignContent: 'flex-start',
              '& .MuiGrid-item': {
                display: 'flex',
                '& > *': {
                  width: '100%',
                },
              },
            }}
          >
            {providers.map(provider => (
              <Grid size={1} key={provider.name}>
                <ProviderCard provider={provider} viewMode={viewMode} />
              </Grid>
            ))}

            {/* Skeletons */}
            {isLoading &&
              Array.from({
                length:
                  providers.length === 0
                    ? 8
                    : Math.max(8 - providers.length, 0),
              }).map((_, index) => (
                <Grid size={1} key={`skeleton-${index}`}>
                  <Card
                    sx={{
                      height: '100%',
                      opacity: isLoading ? 1 : 0,
                      transition: 'opacity 0.3s ease-in-out',
                    }}
                  >
                    <CardContent>
                      <Stack spacing={2}>
                        <Box
                          sx={{ display: 'flex', alignItems: 'center', gap: 2 }}
                        >
                          <Skeleton
                            variant="rectangular"
                            width={48}
                            height={48}
                            animation="wave"
                          />
                          <Box sx={{ flex: 1 }}>
                            <Skeleton
                              variant="text"
                              width="70%"
                              animation="wave"
                            />
                            <Skeleton
                              variant="text"
                              width="50%"
                              animation="wave"
                            />
                          </Box>
                        </Box>
                        <Skeleton
                          variant="text"
                          width="100%"
                          animation="wave"
                        />
                        <Skeleton variant="text" width="85%" animation="wave" />
                        <Skeleton variant="text" width="60%" animation="wave" />
                        <Box sx={{ display: 'flex', gap: 1, mt: 'auto' }}>
                          <Skeleton
                            variant="rectangular"
                            width={60}
                            height={24}
                            animation="wave"
                          />
                          <Skeleton
                            variant="rectangular"
                            width={80}
                            height={24}
                            animation="wave"
                          />
                        </Box>
                      </Stack>
                    </CardContent>
                  </Card>
                </Grid>
              ))}
          </Grid>
        ) : (
          <Stack spacing={2}>
            {/* Render actual providers */}
            {providers.map(provider => (
              <ProviderCard
                key={provider.name}
                provider={provider}
                viewMode="list"
              />
            ))}

            {/* Skeletons */}
            {isLoading &&
              Array.from({
                length:
                  providers.length === 0
                    ? 6
                    : Math.max(6 - providers.length, 0),
              }).map((_, index) => (
                <Card
                  key={`skeleton-${index}`}
                  sx={{
                    p: 2,
                    opacity: isLoading ? 1 : 0,
                    transition: 'opacity 0.3s ease-in-out',
                  }}
                >
                  <Stack spacing={1}>
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                      <Skeleton
                        variant="rectangular"
                        width={40}
                        height={40}
                        animation="wave"
                      />
                      <Box sx={{ flex: 1 }}>
                        <Skeleton variant="text" width="50%" animation="wave" />
                        <Skeleton variant="text" width="30%" animation="wave" />
                      </Box>
                    </Box>
                    <Skeleton variant="text" width="90%" animation="wave" />
                    <Box sx={{ display: 'flex', gap: 1 }}>
                      <Skeleton
                        variant="rectangular"
                        width={60}
                        height={20}
                        animation="wave"
                      />
                      <Skeleton
                        variant="rectangular"
                        width={80}
                        height={20}
                        animation="wave"
                      />
                    </Box>
                  </Stack>
                </Card>
              ))}
          </Stack>
        ))}

      {/* Empty State - only show when not loading and no results */}
      {!isLoading && !hasResults && (
        <EmptyState
          variant="search"
          action={
            onClearFilters
              ? {
                  label: 'Clear Filters',
                  onClick: onClearFilters,
                  variant: 'outlined',
                }
              : undefined
          }
        />
      )}

      {/* Pagination */}
      {showPagination && (
        <PaginationControls
          pagination={pagination}
          onOffsetChange={onOffsetChange}
          onLimitChange={onLimitChange}
        />
      )}
    </Box>
  );
}
