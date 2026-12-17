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
  Stack,
} from '@wso2/oxygen-ui';
import { useNavigate } from 'react-router-dom';
import { ProviderAvatar } from '@/components/common/ProviderAvatar';
import { StatusChip } from './StatusChip';
import { apiClient } from '@/lib/apiClient';
import { Model, Provider } from '@/lib/types';
import {
  formatTokens,
  formatUsd,
  toPricePerMillion,
  getPricingNumber,
  routes,
} from '@/lib/utils';

interface ModelCardProps {
  model: Model;
  provider?: Provider;
  showProvider?: boolean;
}

export function ModelCard({
  model,
  provider,
  showProvider = true,
}: ModelCardProps) {
  const navigate = useNavigate();

  const handleClick = useCallback(() => {
    navigate(routes.modelDetail(model.provider, model.name));
  }, [navigate, model.provider, model.name]);

  const stats = [
    {
      label: 'Input',
      value: formatUsd(
        toPricePerMillion(getPricingNumber(model, 'input_cost_per_token'))
      ),
    },
    {
      label: 'Output',
      value: formatUsd(
        toPricePerMillion(getPricingNumber(model, 'output_cost_per_token'))
      ),
    },
    {
      label: 'Context',
      value: formatTokens(getPricingNumber(model, 'max_input_tokens')),
    },
  ];

  return (
    <Card
      sx={{
        height: '100%',
        cursor: 'pointer',
        transition: 'border-color 0.2s, background-color 0.2s',
        '&:hover': { borderColor: 'text.secondary', bgcolor: 'action.hover' },
      }}
    >
      <CardActionArea onClick={handleClick} sx={{ height: '100%' }}>
        <CardContent sx={{ p: 2, '&:last-child': { pb: 2 } }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
            <ProviderAvatar
              name={provider?.displayName ?? model.provider}
              src={provider ? apiClient.getIconUrl(provider) : undefined}
              sx={{ width: 44, height: 44, flexShrink: 0, fontWeight: 600 }}
            />
            <Box sx={{ flex: 1, minWidth: 0 }}>
              <Typography
                variant="subtitle1"
                component="h3"
                noWrap
                title={model.name}
                sx={{ fontWeight: 600, lineHeight: 1.3 }}
              >
                {model.name}
              </Typography>
              {showProvider && (
                <Typography
                  variant="caption"
                  sx={{ color: 'text.secondary', fontWeight: 600 }}
                >
                  {provider?.displayName ?? model.provider}
                </Typography>
              )}
            </Box>
            {model.status !== 'unverified' && (
              <StatusChip status={model.status} />
            )}
          </Box>

          <Stack direction="row" spacing={3} sx={{ mt: 1.5, pl: 7 }}>
            {stats.map(stat => (
              <Box key={stat.label}>
                <Typography
                  variant="caption"
                  component="div"
                  sx={{ color: 'text.secondary' }}
                >
                  {stat.label}
                </Typography>
                <Typography variant="body2" sx={{ fontWeight: 600 }}>
                  {stat.value}
                </Typography>
              </Box>
            ))}
          </Stack>
        </CardContent>
      </CardActionArea>
    </Card>
  );
}
