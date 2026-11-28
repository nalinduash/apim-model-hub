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
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Container,
  Grid,
  Link,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableRow,
  Typography,
  useMediaQuery,
} from '@wso2/oxygen-ui';
import { useTheme } from '@wso2/oxygen-ui';
import { Link as RouterLink, useParams } from 'react-router-dom';
import { apiClient } from '@/lib/apiClient';
import { MESSAGES, MODEL_STATUS_HINTS, ROUTES } from '@/lib/constants';
import { Model, Provider } from '@/lib/types';
import {
  toFieldLabel,
  formatTokens,
  formatUsd,
  toModelRef,
  toPricePerMillion,
  getPricingNumber,
  routes,
} from '@/lib/utils';
import { Breadcrumb } from '@/components/nav/Breadcrumb';
import { HeroBackground } from '@/components/common/HeroBackground';
import { ProviderAvatar } from '@/components/common/ProviderAvatar';
import { LoadingSkeleton } from '@/components/common/LoadingSkeleton';
import { ErrorDisplay } from '@/components/common/ErrorDisplay';
import { StatusChip } from '@/components/models/StatusChip';
import { useAsyncData } from '@/hooks/data/useAsyncData';

/** The model name may hold "/", so the route matches the rest of the path. */
export function ModelDetailPage() {
  const params = useParams();
  const provider = params.provider;
  const name = params['*'];

  if (!provider || !name) {
    return (
      <Container maxWidth="lg" sx={{ py: 4 }}>
        <ErrorDisplay
          error="Provider and model name are required."
          title="Invalid Model"
          variant="standard"
          severity="error"
        />
      </Container>
    );
  }

  return <ModelDetailContent providerName={provider} name={name} />;
}

function ModelDetailContent({
  providerName,
  name,
}: {
  providerName: string;
  name: string;
}) {
  const {
    data: modelResponse,
    loading: modelLoading,
    error: modelError,
  } = useAsyncData(
    () => apiClient.getModel(providerName, name),
    [providerName, name],
    { immediate: true, cacheKey: `model-${providerName}/${name}` }
  );

  // The provider gives the page its icon and display name
  const { data: providerResponse } = useAsyncData(
    () => apiClient.getProviderSummary(providerName),
    [providerName],
    { immediate: true, cacheKey: `provider-summary-${providerName}` }
  );

  const model = modelResponse?.data;
  const provider = providerResponse?.data;

  if (modelError && !modelLoading) {
    return (
      <Container maxWidth="lg" sx={{ py: 4 }}>
        <ErrorDisplay
          error={modelError}
          title={MESSAGES.MODEL_NOT_FOUND}
          variant="standard"
          severity="error"
        />
      </Container>
    );
  }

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
            { label: 'Models', path: ROUTES.MODELS },
            {
              label: name,
              path: routes.modelDetail(providerName, name),
              current: true,
            },
          ]}
        />

        {modelLoading && <LoadingSkeleton variant="detail" />}

        {!modelLoading && model && (
          <Stack spacing={3}>
            <ModelHeader model={model} provider={provider} />
            <ModelStats model={model} />
            <ModelPricing model={model} />
          </Stack>
        )}
      </Container>
    </>
  );
}

function ModelHeader({
  model,
  provider,
}: {
  model: Model;
  provider?: Provider;
}) {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const ICON_SIZE = isMobile ? 56 : 80;
  const providerDisplayName = provider?.displayName ?? model.provider;

  return (
    <Card variant="outlined">
      <CardContent
        sx={{
          p: { xs: 2.5, md: 4 },
          '&:last-child': { pb: { xs: 2.5, md: 4 } },
        }}
      >
        <Box
          sx={{
            display: 'flex',
            gap: 3,
            flexDirection: isMobile ? 'column' : 'row',
            alignItems: 'flex-start',
          }}
        >
          <ProviderAvatar
            name={providerDisplayName}
            src={provider ? apiClient.getIconUrl(provider) : undefined}
            alt={`${providerDisplayName} icon`}
            sx={{
              width: ICON_SIZE,
              height: ICON_SIZE,
              flexShrink: 0,
              fontWeight: 600,
              fontSize: isMobile ? '1.4rem' : '2rem',
            }}
          />

          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography
              variant={isMobile ? 'h3' : 'h2'}
              fontWeight={700}
              mb={0.75}
              sx={{ wordBreak: 'break-word' }}
            >
              {model.name}
            </Typography>

            <Box
              sx={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                flexWrap: 'wrap',
                gap: 2,
                mb: 1.25,
              }}
            >
              <Typography color="text.secondary">
                {'Served by '}
                <Link
                  component={RouterLink}
                  to={routes.providerDetail(model.provider)}
                >
                  {providerDisplayName}
                </Link>
              </Typography>
              <Button
                component={RouterLink}
                to={`${ROUTES.COMPARE}?${new URLSearchParams({ m: toModelRef(model) })}`}
                variant="contained"
              >
                Compare with other models
              </Button>
            </Box>

            <Stack direction="row" spacing={1} alignItems="center">
              <StatusChip status={model.status} />
              <Typography variant="body2" color="text.secondary">
                {MODEL_STATUS_HINTS[model.status]}
              </Typography>
            </Stack>

            {model.source && model.checkedOn && (
              <Typography variant="body2" mt={1.25}>
                {`Checked on ${model.checkedOn} against `}
                <Link
                  href={model.source}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  the provider&apos;s pricing page
                </Link>
                .
              </Typography>
            )}

            {model.deprecationDate && (
              <Alert severity="warning" sx={{ mt: 2 }}>
                {`The provider retires this model on ${model.deprecationDate}.`}
                {model.successor && (
                  <>
                    {' Its successor is '}
                    <Link
                      component={RouterLink}
                      to={routes.modelDetail(model.provider, model.successor)}
                    >
                      {model.successor}
                    </Link>
                    .
                  </>
                )}
              </Alert>
            )}
          </Box>
        </Box>
      </CardContent>
    </Card>
  );
}

function ModelStats({ model }: { model: Model }) {
  const stats = [
    {
      label: 'Input / 1M tokens',
      value: formatUsd(
        toPricePerMillion(getPricingNumber(model, 'input_cost_per_token'))
      ),
    },
    {
      label: 'Output / 1M tokens',
      value: formatUsd(
        toPricePerMillion(getPricingNumber(model, 'output_cost_per_token'))
      ),
    },
    {
      label: 'Context window',
      value: formatTokens(getPricingNumber(model, 'max_input_tokens')),
    },
    {
      label: 'Max output tokens',
      value: formatTokens(getPricingNumber(model, 'max_output_tokens')),
    },
  ];

  return (
    <Grid container spacing={2}>
      {stats.map(stat => (
        <Grid key={stat.label} size={{ xs: 6, md: 3 }}>
          <Card variant="outlined">
            <CardContent sx={{ '&:last-child': { pb: 2 } }}>
              <Typography variant="caption" color="text.secondary">
                {stat.label}
              </Typography>
              <Typography variant="h5" fontWeight={700}>
                {stat.value}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
      ))}
    </Grid>
  );
}

function ModelPricing({ model }: { model: Model }) {
  return (
    <Card variant="outlined">
      <CardContent sx={{ p: { xs: 2.5, md: 4 } }}>
        <Typography variant="h5" component="h2" fontWeight={600}>
          All pricing fields
        </Typography>
        <Typography variant="body2" color="text.secondary" mb={2}>
          As the llm-cost policy reads them from the gateway pricing file.
          Prices are in US dollars.
        </Typography>
        <Box sx={{ overflowX: 'auto' }}>
          <Table size="small">
            <TableBody>
              {Object.entries(model.pricing)
                .sort(([a], [b]) => a.localeCompare(b))
                .map(([field, value]) => (
                  <TableRow key={field}>
                    <TableCell>{toFieldLabel(field)}</TableCell>
                    <TableCell>
                      <code>{field}</code>
                    </TableCell>
                    <TableCell align="right">
                      {/* Values are shown as text; nested maps as JSON */}
                      {typeof value === 'object'
                        ? JSON.stringify(value)
                        : String(value)}
                    </TableCell>
                  </TableRow>
                ))}
            </TableBody>
          </Table>
        </Box>
      </CardContent>
    </Card>
  );
}
