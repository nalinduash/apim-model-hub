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

import { Box, Container, Typography } from '@wso2/oxygen-ui';
import { ROUTES } from '@/lib/constants';
import { Breadcrumb } from '@/components/nav/Breadcrumb';
import { HeroBackground } from '@/components/common/HeroBackground';
import { ProviderCatalogSection } from '@/components/common/ProviderCatalogSection';

export function ProvidersPage() {
  return (
    <>
      <HeroBackground variant="page" />
      <Container
        maxWidth={false}
        sx={{
          maxWidth: '1600px',
          mx: 'auto',
          px: { xs: 2, sm: 3, md: 4 },
          pt: 4,
          position: 'relative',
          zIndex: 1,
        }}
      >
        <Breadcrumb
          items={[
            { label: 'Model Hub', path: ROUTES.HOME },
            { label: 'Providers', path: ROUTES.PROVIDERS, current: true },
          ]}
        />

        <Box sx={{ mt: 3 }}>
          <Typography variant="h2" component="h1" fontWeight={700} mb={1}>
            Providers
          </Typography>
          <Typography color="text.secondary">
            The LLM providers the AI Gateway supports, with their connection
            details and templates.
          </Typography>
        </Box>
      </Container>
      <Box sx={{ position: 'relative', zIndex: 1 }}>
        <ProviderCatalogSection showSearchBar />
      </Box>
    </>
  );
}
