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
  type SelectChangeEvent,
  useMediaQuery,
  useTheme,
  Box,
  Pagination,
  FormControl,
  Select,
  MenuItem,
  Typography,
  Stack,
} from '@wso2/oxygen-ui';
import { PaginationMeta } from '@/lib/types';

interface PaginationControlsProps {
  pagination?: PaginationMeta;
  onOffsetChange?: (offset: number) => void;
  onLimitChange?: (limit: number) => void;
  limitOptions?: number[];
}

export function PaginationControls({
  pagination,
  onOffsetChange,
  onLimitChange,
  limitOptions = [10, 20, 50, 100],
}: PaginationControlsProps) {
  const isMobile = useMediaQuery(useTheme().breakpoints.down('sm'));

  if (!pagination) return null;

  const page = Math.floor(pagination.offset / pagination.limit) + 1;
  const limit = pagination.limit;
  const totalPages = Math.ceil(pagination.total / pagination.limit);
  const totalItems = pagination.total;

  const handlePageChange = (_: React.ChangeEvent<unknown>, value: number) => {
    const newOffset = (value - 1) * limit;
    onOffsetChange?.(newOffset);
  };

  const handleLimitChange = (event: SelectChangeEvent<number>) => {
    const newLimit = Number(event.target.value);
    onLimitChange?.(newLimit);
  };

  if (totalItems === 0 || totalPages <= 1) return null;

  const startItem = pagination.offset + 1;
  const endItem = Math.min(pagination.offset + limit, totalItems);

  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: { xs: 'column', sm: 'row' },
        alignItems: { xs: 'center', sm: 'center' },
        justifyContent: 'space-between',
        gap: 2,
        py: 2,
      }}
    >
      {/* Results info */}
      <Typography variant="body2" color="text.secondary">
        Showing {startItem}-{endItem} of {totalItems} results
      </Typography>

      {/* Pagination controls */}
      <Stack
        direction={{ xs: 'column', sm: 'row' }}
        alignItems="center"
        spacing={2}
        sx={{ maxWidth: '100%' }}
      >
        {/* Page size selector */}
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <Typography variant="body2" color="text.secondary">
            Show:
          </Typography>
          <FormControl size="small" sx={{ minWidth: 60 }}>
            <Select
              value={limit}
              onChange={handleLimitChange}
              variant="outlined"
            >
              {limitOptions.map(option => (
                <MenuItem key={option} value={option}>
                  {option}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Box>

        {/* Page navigation */}
        <Pagination
          count={totalPages}
          page={page}
          onChange={handlePageChange}
          shape="rounded"
          sx={{
            '& .MuiPaginationItem-root': { borderRadius: 0.65 },
            '& .MuiPaginationItem-root.Mui-selected': {
              bgcolor: 'text.primary',
              color: 'background.default',
              '&:hover': { bgcolor: 'text.primary' },
            },
          }}
          size={isMobile ? 'small' : 'medium'}
          showFirstButton={!isMobile}
          showLastButton={!isMobile}
          siblingCount={isMobile ? 0 : 1}
          boundaryCount={1}
        />
      </Stack>
    </Box>
  );
}
