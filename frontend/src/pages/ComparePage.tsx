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

import { ReactNode, useMemo, useState } from 'react';
import {
  Autocomplete,
  Box,
  Card,
  Container,
  Link,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@wso2/oxygen-ui';
import { Link as RouterLink, useSearchParams } from 'react-router-dom';
import { apiClient } from '@/lib/apiClient';
import { MAX_COMPARE_MODELS, ROUTES } from '@/lib/constants';
import { Model } from '@/lib/types';
import {
  formatTokens,
  formatUsd,
  toModelRef,
  parseModelRef,
  toPricePerMillion,
  getPricingNumber,
  routes,
} from '@/lib/utils';
import { Breadcrumb } from '@/components/nav/Breadcrumb';
import { HeroBackground } from '@/components/common/HeroBackground';
import { EmptyState } from '@/components/common/EmptyState';
import { ErrorDisplay } from '@/components/common/ErrorDisplay';
import { LoadingSkeleton } from '@/components/common/LoadingSkeleton';
import { StatusChip } from '@/components/models/StatusChip';
import { useAsyncData } from '@/hooks/data/useAsyncData';
import { useDebouncedValue } from '@/hooks/ui/useDebouncedValue';

interface CompareRow {
  label: string;
  render: (model: Model) => ReactNode;
  /** For price rows: the value compared to find the lowest */
  price?: (model: Model) => number | undefined;
}

const createPriceRow = (label: string, field: string): CompareRow => ({
  label,
  price: model => toPricePerMillion(getPricingNumber(model, field)),
  render: model => formatUsd(toPricePerMillion(getPricingNumber(model, field))),
});

const COMPARE_ROWS: CompareRow[] = [
  { label: 'Provider', render: model => model.provider },
  {
    label: 'Price status',
    render: model => <StatusChip status={model.status} />,
  },
  createPriceRow('Input', 'input_cost_per_token'),
  createPriceRow('Output', 'output_cost_per_token'),
  createPriceRow('Cached input', 'cache_read_input_token_cost'),
  createPriceRow('Batch input', 'input_cost_per_token_batches'),
  {
    label: 'Context window',
    render: model => formatTokens(getPricingNumber(model, 'max_input_tokens')),
  },
  {
    label: 'Max output tokens',
    render: model => formatTokens(getPricingNumber(model, 'max_output_tokens')),
  },
  { label: 'Retires', render: model => model.deprecationDate ?? '—' },
];

/** Searches the Hub and keeps the picked models in the URL, so a comparison can be shared. */
function ModelPicker({
  picked,
  onChange,
}: {
  picked: string[];
  onChange: (next: string[]) => void;
}) {
  const [search, setSearch] = useState('');
  const { value: debouncedSearch } = useDebouncedValue(search);

  const { data, loading } = useAsyncData(
    () => apiClient.listModels({ search: debouncedSearch.trim(), limit: 20 }),
    [debouncedSearch],
    { immediate: true }
  );

  const options = useMemo(
    () => [...new Set([...picked, ...(data?.data ?? []).map(toModelRef)])],
    [picked, data]
  );

  return (
    <Autocomplete
      multiple
      disableCloseOnSelect
      options={options}
      value={picked}
      // The Hub already filtered the options by the search text
      filterOptions={all => all}
      loading={loading}
      getOptionDisabled={option =>
        picked.length >= MAX_COMPARE_MODELS && !picked.includes(option)
      }
      onChange={(_, next) => onChange(next.slice(0, MAX_COMPARE_MODELS))}
      onInputChange={(_, value, reason) => {
        if (reason === 'input') setSearch(value);
      }}
      renderInput={inputProps => (
        <TextField {...inputProps} label="Add models to compare" />
      )}
      sx={{ maxWidth: 720 }}
    />
  );
}

export function ComparePage() {
  const [searchParams, setSearchParams] = useSearchParams();

  // The picked models live in the URL as repeated "m=provider/name"
  const picked = useMemo(
    () =>
      searchParams
        .getAll('m')
        .filter(ref => parseModelRef(ref) !== undefined)
        .slice(0, MAX_COMPARE_MODELS),
    [searchParams]
  );
  const pickedKey = picked.join('|');

  const setPicked = (next: string[]) =>
    setSearchParams({ m: next }, { replace: true });

  const {
    data: models,
    loading,
    error,
  } = useAsyncData(
    () =>
      Promise.all(
        picked.map(ref => {
          const { provider, name } = parseModelRef(ref)!;
          return apiClient
            .getModel(provider, name)
            .then(response => response.data);
        })
      ),
    [pickedKey],
    { immediate: picked.length >= 2 }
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
            { label: 'Compare', path: ROUTES.COMPARE, current: true },
          ]}
        />

        <Box sx={{ mt: 3, mb: 3 }}>
          <Typography variant="h2" component="h1" fontWeight={700} mb={1}>
            Compare models
          </Typography>
          <Typography color="text.secondary">
            Prices per million tokens, in US dollars. The lowest price in each
            row is marked.
          </Typography>
        </Box>

        <Box sx={{ mb: 3 }}>
          <ModelPicker picked={picked} onChange={setPicked} />
        </Box>

        {picked.length < 2 && (
          <EmptyState
            title="Pick models to compare"
            description={`Pick two to ${MAX_COMPARE_MODELS} models above to compare them here.`}
          />
        )}

        {picked.length >= 2 && loading && <LoadingSkeleton variant="text" />}

        {picked.length >= 2 && error && !loading && (
          <ErrorDisplay
            error={
              error.status === 404
                ? 'One of the picked models is no longer in the Hub.'
                : error
            }
            title="Error loading models"
            variant="standard"
            severity="error"
          />
        )}

        {picked.length >= 2 && !loading && !error && models && (
          <CompareTable models={models} />
        )}
      </Container>
    </>
  );
}

function CompareTable({ models }: { models: Model[] }) {
  return (
    <TableContainer component={Card} variant="outlined">
      <Table>
        <TableHead>
          <TableRow>
            <TableCell />
            {models.map(model => (
              <TableCell key={toModelRef(model)}>
                <Link
                  component={RouterLink}
                  to={routes.modelDetail(model.provider, model.name)}
                  underline="hover"
                >
                  <Typography variant="subtitle2" component="span">
                    {model.name}
                  </Typography>
                </Link>
              </TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {COMPARE_ROWS.map(row => {
            const prices = row.price ? models.map(row.price) : [];
            const knownPrices = prices.filter(
              (value): value is number => value !== undefined
            );
            const lowest =
              knownPrices.length > 1 ? Math.min(...knownPrices) : undefined;
            return (
              <TableRow key={row.label}>
                <TableCell component="th" scope="row">
                  {row.label}
                </TableCell>
                {models.map((model, index) => {
                  const isLowest =
                    lowest !== undefined && prices[index] === lowest;
                  return (
                    <TableCell
                      key={toModelRef(model)}
                      sx={{ fontWeight: isLowest ? 600 : undefined }}
                    >
                      {row.render(model)}
                      {isLowest && (
                        <Typography
                          component="span"
                          variant="caption"
                          color="success.main"
                          sx={{ ml: 1 }}
                        >
                          lowest
                        </Typography>
                      )}
                    </TableCell>
                  );
                })}
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
