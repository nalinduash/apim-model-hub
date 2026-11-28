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
  Container,
  Box,
  Alert,
  Typography,
  Link,
  Card,
  CardContent,
} from '@wso2/oxygen-ui';
import { useParams, useSearchParams } from 'react-router-dom';
import { usePolicyVersions } from '@/hooks/data/usePolicyVersions';
import { usePolicyNavigation } from '@/hooks/domain/usePolicyNavigation';
import { ROUTES, MESSAGES } from '@/lib/constants';
import { routes } from '@/lib/utils';
import { Breadcrumb } from '@/components/nav/Breadcrumb';
import { PolicyHeader } from '@/components/policies/PolicyHeader';
import { HeroBackground } from '@/components/common/HeroBackground';
import { RelatedPolicies } from '@/components/policies/RelatedPolicies';
import { TableOfContents } from '@/components/policies/TableOfContents';
import { DocsTabView } from '@/components/policies/DocsTabView';
import { LoadingSkeleton } from '@/components/common/LoadingSkeleton';
import { ErrorDisplay } from '@/components/common/ErrorDisplay';

export function PolicyDetailPage() {
  const { name } = useParams<{ name: string }>();

  if (!name) {
    return (
      <Container maxWidth="lg" sx={{ py: 4 }}>
        <ErrorDisplay
          error="Policy name is required."
          title="Invalid Policy"
          variant="standard"
          severity="error"
        />
      </Container>
    );
  }

  return <PolicyDetailContent name={name} />;
}

function PolicyDetailContent({ name }: { name: string }) {
  const [searchParams] = useSearchParams();
  const versionParam = searchParams.get('version');

  const { versions, latestVersion, versionsLoading, versionsError } =
    usePolicyVersions(name);
  const { handleVersionChange } = usePolicyNavigation(latestVersion);

  // Use version from query param, or latest if not specified
  const currentVersion = versionParam || latestVersion;

  const selectedVersionDetail = useMemo(() => {
    if (!versions?.length) return undefined;
    return (
      versions.find(v => v.version === currentVersion) ||
      versions.find(v => v.isLatest) ||
      versions[0]
    );
  }, [versions, currentVersion]);

  // Get display name - use from selected version or fallback to first version
  const policyDisplayName = useMemo(() => {
    return (
      selectedVersionDetail?.displayName || versions?.[0]?.displayName || name
    );
  }, [selectedVersionDetail, versions, name]);

  const isLoading = versionsLoading;
  const hasError = versionsError;

  if (hasError && !isLoading) {
    return (
      <Container maxWidth="lg" sx={{ py: 4 }}>
        <ErrorDisplay
          error={versionsError || 'An error occurred while loading the policy.'}
          title={MESSAGES.POLICY_NOT_FOUND}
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
        {/* Always show breadcrumb once versions are loaded or loading */}
        {(versionsLoading || versions?.length) && (
          <Breadcrumb
            items={[
              { label: 'Policy Hub', path: ROUTES.HOME },
              {
                label: policyDisplayName,
                path: routes.policyDetail(name),
                current: true,
              },
              {
                label: 'Version',
                isVersionSelector: true,
                versions: versions,
                currentVersion: currentVersion,
                latestVersion: latestVersion,
                onVersionChange: handleVersionChange,
                isLoading: versionsLoading,
              },
            ]}
          />
        )}

        {isLoading && <LoadingSkeleton variant="detail" />}

        {!isLoading && selectedVersionDetail && (
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: {
                xs: 'minmax(0, 1fr)',
                lg: 'minmax(0, 1fr) 320px',
              },
              gap: 3,
              alignItems: 'start',
            }}
          >
            {/* Main column */}
            <Box sx={{ minWidth: 0 }}>
              <PolicyHeader
                summary={selectedVersionDetail}
                versionDetail={selectedVersionDetail}
              />

              {/* Older version warning */}
              {latestVersion && currentVersion !== latestVersion && (
                <Alert
                  severity="info"
                  sx={{
                    mt: 2,
                    '& .MuiAlert-message': {
                      display: 'flex',
                      alignItems: 'center',
                      gap: 1,
                      flexWrap: 'wrap',
                    },
                  }}
                >
                  <Typography variant="body2">
                    You are viewing an older version. The latest version is{' '}
                    <Link
                      component="a"
                      href="#"
                      onClick={e => {
                        e.preventDefault();
                        handleVersionChange(latestVersion);
                      }}
                      sx={{ fontWeight: 600, cursor: 'pointer' }}
                    >
                      {latestVersion}
                    </Link>
                    .
                  </Typography>
                </Alert>
              )}

              {currentVersion && (
                <Box sx={{ mt: 1.5 }}>
                  <DocsTabView
                    key={`${name}@${currentVersion}`}
                    policyName={name}
                    version={currentVersion}
                  />
                </Box>
              )}
            </Box>

            {/* Sidebar: one card holding page navigation + related policies */}
            <Card
              component="aside"
              variant="outlined"
              sx={{
                position: { lg: 'sticky' },
                top: { lg: 80 },
                order: { xs: 2, lg: 0 },
              }}
            >
              <CardContent
                sx={theme => ({
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 2,
                  '&:last-child': { pb: 2 },
                  [theme.breakpoints.up('lg')]: {
                    '& > * + *': {
                      borderTop: 1,
                      borderColor: 'divider',
                      pt: 2,
                    },
                  },
                })}
              >
                <TableOfContents containerId="policy-docs" />
                <RelatedPolicies policy={selectedVersionDetail} />
              </CardContent>
            </Card>
          </Box>
        )}
      </Container>
    </>
  );
}
