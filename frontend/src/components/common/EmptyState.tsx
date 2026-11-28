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

import { Box, Typography, Button, Paper } from '@wso2/oxygen-ui';
import { Search, Filter, RefreshCw } from '@wso2/oxygen-ui-icons-react';

interface EmptyStateProps {
  title?: string;
  description?: string;
  icon?: React.ReactNode;
  action?: {
    label: string;
    onClick: () => void;
    variant?: 'contained' | 'outlined' | 'text';
  };
  variant?: 'default' | 'search' | 'filter' | 'error';
}

export function EmptyState({
  title,
  description,
  icon,
  action,
  variant = 'default',
}: EmptyStateProps) {
  // Default content based on variant
  const getDefaultContent = () => {
    switch (variant) {
      case 'search':
        return {
          title: title || 'No results found',
          description:
            description ||
            "Try adjusting your search terms or filters to find what you're looking for.",
          icon: icon || <Search size={64} color="currentColor" />,
        };
      case 'filter':
        return {
          title: title || 'No items match your filters',
          description:
            description ||
            'Try removing some filters or adjusting your criteria.',
          icon: icon || <Filter size={64} color="currentColor" />,
        };
      case 'error':
        return {
          title: title || 'Unable to load content',
          description:
            description ||
            'Please try again or contact support if the problem persists.',
          icon: icon || <RefreshCw size={64} color="currentColor" />,
        };
      default:
        return {
          title: title || 'Nothing here yet',
          description:
            description || 'There are no items to display at the moment.',
          icon: icon || <Search size={64} color="currentColor" />,
        };
    }
  };

  const content = getDefaultContent();

  return (
    <Paper
      elevation={0}
      sx={{
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        textAlign: 'center',
        py: { xs: 6, md: 8 },
        px: 3,
        minHeight: 300,
        bgcolor: 'transparent',
      }}
    >
      {/* Icon */}
      <Box sx={{ mb: 1 }}>{content.icon}</Box>

      {/* Title */}
      <Typography
        variant="h6"
        color="text.secondary"
        gutterBottom
        sx={{ fontWeight: 600 }}
      >
        {content.title}
      </Typography>

      {/* Description */}
      <Typography
        variant="body2"
        color="text.secondary"
        sx={{ mb: action ? 2 : 0, maxWidth: 500, lineHeight: 1.6 }}
      >
        {content.description}
      </Typography>

      {/* Action button */}
      {action && (
        <Button
          variant={action.variant || 'outlined'}
          onClick={action.onClick}
          size="small"
          sx={{
            minWidth: 120,
          }}
        >
          {action.label}
        </Button>
      )}
    </Paper>
  );
}
