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
import { Box, Skeleton, Stack, Typography } from '@wso2/oxygen-ui';
import { Chip } from '@/components/common/Chip';
import { PolicyAvatar } from '@/components/common/PolicyAvatar';
import { ChevronRight, Link2 } from '@wso2/oxygen-ui-icons-react';
import { SectionTitle } from '@/components/common/SectionTitle';
import { Link as RouterLink } from 'react-router-dom';
import { apiClient } from '@/lib/apiClient';
import { Policy } from '@/lib/types';
import { routes } from '@/lib/utils';
import { useAsyncData } from '@/hooks/data/useAsyncData';

const MAX_RELATED = 4;

interface RelatedPoliciesProps {
  policy: Policy;
}

/** Suggests other policies that share categories with the current one (ranked by overlap). */
export function RelatedPolicies({ policy }: RelatedPoliciesProps) {
  const categoriesKey = policy.categories.join(',');

  const { data, loading } = useAsyncData(
    () => apiClient.listPolicies({ categories: categoriesKey, limit: 50 }),
    [policy.name, categoriesKey],
    {
      immediate: policy.categories.length > 0,
      cacheKey: `related-${policy.name}-${categoriesKey}`,
    }
  );

  const related = useMemo(() => {
    const mine = new Set(policy.categories);
    return (data?.data ?? [])
      .filter(p => p.name !== policy.name)
      .map(p => ({ policy: p, shared: p.categories.filter(c => mine.has(c)) }))
      .filter(r => r.shared.length > 0)
      .sort(
        (a, b) =>
          b.shared.length - a.shared.length ||
          a.policy.displayName.localeCompare(b.policy.displayName)
      )
      .slice(0, MAX_RELATED);
  }, [data, policy]);

  if (!loading && related.length === 0) return null;

  return (
    <Box>
      <SectionTitle icon={<Link2 size={16} />}>Related policies</SectionTitle>
      <Stack spacing={1}>
        {loading &&
          Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} variant="rounded" height={56} />
          ))}
        {related.map(({ policy: p, shared }) => (
          <Box
            key={p.name}
            component={RouterLink}
            to={routes.policyDetail(p.name)}
            sx={{
              display: 'flex',
              alignItems: 'center',
              gap: 1.5,
              p: 1,
              borderRadius: 1,
              textDecoration: 'none',
              color: 'inherit',
              '&:hover': { bgcolor: 'action.hover' },
              '&:hover .rp-arrow': {
                color: 'primary.main',
                transform: 'translateX(2px)',
              },
            }}
          >
            <PolicyAvatar
              name={p.displayName}
              sx={{ width: 36, height: 36, flexShrink: 0 }}
            />
            <Box sx={{ minWidth: 0, flex: 1 }}>
              <Typography variant="body2" noWrap sx={{ fontWeight: 600 }}>
                {p.displayName}
              </Typography>
              <Stack
                direction="row"
                spacing={0.5}
                sx={{ mt: 0.5, overflow: 'hidden' }}
              >
                {shared.slice(0, 2).map(c => (
                  <Chip
                    key={c}
                    label={c}
                    size="small"
                    sx={{ height: 20, fontSize: '0.68rem' }}
                  />
                ))}
              </Stack>
            </Box>
            <Box
              className="rp-arrow"
              sx={{
                display: 'flex',
                color: 'text.secondary',
                transition: 'all 0.15s',
              }}
            >
              <ChevronRight size={16} />
            </Box>
          </Box>
        ))}
      </Stack>
    </Box>
  );
}
