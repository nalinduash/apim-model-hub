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
  Breadcrumbs,
  Link,
  Typography,
  Box,
  Select,
  MenuItem,
} from '@wso2/oxygen-ui';
import { Link as RouterLink } from 'react-router-dom';
import { ChevronRight, ChevronDown } from '@wso2/oxygen-ui-icons-react';
import { Provider } from '@/lib/types';
import { isLatestVersion } from '@/lib/utils';

export interface BreadcrumbItem {
  label: string;
  path?: string;
  current?: boolean;
  isVersionSelector?: boolean;
  versions?: Provider[];
  currentVersion?: string;
  latestVersion?: string;
  onVersionChange?: (version: string) => void;
  isLoading?: boolean;
}

interface BreadcrumbProps {
  items: BreadcrumbItem[];
}

export function Breadcrumb({ items }: BreadcrumbProps) {
  return (
    <Box sx={{ mb: 2 }}>
      <Breadcrumbs
        separator={<ChevronRight size={18} />}
        aria-label="breadcrumb"
      >
        {items.map((item, index) => {
          const isLast = index === items.length - 1;

          if (
            item.isVersionSelector &&
            item.versions &&
            item.currentVersion &&
            item.onVersionChange
          ) {
            return (
              <Box
                key={index}
                sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}
              >
                <Select
                  value={item.currentVersion}
                  onChange={e =>
                    item.onVersionChange!(e.target.value as string)
                  }
                  disabled={item.isLoading}
                  size="small"
                  variant="standard"
                  disableUnderline
                  IconComponent={ChevronDown}
                >
                  {item.versions.map(v => (
                    <MenuItem key={v.version} value={v.version}>
                      <Box sx={{ minWidth: 0 }}>
                        <Box
                          sx={{
                            display: 'flex',
                            alignItems: 'baseline',
                            gap: 1,
                          }}
                        >
                          <Typography variant="body2" sx={{ fontWeight: 600 }}>
                            {v.version}
                          </Typography>
                          {isLatestVersion(v.version, item.latestVersion) && (
                            <Typography
                              component="span"
                              variant="caption"
                              sx={{ color: 'success.main', fontWeight: 700 }}
                            >
                              (Latest)
                            </Typography>
                          )}
                        </Box>
                      </Box>
                    </MenuItem>
                  ))}
                </Select>
              </Box>
            );
          }

          if (isLast || item.current || !item.path) {
            return (
              <Typography key={index} color="text.primary">
                {item.label}
              </Typography>
            );
          }

          return (
            <Link
              key={index}
              component={RouterLink}
              to={item.path}
              underline="hover"
              color="text.secondary"
            >
              {item.label}
            </Link>
          );
        })}
      </Breadcrumbs>
    </Box>
  );
}
