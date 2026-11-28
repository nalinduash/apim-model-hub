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
  Checkbox,
  Button,
  Stack,
  Accordion,
  AccordionSummary,
  AccordionDetails,
  useMediaQuery,
} from '@wso2/oxygen-ui';
import { Chip } from '@/components/common/Chip';
import { ChevronDown } from '@wso2/oxygen-ui-icons-react';
import { FilterState } from '@/lib/types';
import { useTheme } from '@wso2/oxygen-ui';
import { capitalize } from '@/lib/utils';
import { useState, useCallback } from 'react';
import { UI_LIMITS } from '@/lib/constants';

interface FilterPanelProps {
  filters: FilterState;
  availableHostingTypes?: string[];
  availableOutboundTemplates?: string[];
  onChange: (filters: Partial<FilterState>) => void;
  isLoading?: boolean;
}

function FilterPanel({
  filters,
  availableHostingTypes = [],
  availableOutboundTemplates = [],
  onChange,
  isLoading = false,
}: FilterPanelProps) {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));

  // State for collapsible sections
  const [isShowAllHostingTypes, setIsShowAllHostingTypes] = useState(false);
  const [isShowAllOutboundTemplates, setIsShowAllOutboundTemplates] =
    useState(false);

  const activeFiltersCount =
    filters.hostingTypes.length + filters.outboundTemplates.length;

  const handleCheckboxChange = useCallback(
    (
      filterType: 'hostingTypes' | 'outboundTemplates',
      value: string,
      checked: boolean
    ) => {
      const currentValues = filters[filterType];
      const newValues = checked
        ? [...currentValues, value]
        : currentValues.filter(item => item !== value);

      onChange({ [filterType]: newValues });
    },
    [filters, onChange]
  );

  const handleClearFilterType = useCallback(
    (filterType: 'hostingTypes' | 'outboundTemplates') => {
      onChange({ [filterType]: [] });
    },
    [onChange]
  );

  const renderCheckboxGroup = (
    title: string,
    items: string[],
    selectedItems: string[],
    filterType: 'hostingTypes' | 'outboundTemplates',
    maxVisible: number,
    showAll: boolean,
    setShowAll: (show: boolean) => void
  ) => {
    const visibleItems = showAll ? items : items.slice(0, maxVisible);
    const hasMore = items.length > maxVisible;
    const hasSelected = selectedItems.length > 0;
    return (
      <Box sx={{ width: '100%' }}>
        <Box
          sx={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            mb: 1,
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <Typography
              sx={{ fontWeight: 700, fontSize: 15, color: 'text.primary' }}
            >
              {title}
            </Typography>

            {hasSelected && (
              <Chip
                label={`${selectedItems.length} selected`}
                size="small"
                sx={{
                  height: 18,
                  fontSize: 11,
                  fontWeight: 600,
                  bgcolor: 'action.selected',
                  color: 'text.primary',
                }}
              />
            )}
          </Box>

          {hasSelected && (
            <Button
              variant="text"
              size="small"
              onClick={() => handleClearFilterType(filterType)}
              disabled={isLoading}
              sx={{
                minWidth: 'auto',
                p: 0,
                fontSize: 12,
                textTransform: 'none',
                color: 'text.secondary',
                '&:hover': {
                  backgroundColor: 'transparent',
                  textDecoration: 'underline',
                },
              }}
            >
              Clear
            </Button>
          )}
        </Box>

        {/* Items list (like your image) */}
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 0.25 }}>
          {visibleItems.map(item => {
            const checked = selectedItems.includes(item);

            return (
              <Box
                key={item}
                sx={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  py: 0.25,
                }}
              >
                <Typography
                  sx={{
                    fontSize: 14,
                    fontWeight: 400,
                    color: 'text.primary',
                  }}
                >
                  {capitalize(item)}
                </Typography>

                <Checkbox
                  size="small"
                  checked={checked}
                  disabled={isLoading}
                  onChange={e =>
                    handleCheckboxChange(filterType, item, e.target.checked)
                  }
                  sx={{
                    p: 0.25,
                    '&.Mui-checked': {
                      color: theme.palette.warning.main,
                    },
                  }}
                />
              </Box>
            );
          })}
        </Box>

        {/* Show more (optional) */}
        {hasMore && (
          <Button
            size="small"
            variant="text"
            onClick={() => setShowAll(!showAll)}
            disabled={isLoading}
            sx={{
              mt: 0.5,
              minWidth: 'auto',
              p: 0,
              fontSize: 12,
              textTransform: 'none',
              color: 'text.secondary',
              '&:hover': {
                backgroundColor: 'transparent',
                textDecoration: 'underline',
              },
            }}
          >
            {showAll ? 'Show fewer' : `Show ${items.length - maxVisible} more`}
          </Button>
        )}
      </Box>
    );
  };

  const filterContent = (
    <Box sx={{ width: '100%' }}>
      {!isMobile && (
        <Box
          sx={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            mb: { xs: 2, sm: 3 },
            pb: { xs: 1, sm: 1.5 },
            borderBottom: '1px solid',
            borderColor: 'divider',
          }}
        >
          <Typography
            variant="overline"
            sx={{
              fontWeight: 500,
              letterSpacing: '0.1em',
              color: 'text.secondary',
            }}
          >
            Filters
          </Typography>
        </Box>
      )}
      <Stack spacing={{ xs: 2.5, sm: 3 }}>
        {availableHostingTypes.length > 0 &&
          renderCheckboxGroup(
            'Hosting',
            availableHostingTypes,
            filters.hostingTypes,
            'hostingTypes',
            UI_LIMITS.MAX_HOSTING_TYPES_VISIBLE,
            isShowAllHostingTypes,
            setIsShowAllHostingTypes
          )}
        {availableOutboundTemplates.length > 0 &&
          renderCheckboxGroup(
            'Outbound Templates',
            availableOutboundTemplates,
            filters.outboundTemplates,
            'outboundTemplates',
            UI_LIMITS.MAX_OUTBOUND_TEMPLATES_VISIBLE,
            isShowAllOutboundTemplates,
            setIsShowAllOutboundTemplates
          )}
      </Stack>
    </Box>
  );

  if (isMobile) {
    return (
      <Accordion
        sx={{
          mb: { xs: 1, sm: 2 },
          borderRadius: 2,
          boxShadow: '0 2px 8px rgba(0,0,0,0.08)',
          border: '1px solid',
          borderColor: 'divider',
          '&:before': {
            display: 'none',
          },
          '&.Mui-expanded': {
            margin: 0,
            mb: { xs: 2, sm: 3 },
          },
        }}
      >
        <AccordionSummary
          expandIcon={<ChevronDown />}
          sx={{
            '& .MuiAccordionSummary-content': {
              alignItems: 'center',
            },
            '& .MuiAccordionSummary-expandIconWrapper': {
              color: 'primary.main',
            },
          }}
        >
          <Typography
            variant="h6"
            sx={{
              display: 'flex',
              alignItems: 'center',
              gap: 1,
              color: 'text.primary',
            }}
          >
            Filters
            {activeFiltersCount > 0 && (
              <Chip
                label={activeFiltersCount}
                size="small"
                color="primary"
                sx={{
                  height: 20,
                  fontSize: '0.7rem',
                  fontWeight: 600,
                }}
              />
            )}
          </Typography>
        </AccordionSummary>
        <AccordionDetails sx={{ p: { xs: 2, sm: 3 }, pt: 0 }}>
          {filterContent}
        </AccordionDetails>
      </Accordion>
    );
  }

  return (
    <Box
      sx={{
        height: 'fit-content',
        borderColor: 'divider',
        p: { xs: 2, sm: 3 },
      }}
    >
      {filterContent}
    </Box>
  );
}

export { FilterPanel };
