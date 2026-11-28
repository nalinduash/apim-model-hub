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
  Card,
  CardContent,
  CardActionArea,
  Typography,
  Box,
} from '@wso2/oxygen-ui';
import { Chip } from '@/components/common/Chip';
import { ProviderAvatar } from '@/components/common/ProviderAvatar';
import { CategoryChips } from './CategoryChips';
import { useNavigate } from 'react-router-dom';
import { apiClient } from '@/lib/apiClient';
import { Provider, ViewMode } from '@/lib/types';
import { routes } from '@/lib/utils';

interface ProviderCardProps {
  provider: Provider;
  viewMode?: ViewMode;
}

export function ProviderCard({
  provider,
  viewMode = 'grid',
}: ProviderCardProps) {
  const navigate = useNavigate();

  const handleClick = useCallback(() => {
    navigate(routes.providerDetail(provider.name));
  }, [navigate, provider.name]);

  const isGridView = viewMode === 'grid';

  return (
    <Card
      sx={{
        height: isGridView ? '100%' : 'auto',
        display: 'flex',
        flexDirection: isGridView ? 'column' : { xs: 'column', sm: 'row' },
        cursor: 'pointer',
        transition: 'border-color 0.2s, background-color 0.2s',
        '&:hover': { borderColor: 'text.secondary', bgcolor: 'action.hover' },
      }}
    >
      <CardActionArea
        onClick={handleClick}
        sx={{
          height: '100%',
          display: 'flex',
          flexDirection: isGridView ? 'column' : 'row',
          alignItems: 'stretch',
          p: 0,
        }}
      >
        <CardContent
          sx={{
            p: { xs: 2, sm: 2.5, md: 2 },
            flex: 1,
            display: 'flex',
            flexDirection: 'column',
            height: '100%',
            minHeight: isGridView ? '260px' : 'auto',
            '&:last-child': {
              pb: { xs: 2, sm: 2.5, md: 3 },
            },
          }}
        >
          <Box
            sx={{
              display: 'flex',
              alignItems: 'flex-start',
              gap: { xs: 1.5, sm: 2 },
              height: '72px',
            }}
          >
            <ProviderAvatar
              name={provider.displayName}
              src={apiClient.getIconUrl(provider)}
              sx={{
                flexShrink: 0,
                width: {
                  xs: 40,
                  sm: isGridView ? 48 : 40,
                  md: isGridView ? 56 : 48,
                },
                height: {
                  xs: 40,
                  sm: isGridView ? 48 : 40,
                  md: isGridView ? 56 : 48,
                },
                fontSize: {
                  xs: '1rem',
                  sm: isGridView ? '1.2rem' : '1rem',
                  md: isGridView ? '1.4rem' : '1.2rem',
                },
                fontWeight: 600,
              }}
            />

            <Box sx={{ flex: 1, minWidth: 0 }}>
              <Typography
                variant={isGridView ? 'h6' : 'subtitle1'}
                component="h3"
                title={provider.displayName}
                className="provider-title"
                sx={{
                  fontWeight: 600,
                  lineHeight: 1.3,
                  color: 'text.primary',
                  display: '-webkit-box',
                  WebkitLineClamp: 2,
                  WebkitBoxOrient: 'vertical',
                  overflow: 'hidden',
                }}
              >
                {provider.displayName}
              </Typography>
              <Box
                sx={{
                  display: 'flex',
                  alignItems: 'center',
                  mt: 0.8,
                  paddingRight: 4,
                  gap: 1.5,
                }}
              >
                <Chip
                  className="provider-chip"
                  size="small"
                  variant="outlined"
                  label={provider.provider}
                />
                <Typography
                  sx={{
                    fontSize: '0.7rem',
                    color: 'text.secondary',
                    fontWeight: 600,
                  }}
                >
                  {provider.version}
                </Typography>
                <Typography
                  sx={{
                    fontSize: '0.7rem',
                    color: 'text.secondary',
                    fontWeight: 600,
                    whiteSpace: 'nowrap',
                  }}
                >
                  {`${provider.modelCount} models`}
                </Typography>
              </Box>
            </Box>
          </Box>
          {/* Description Section */}
          {provider.description && (
            <Box sx={{ mb: { xs: 2, sm: 2.5 }, flex: 1, mt: 1 }}>
              <Typography
                variant="body2"
                title={provider.description}
                sx={{
                  color: 'text.secondary',
                  lineHeight: { xs: 1.4, sm: 1.5 },
                  fontSize: { xs: '0.8rem', sm: '0.85rem' },
                  display: '-webkit-box',
                  WebkitLineClamp: { xs: 2, sm: 3 },
                  WebkitBoxOrient: 'vertical',
                  overflow: 'hidden',
                  fontWeight: 400,
                }}
              >
                {provider.description}
              </Typography>
            </Box>
          )}

          {/* Hosting and Wire Format Section */}
          <Box sx={{ mt: 'auto' }}>
            <CategoryChips
              categories={[provider.hosting, provider.wireFormat]}
            />
          </Box>
        </CardContent>
      </CardActionArea>
    </Card>
  );
}
