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
  Typography,
  Stack,
  Card,
  CardContent,
  useMediaQuery,
} from '@wso2/oxygen-ui';
import { useTheme } from '@wso2/oxygen-ui';

import { Policy } from '@/lib/types';
import { Chip } from '@/components/common/Chip';
import { PolicyAvatar } from '@/components/common/PolicyAvatar';
import { Tag } from '@/components/common/Tag';

interface PolicyHeaderProps {
  summary: Policy;
  versionDetail?: Policy;
}

export function PolicyHeader({ summary, versionDetail }: PolicyHeaderProps) {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));

  const display = versionDetail ?? summary;

  const ICON_SIZE = isMobile ? 56 : 80;

  return (
    <Card variant="outlined">
      <CardContent
        sx={{
          p: { xs: 2.5, md: 4 },
          '&:last-child': { pb: { xs: 2.5, md: 4 } },
        }}
      >
        {/* Header row */}
        <Box
          sx={{
            display: 'flex',
            gap: 3,
            flexDirection: isMobile ? 'column' : 'row',
            alignItems: 'flex-start',
          }}
        >
          {/* Icon */}
          <PolicyAvatar
            name={summary.displayName}
            src={summary.logoUrl}
            alt={`${summary.displayName} icon`}
            sx={{
              width: ICON_SIZE,
              height: ICON_SIZE,
              flexShrink: 0,
              fontWeight: 600,
              fontSize: isMobile ? '1.4rem' : '2rem',
            }}
          />

          {/* Meta */}
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography
              variant={isMobile ? 'h3' : 'h2'}
              fontWeight={700}
              mb={0.75}
              sx={{ wordBreak: 'break-word' }}
            >
              {summary.displayName}
            </Typography>

            {/* Provider - moved right under the title */}
            <Box sx={{ mb: display.description ? 1.25 : 0 }}>
              <Chip size="small" variant="outlined" label={summary.provider} />
            </Box>

            {display.description && (
              <Typography
                color="text.secondary"
                mb={1.25}
                sx={{ lineHeight: 1.6 }}
              >
                {display.description}
              </Typography>
            )}

            {/* Categories */}
            {!!summary.categories?.length && (
              <Stack
                direction="row"
                spacing={1}
                sx={{
                  flexWrap: 'wrap',
                  alignItems: 'center',
                }}
              >
                {summary.categories.map(category => (
                  <Tag key={category} label={category} />
                ))}
              </Stack>
            )}
          </Box>
        </Box>
      </CardContent>
    </Card>
  );
}
