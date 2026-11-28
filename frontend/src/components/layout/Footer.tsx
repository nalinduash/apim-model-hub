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
  Link,
  Divider,
  Stack,
  Grid,
} from '@wso2/oxygen-ui';

export function Footer() {
  const currentYear = new Date().getFullYear();

  return (
    <Box
      component="footer"
      sx={{
        bgcolor: 'background.paper',
        borderTop: 1,
        borderColor: 'divider',
        mt: 'auto',
      }}
    >
      <Container maxWidth="xl">
        <Box sx={{ py: 4 }}>
          <Grid container spacing={4} columns={{ xs: 1, sm: 2, md: 3 }}>
            <Grid size={1}>
              <Typography variant="h6" gutterBottom sx={{ fontWeight: 600 }}>
                Model Hub
              </Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
                Discover and explore the LLM providers and models the AI Gateway
                supports, with their prices and limits.
              </Typography>
            </Grid>

            <Grid size={1}>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 1 }}>
                Choreo Labs Resources
              </Typography>
              <Stack spacing={1}>
                <Link
                  href="https://wso2.com/api-manager/"
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  color="text.secondary"
                  sx={{
                    textDecoration: 'none',
                    '&:hover': { color: 'primary.main' },
                  }}
                >
                  API Manager
                </Link>
                <Link
                  href="https://docs.wso2.com/"
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  color="text.secondary"
                  sx={{
                    textDecoration: 'none',
                    '&:hover': { color: 'primary.main' },
                  }}
                >
                  Documentation
                </Link>
                <Link
                  href="https://github.com/wso2/gateway-controllers"
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  color="text.secondary"
                  sx={{
                    textDecoration: 'none',
                    '&:hover': { color: 'primary.main' },
                  }}
                >
                  GitHub
                </Link>
              </Stack>
            </Grid>

            <Grid size={1}>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 1 }}>
                Support
              </Typography>
              <Stack spacing={1}>
                <Link
                  href="https://wso2.com/contact/"
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  color="text.secondary"
                  sx={{
                    textDecoration: 'none',
                    '&:hover': { color: 'primary.main' },
                  }}
                >
                  Contact Us
                </Link>
                <Link
                  href="https://wso2.com/subscription/"
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  color="text.secondary"
                  sx={{
                    textDecoration: 'none',
                    '&:hover': { color: 'primary.main' },
                  }}
                >
                  Enterprise Support
                </Link>
                <Link
                  href="https://github.com/wso2/api-platform/discussions"
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="body2"
                  color="text.secondary"
                  sx={{
                    textDecoration: 'none',
                    '&:hover': { color: 'primary.main' },
                  }}
                >
                  Community
                </Link>
              </Stack>
            </Grid>
          </Grid>

          <Divider sx={{ my: 3 }} />

          <Box
            sx={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: 2,
            }}
          >
            <Typography variant="body2" color="text.secondary">
              © {currentYear} Choreo Labs. All rights reserved.
            </Typography>

            <Stack direction="row" spacing={3}>
              <Link
                href="https://wso2.com/privacy-policy"
                target="_blank"
                rel="noopener noreferrer"
                variant="body2"
                color="text.secondary"
                sx={{
                  textDecoration: 'none',
                  '&:hover': { color: 'primary.main' },
                }}
              >
                Privacy Policy
              </Link>
              <Link
                href="https://wso2.com/terms-of-use"
                target="_blank"
                rel="noopener noreferrer"
                variant="body2"
                color="text.secondary"
                sx={{
                  textDecoration: 'none',
                  '&:hover': { color: 'primary.main' },
                }}
              >
                Terms of Use
              </Link>
            </Stack>
          </Box>
        </Box>
      </Container>
    </Box>
  );
}
