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
import {
  Box,
  Grid,
  MenuItem,
  Select,
  Skeleton,
  Typography,
} from '@wso2/oxygen-ui';
import type {
  Model,
  ModelSort,
  PaginationMeta,
  Provider,
  SortOrder,
} from '@/lib/types';
import { ModelCard } from './ModelCard';
import { ErrorDisplay } from '@/components/common/ErrorDisplay';
import { PaginationControls } from '@/components/common/PaginationControls';
import { EmptyState } from '@/components/common/EmptyState';

const SORT_OPTIONS: { sort: ModelSort; order: SortOrder; label: string }[] = [
  { sort: 'name', order: 'asc', label: 'Name (A to Z)' },
  { sort: 'name', order: 'desc', label: 'Name (Z to A)' },
  { sort: 'inputCost', order: 'asc', label: 'Input price (low to high)' },
  { sort: 'inputCost', order: 'desc', label: 'Input price (high to low)' },
  { sort: 'outputCost', order: 'asc', label: 'Output price (low to high)' },
  { sort: 'outputCost', order: 'desc', label: 'Output price (high to low)' },
  {
    sort: 'contextWindow',
    order: 'desc',
    label: 'Context window (large to small)',
  },
  {
    sort: 'contextWindow',
    order: 'asc',
    label: 'Context window (small to large)',
  },
];

interface ModelListProps {
  models: Model[];
  providers?: Provider[];
  isLoading: boolean;
  error?: Error | null;
  pagination?: PaginationMeta;
  sort: ModelSort;
  order: SortOrder;
  showProvider?: boolean;
  onSortChange: (sort: ModelSort, order: SortOrder) => void;
  onOffsetChange?: (offset: number) => void;
  onLimitChange?: (limit: number) => void;
  onClearFilters?: () => void;
}

/** The models as cards, with a sort menu and pages. Prices are per million tokens. */
export function ModelList({
  models,
  providers = [],
  isLoading,
  error,
  pagination,
  sort,
  order,
  showProvider = true,
  onSortChange,
  onOffsetChange,
  onLimitChange,
  onClearFilters,
}: ModelListProps) {
  // A model carries only its provider's name, so the icons come from the providers list
  const providersByName = useMemo(
    () =>
      new Map(
        providers.map(listedProvider => [listedProvider.name, listedProvider])
      ),
    [providers]
  );

  if (error) {
    return (
      <Box sx={{ py: 4 }}>
        <ErrorDisplay
          error={error}
          title="Error loading models"
          variant="standard"
          severity="error"
        />
      </Box>
    );
  }

  const hasResults = models.length > 0;

  return (
    <Box>
      <Box
        sx={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          flexWrap: 'wrap',
          gap: 2,
          mt: 2,
          mb: 2,
        }}
      >
        <Box>
          <Typography variant="h6" sx={{ fontWeight: 600 }}>
            {isLoading
              ? 'Loading models...'
              : `${pagination?.total ?? models.length} models`}
          </Typography>
          <Typography variant="caption" sx={{ color: 'text.secondary' }}>
            Prices per 1M tokens, in US dollars
          </Typography>
        </Box>

        <Select
          size="small"
          value={`${sort}:${order}`}
          onChange={event => {
            const [nextSort, nextOrder] = String(event.target.value).split(':');
            onSortChange(nextSort as ModelSort, nextOrder as SortOrder);
          }}
          inputProps={{ 'aria-label': 'Sort by' }}
          sx={{ minWidth: 260 }}
        >
          {SORT_OPTIONS.map(option => (
            <MenuItem
              key={`${option.sort}:${option.order}`}
              value={`${option.sort}:${option.order}`}
            >
              {option.label}
            </MenuItem>
          ))}
        </Select>
      </Box>

      {(isLoading || hasResults) && (
        <Grid
          container
          spacing={2}
          columns={{ xs: 1, md: 2, xl: 3 }}
          sx={{ alignContent: 'flex-start' }}
        >
          {!isLoading &&
            models.map(model => (
              <Grid size={1} key={`${model.provider}/${model.name}`}>
                <ModelCard
                  model={model}
                  provider={providersByName.get(model.provider)}
                  showProvider={showProvider}
                />
              </Grid>
            ))}

          {/* Skeletons */}
          {isLoading &&
            Array.from({ length: 6 }).map((_, index) => (
              <Grid size={1} key={`skeleton-${index}`}>
                <Skeleton variant="rounded" height={108} animation="wave" />
              </Grid>
            ))}
        </Grid>
      )}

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
      {pagination && hasResults && (
        <PaginationControls
          pagination={pagination}
          onOffsetChange={onOffsetChange}
          onLimitChange={onLimitChange}
        />
      )}
    </Box>
  );
}
