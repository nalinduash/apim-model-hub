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

import { useState, useMemo, useCallback, ReactNode } from 'react';
import { Box, Card, Paper, Alert, Typography, Link } from '@wso2/oxygen-ui';
import { ModelSort, Provider, SortOrder } from '@/lib/types';
import { MESSAGES, PAGINATION_DEFAULTS } from '@/lib/constants';
import { apiClient } from '@/lib/apiClient';
import { capitalize } from '@/lib/utils';
import { Tabs } from '@/components/nav/Tabs';
import { MarkdownRenderer } from '@/components/common/MarkdownRenderer';
import { LoadingSkeleton } from '@/components/common/LoadingSkeleton';
import { ModelList } from '@/components/models/ModelList';
import { useAsyncData } from '@/hooks/data/useAsyncData';

type ProviderTab =
  'overview' | 'models' | 'definition' | 'gatewayTemplate' | 'platformTemplate';

interface ProviderTabViewProps {
  provider: Provider;
}

export function ProviderTabView({ provider }: ProviderTabViewProps) {
  const [currentTab, setCurrentTab] = useState<ProviderTab>('overview');

  // Event handlers
  const handleTabChange = useCallback((tab: string) => {
    setCurrentTab(tab as ProviderTab);
  }, []);

  const tabs = useMemo(
    () => [
      { label: 'Overview', value: 'overview' },
      { label: `Models (${provider.modelCount})`, value: 'models' },
      { label: 'Definition', value: 'definition' },
      { label: 'Gateway Template', value: 'gatewayTemplate' },
      { label: 'Platform Template', value: 'platformTemplate' },
    ],
    [provider.modelCount]
  );

  return (
    <Box>
      <Card
        variant="outlined"
        sx={{
          px: 1,
          borderBottom: 0,
          borderBottomLeftRadius: 0,
          borderBottomRightRadius: 0,
        }}
      >
        <Tabs
          value={currentTab}
          onChange={handleTabChange}
          items={tabs}
          variant="scrollable"
        />
      </Card>

      <Paper
        id="provider-details"
        variant="outlined"
        sx={{
          minHeight: 400,
          p: 0,
          overflow: 'hidden',
          minWidth: 0,
          // Sits flush under the tab row
          borderTop: 0,
          borderTopLeftRadius: 0,
          borderTopRightRadius: 0,
        }}
      >
        <Box sx={{ p: 4 }}>
          {currentTab === 'overview' && (
            <ProviderOverview provider={provider} />
          )}
          {currentTab === 'models' && <ProviderModels provider={provider} />}
          {currentTab !== 'overview' && currentTab !== 'models' && (
            <ProviderDocument provider={provider} document={currentTab} />
          )}
        </Box>
      </Paper>
    </Box>
  );
}

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Box
      sx={{
        display: 'grid',
        gridTemplateColumns: { xs: '1fr', sm: '200px 1fr' },
        gap: 1,
        py: 1,
      }}
    >
      <Typography variant="body2" color="text.secondary">
        {label}
      </Typography>
      <Typography
        variant="body2"
        component="div"
        sx={{ wordBreak: 'break-word' }}
      >
        {children}
      </Typography>
    </Box>
  );
}

/** How to reach the provider, and how to use it from AI Workspace or a gateway. */
function ProviderOverview({ provider }: { provider: Provider }) {
  const openapiSpecUrl = provider.links?.openapiSpecUrl;

  return (
    <Box>
      <Typography variant="h5" component="h2" fontWeight={600} mb={1}>
        Connection
      </Typography>
      <Field label="Default URL">
        {provider.defaultUrl ? (
          <code>{provider.defaultUrl}</code>
        ) : (
          'None. You supply the URL of your own deployment.'
        )}
      </Field>
      <Field label="API key header">
        {provider.auth?.header ? (
          <code>{`${provider.auth.header}: ${provider.auth.valuePrefix ?? ''}YOUR_API_KEY`}</code>
        ) : (
          'None'
        )}
      </Field>
      <Field label="Outbound template">{provider.outboundTemplate}</Field>
      <Field label="Hosting">{capitalize(provider.hosting)}</Field>
      {provider.certification && (
        <Field label="Certification">
          {capitalize(provider.certification.level)}
          {provider.certification.since &&
            ` since ${provider.certification.since}`}
        </Field>
      )}
      {openapiSpecUrl && (
        <Field label="OpenAPI specification">
          <Link href={openapiSpecUrl} target="_blank" rel="noopener noreferrer">
            {openapiSpecUrl}
          </Link>
        </Field>
      )}

      <Typography variant="h5" component="h2" fontWeight={600} mt={4} mb={1}>
        Use it
      </Typography>
      <Typography variant="body2" mb={1}>
        {`In AI Workspace, open Add Provider and pick ${provider.displayName}. The Hub entry becomes a provider template in your organization.`}
      </Typography>
      <Typography variant="body2">
        On a standalone gateway, create the template from the Gateway Template
        tab with the gateway&apos;s REST API (POST /llm-provider-templates).
      </Typography>
    </Box>
  );
}

/** The models of the provider's latest version. */
function ProviderModels({ provider }: { provider: Provider }) {
  const [sort, setSort] = useState<ModelSort>('name');
  const [order, setOrder] = useState<SortOrder>('asc');
  const [offset, setOffset] = useState(0);
  const [limit, setLimit] = useState<number>(PAGINATION_DEFAULTS.LIMIT);

  const { data, loading, error } = useAsyncData(
    () =>
      apiClient.listModels({
        provider: provider.name,
        sort,
        order,
        offset,
        limit,
      }),
    [provider.name, sort, order, offset, limit],
    { immediate: provider.modelCount > 0 }
  );

  if (provider.modelCount === 0) {
    return (
      <Alert severity="info">
        A self-hosted server runs whatever model you load, at your own cost, so
        the Hub lists none. Add your own model entries with your own prices.
      </Alert>
    );
  }

  return (
    <ModelList
      models={data?.data ?? []}
      providers={[provider]}
      isLoading={loading}
      error={error}
      pagination={data?.pagination}
      sort={sort}
      order={order}
      showProvider={false}
      onSortChange={(nextSort, nextOrder) => {
        setSort(nextSort);
        setOrder(nextOrder);
        setOffset(0);
      }}
      onOffsetChange={setOffset}
      onLimitChange={nextLimit => {
        setLimit(nextLimit);
        setOffset(0);
      }}
    />
  );
}

const DOCUMENTS = {
  definition: { language: 'yaml', fetch: apiClient.getProviderDefinition },
  gatewayTemplate: {
    language: 'yaml',
    fetch: apiClient.getProviderGatewayTemplate,
  },
  platformTemplate: {
    language: 'json',
    fetch: apiClient.getProviderPlatformTemplate,
  },
} as const;

/** A document of the provider version (its definition or a template), shown as code. */
function ProviderDocument({
  provider,
  document,
}: {
  provider: Provider;
  document: keyof typeof DOCUMENTS;
}) {
  const { language, fetch: fetchDocument } = DOCUMENTS[document];

  const { data, loading, error } = useAsyncData(
    () => fetchDocument.call(apiClient, provider.name, provider.version),
    [provider.name, provider.version, document],
    {
      immediate: true,
      cacheKey: `${document}-${provider.name}-${provider.version}`,
    }
  );

  if (loading) {
    return <LoadingSkeleton variant="text" count={8} />;
  }

  if (error) {
    return (
      <Alert severity={error.status === 404 ? 'info' : 'error'}>
        <Typography variant="h6" gutterBottom>
          {error.status === 404
            ? MESSAGES.TEMPLATE_NOT_AVAILABLE
            : MESSAGES.ERROR_LOADING_DETAILS}
        </Typography>
        <Typography variant="body2">{error.message}</Typography>
      </Alert>
    );
  }

  // Shown as a fenced code block, so the document is rendered as text, never as markup
  return (
    <MarkdownRenderer content={`\`\`\`${language}\n${data ?? ''}\n\`\`\``} />
  );
}
