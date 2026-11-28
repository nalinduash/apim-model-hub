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
import {
  Box,
  Container,
  MenuItem,
  Select,
  Stack,
  Typography,
} from '@wso2/oxygen-ui';
import { useSearchParams } from 'react-router-dom';
import { apiClient } from '@/lib/apiClient';
import {
  MODEL_STATUSES,
  MODEL_STATUS_LABELS,
  PAGINATION_DEFAULTS,
  ROUTES,
} from '@/lib/constants';
import { ModelSort, SortOrder } from '@/lib/types';
import { Breadcrumb } from '@/components/nav/Breadcrumb';
import { HeroBackground } from '@/components/common/HeroBackground';
import { SearchInput } from '@/components/common/SearchInput';
import { ModelList } from '@/components/models/ModelList';
import { useAsyncData } from '@/hooks/data/useAsyncData';

const MODEL_SORTS: ModelSort[] = [
  'name',
  'inputCost',
  'outputCost',
  'contextWindow',
];

export function ModelsPage() {
  const [searchParams, setSearchParams] = useSearchParams();

  // The filters live in the URL, so a filtered list can be shared
  const search = searchParams.get('search') ?? '';
  const provider = searchParams.get('provider') ?? '';
  const status = searchParams.get('status') ?? '';
  const sortParam = searchParams.get('sort') as ModelSort | null;
  const sort: ModelSort =
    sortParam && MODEL_SORTS.includes(sortParam) ? sortParam : 'name';
  const order: SortOrder =
    searchParams.get('order') === 'desc' ? 'desc' : 'asc';
  const offset = Math.max(0, Number(searchParams.get('offset')) || 0);
  const limit = Math.min(
    Math.max(1, Number(searchParams.get('limit')) || PAGINATION_DEFAULTS.LIMIT),
    PAGINATION_DEFAULTS.MAX_LIMIT
  );

  // Any filter change goes back to the first page
  const updateParams = useCallback(
    (changes: Record<string, string>, keepOffset = false) => {
      setSearchParams(
        prev => {
          const next = new URLSearchParams(prev);
          Object.entries(changes).forEach(([key, value]) => {
            if (value) next.set(key, value);
            else next.delete(key);
          });
          if (!keepOffset && !('offset' in changes)) next.delete('offset');
          return next;
        },
        { replace: true }
      );
    },
    [setSearchParams]
  );

  // The providers list fills the provider filter and gives the model cards their icons
  const { data: providersResponse } = useAsyncData(
    () => apiClient.listProviders({ limit: PAGINATION_DEFAULTS.MAX_LIMIT }),
    [],
    { immediate: true, cacheKey: 'model-providers' }
  );
  const providers = providersResponse?.data ?? [];

  const {
    data: modelsResponse,
    loading: modelsLoading,
    error: modelsError,
  } = useAsyncData(
    () =>
      apiClient.listModels({
        search: search.trim(),
        provider,
        status,
        sort,
        order,
        offset,
        limit,
      }),
    [search, provider, status, sort, order, offset, limit],
    { immediate: true }
  );

  return (
    <>
      <HeroBackground variant="page" />
      <Container
        maxWidth={false}
        sx={{
          maxWidth: '1600px',
          mx: 'auto',
          px: { xs: 2, sm: 3, md: 4 },
          py: 4,
          position: 'relative',
          zIndex: 1,
        }}
      >
        <Breadcrumb
          items={[
            { label: 'Model Hub', path: ROUTES.HOME },
            { label: 'Models', path: ROUTES.MODELS, current: true },
          ]}
        />

        <Box sx={{ mt: 3, mb: 3 }}>
          <Typography variant="h2" component="h1" fontWeight={700} mb={1}>
            Models
          </Typography>
          <Typography color="text.secondary">
            Prices and limits for the models of every provider in the Hub.
          </Typography>
        </Box>

        <Stack
          direction={{ xs: 'column', md: 'row' }}
          spacing={2}
          alignItems={{ md: 'center' }}
        >
          <Box sx={{ flex: 1 }}>
            <SearchInput
              value={search}
              onChange={value => updateParams({ search: value })}
              placeholder="Search models by name..."
              size="medium"
            />
          </Box>
          <Select
            value={provider}
            displayEmpty
            onChange={event =>
              updateParams({ provider: String(event.target.value) })
            }
            inputProps={{ 'aria-label': 'Provider' }}
            sx={{ minWidth: 220 }}
          >
            <MenuItem value="">Any provider</MenuItem>
            {/* Keeps the filter from the URL valid while the providers load */}
            {provider && !providers.some(p => p.name === provider) && (
              <MenuItem value={provider}>{provider}</MenuItem>
            )}
            {providers.map(p => (
              <MenuItem key={p.name} value={p.name}>
                {p.displayName}
              </MenuItem>
            ))}
          </Select>
          <Select
            value={status}
            displayEmpty
            onChange={event =>
              updateParams({ status: String(event.target.value) })
            }
            inputProps={{ 'aria-label': 'Price status' }}
            sx={{ minWidth: 200 }}
          >
            <MenuItem value="">Any price status</MenuItem>
            {MODEL_STATUSES.map(value => (
              <MenuItem key={value} value={value}>
                {MODEL_STATUS_LABELS[value]}
              </MenuItem>
            ))}
          </Select>
        </Stack>

        <ModelList
          models={modelsResponse?.data ?? []}
          providers={providers}
          isLoading={modelsLoading}
          error={modelsError}
          pagination={modelsResponse?.pagination}
          sort={sort}
          order={order}
          onSortChange={(nextSort, nextOrder) =>
            updateParams({ sort: nextSort, order: nextOrder })
          }
          onOffsetChange={next =>
            updateParams({ offset: next ? String(next) : '' }, true)
          }
          onLimitChange={next => updateParams({ limit: String(next) })}
          onClearFilters={() => setSearchParams({}, { replace: true })}
        />
      </Container>
    </>
  );
}
