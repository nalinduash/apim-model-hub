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
  Container,
  Typography,
  Button,
  Stack,
  Grid,
  useMediaQuery,
} from '@wso2/oxygen-ui';
import { ArrowRight } from '@wso2/oxygen-ui-icons-react';
import { useTheme } from '@wso2/oxygen-ui';
import { Link as RouterLink } from 'react-router-dom';
import { ROUTES } from '@/lib/constants';
import { PolicyFlowHero } from '@/components/common/PolicyFlowHero';
import { ContributeIllustration } from '@/components/common/ContributeIllustration';
import { ModelCatalogSection } from '@/components/models/ModelCatalogSection';

export function HomePage() {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));
  return (
    <Box>
      <Box
        sx={{
          position: 'relative',
          overflow: 'hidden',
          py: { xs: 6, md: 9 },
          color: 'common.white',
          bgcolor: '#060A1B',
        }}
      >
        <Container
          maxWidth={false}
          sx={{
            maxWidth: '1600px',
            mx: 'auto',
            px: { xs: 2, sm: 3, md: 4 },
            position: 'relative',
          }}
        >
          <Grid
            container
            spacing={{ xs: 5, md: 4 }}
            alignItems="center"
            sx={{ px: { sm: 3 } }}
          >
            {/* LEFT: Text */}
            <Grid size={{ xs: 12, md: 5 }}>
              <Box sx={{ textAlign: { xs: 'center', md: 'left' } }}>
                <Typography
                  variant="overline"
                  sx={{
                    display: 'block',
                    mb: 2,
                    fontSize: { xs: '0.9rem', md: '1.05rem' },
                    letterSpacing: '0.12em',
                    fontWeight: 600,
                    color: 'rgba(200,210,235,0.8)',
                  }}
                >
                  Model Hub
                </Typography>
                <Typography
                  variant="h2"
                  component="h1"
                  sx={{
                    fontWeight: 600,
                    mb: 3,
                    fontSize: { xs: '2.4rem', sm: '3.2rem', md: '4rem' },
                    lineHeight: 1.08,
                    letterSpacing: '-0.03em',
                    color: 'common.white',
                  }}
                >
                  Explore LLM models and providers
                </Typography>
                <Typography
                  variant={isMobile ? 'body1' : 'h6'}
                  sx={{
                    mb: 4,
                    color: 'rgba(255,255,255,0.75)',
                    maxWidth: { xs: '100%', md: 520 },
                    mx: { xs: 'auto', md: 0 },
                    lineHeight: 1.7,
                    fontWeight: 400,
                    fontSize: { xs: '1rem', md: '1.25rem' },
                  }}
                >
                  Compare the prices and limits of the models the AI
                  Gateway supports, and discover the providers that serve
                  them, with their connection details and templates.
                </Typography>
                <Stack
                  direction="row"
                  spacing={2}
                  justifyContent={{ xs: 'center', md: 'flex-start' }}
                >
                  <Button
                    component={RouterLink}
                    to={ROUTES.PROVIDERS}
                    size="large"
                    variant="outlined"
                    color="inherit"
                  >
                    Browse Providers
                  </Button>
                  <Button
                    component={RouterLink}
                    to={ROUTES.PROVIDER_GUIDE}
                    size="large"
                    variant="contained"
                    endIcon={<ArrowRight />}
                  >
                    Contribute Providers
                  </Button>
                </Stack>
              </Box>
            </Grid>

            <Grid size={{ xs: 12, md: 7 }}>
              <PolicyFlowHero />
            </Grid>
          </Grid>
        </Container>
      </Box>

      <Box sx={{ bgcolor: 'background.default' }}>
        <ModelCatalogSection />
      </Box>
      {/* Contribute Banner */}
      <Box
        sx={{
          position: 'relative',
          overflow: 'hidden',
          py: { xs: 6, md: 9 },
          bgcolor: '#060A1B',
          color: 'common.white',
        }}
      >
        <Container
          maxWidth={false}
          sx={{
            maxWidth: '1600px',
            mx: 'auto',
            px: { xs: 2, sm: 3, md: 4 },
            position: 'relative',
          }}
        >
          <Grid
            container
            spacing={{ xs: 5, md: 6 }}
            alignItems="center"
            sx={{ px: { sm: 3 } }}
          >
            {/* LEFT: Content */}
            <Grid size={{ xs: 12, md: 5 }}>
              <Box sx={{ textAlign: { xs: 'center', md: 'left' } }}>
                <Typography
                  variant="overline"
                  sx={{
                    display: 'block',
                    fontSize: { xs: '0.9rem', md: '1.05rem' },
                    letterSpacing: '0.12em',
                    fontWeight: 600,
                    color: 'rgba(200,210,235,0.8)',
                  }}
                >
                  Contribute
                </Typography>
                <Box
                  sx={{
                    width: 40,
                    height: 3,
                    bgcolor: '#FF4600',
                    mt: 1,
                    mb: 3,
                    mx: { xs: 'auto', md: 0 },
                  }}
                />
                <Typography
                  variant="h3"
                  component="h2"
                  sx={{
                    fontWeight: 600,
                    mb: 2.5,
                    lineHeight: 1.12,
                    letterSpacing: '-0.02em',
                    fontSize: { xs: '2rem', md: '3rem' },
                  }}
                >
                  Using a provider the Hub lacks?
                </Typography>
                <Typography
                  sx={{
                    color: 'rgba(255,255,255,0.7)',
                    lineHeight: 1.7,
                    fontSize: { xs: '1rem', md: '1.15rem' },
                    maxWidth: 520,
                    mx: { xs: 'auto', md: 0 },
                    mb: 4,
                  }}
                >
                  Follow our step-by-step guide to define, validate, and publish
                  a provider and its models. Share the providers and prices
                  your teams rely on.
                </Typography>
                <Button
                  component={RouterLink}
                  to={ROUTES.PROVIDER_GUIDE}
                  variant="contained"
                  size="large"
                  endIcon={<ArrowRight />}
                >
                  Go to Provider Guide
                </Button>
              </Box>
            </Grid>

            {/* RIGHT: Illustration */}
            <Grid size={{ xs: 12, md: 7 }}>
              <ContributeIllustration />
            </Grid>
          </Grid>
        </Container>
      </Box>
    </Box>
  );
}
