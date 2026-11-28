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

import { useState, useMemo, useCallback } from 'react';
import { Box, Card, Paper, Alert, Typography } from '@wso2/oxygen-ui';
import { DocsPage } from '@/lib/types';
import { MESSAGES } from '@/lib/constants';
import { apiClient } from '@/lib/apiClient';
import { Tabs } from '@/components/nav/Tabs';
import { MarkdownRenderer } from '@/components/common/MarkdownRenderer';
import { LoadingSkeleton } from '@/components/common/LoadingSkeleton';
import { useAsyncData } from '@/hooks/data/useAsyncData';

const removeFrontMatter = (content: string): string => {
  const lines = content.split('\n');
  if (lines[0] === '---') {
    const endIndex = lines.findIndex(
      (line, index) => index > 0 && line === '---'
    );
    if (endIndex !== -1) {
      return lines.slice(endIndex + 1).join('\n');
    }
  }
  return content;
};

interface DocsTabViewProps {
  providerName: string;
  version: string;
}

export function DocsTabView({ providerName, version }: DocsTabViewProps) {
  const [selectedPage, setSelectedPage] = useState<string | null>(null);

  // Data fetching
  const {
    data: docsIndex,
    loading: docsIndexLoading,
    error: docsIndexError,
  } = useAsyncData(
    () => apiClient.getDocsIndex(providerName, version),
    [providerName, version],
    { immediate: true, cacheKey: `docs-index-${providerName}-${version}` }
  );

  // Show the entry page until the user picks another one
  const currentPage = selectedPage ?? docsIndex?.data?.entry ?? null;

  // Fetch content for current page
  const {
    data: pageContent,
    loading: pageContentLoading,
    error: pageContentError,
  } = useAsyncData(
    async () => {
      if (!docsIndex?.data || !currentPage) return null;
      const baseUrl = docsIndex.data.storagePath.replace(/\/$/, ''); // Remove trailing slash
      const url = `${baseUrl}/${currentPage}`;
      const response = await fetch(url);
      if (!response.ok) throw new Error('Failed to fetch page content');
      const content = await response.text();
      // Get the base URL for relative links (directory containing the file)
      const fileUrl = new URL(url);
      const basePath = fileUrl.pathname.substring(
        0,
        fileUrl.pathname.lastIndexOf('/') + 1
      );
      const baseForRelative = `${fileUrl.protocol}//${fileUrl.host}${basePath}`;
      return { content, baseUrl: baseForRelative };
    },
    [docsIndex, currentPage],
    { immediate: !!currentPage }
  );

  // Event handlers
  const handlePageChange = useCallback((page: string) => {
    setSelectedPage(page);
  }, []);

  // Build tabs from navigation
  const tabs = useMemo(() => {
    if (!docsIndex?.data?.navigation) return [];

    const buildTabs = (
      pages: DocsPage[],
      level = 0
    ): Array<{ label: string; value: string; disabled?: boolean }> => {
      const result: Array<{
        label: string;
        value: string;
        disabled?: boolean;
      }> = [];

      pages.forEach(page => {
        if (page.type === 'file' || !page.type) {
          // file or default
          result.push({
            label: page.title,
            value: page.path || '',
          });
        } else if (page.type === 'folder' && page.children) {
          // For folders, add children
          result.push(...buildTabs(page.children, level + 1));
        }
      });

      return result;
    };

    const allTabs = buildTabs(docsIndex.data.navigation);

    // Sort so that entry comes first
    const entryPath = docsIndex.data.entry;
    const entryTab = allTabs.find(tab => tab.value === entryPath);
    const otherTabs = allTabs.filter(tab => tab.value !== entryPath);

    return entryTab ? [entryTab, ...otherTabs] : allTabs;
  }, [docsIndex]);

  const isCurrentLoading = docsIndexLoading || pageContentLoading;
  const currentError = docsIndexError || pageContentError;

  return (
    <Box>
      {currentPage && (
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
            value={currentPage}
            onChange={handlePageChange}
            items={tabs}
            variant="scrollable"
          />
        </Card>
      )}

      <Paper
        id="provider-docs"
        variant="outlined"
        sx={{
          minHeight: 400,
          p: 0,
          overflow: 'hidden',
          minWidth: 0,
          // Sits flush under the tab row
          ...(currentPage && {
            borderTop: 0,
            borderTopLeftRadius: 0,
            borderTopRightRadius: 0,
          }),
        }}
      >
        {isCurrentLoading && (
          <Box sx={{ p: 4 }}>
            <LoadingSkeleton variant="text" count={8} />
          </Box>
        )}

        {currentError && (
          <Box sx={{ p: 4 }}>
            <Alert severity="error">
              <Typography variant="h6" gutterBottom>
                {MESSAGES.ERROR_LOADING_DOCS}
              </Typography>
              <Typography variant="body2">
                {currentError.message ||
                  'An unexpected error occurred while loading the documentation.'}
              </Typography>
            </Alert>
          </Box>
        )}

        {!isCurrentLoading && !currentError && !pageContent && (
          <Box sx={{ p: 4 }}>
            <Alert severity="info">
              <Typography variant="h6" gutterBottom>
                {MESSAGES.DOCS_NOT_AVAILABLE}
              </Typography>
              <Typography variant="body2">
                The documentation is not available for this version.
              </Typography>
            </Alert>
          </Box>
        )}

        {!isCurrentLoading && !currentError && pageContent && (
          <Box sx={{ p: 4 }}>
            <MarkdownRenderer
              content={removeFrontMatter(pageContent.content)}
              baseUrl={pageContent.baseUrl}
            />
          </Box>
        )}
      </Paper>
    </Box>
  );
}
