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

import { Alert, AlertTitle, Box, Button, Typography } from '@wso2/oxygen-ui';
import {
  RefreshCw,
  CircleAlert as ErrorIcon,
  TriangleAlert,
} from '@wso2/oxygen-ui-icons-react';
import { ApiError } from '@/lib/types';

interface ErrorDisplayProps {
  error: ApiError | Error | string | null;
  title?: string;
  variant?: 'standard' | 'compact' | 'inline';
  severity?: 'error' | 'warning' | 'info';
  showRetry?: boolean;
  onRetry?: () => void;
  className?: string;
}

export function ErrorDisplay({
  error,
  title,
  variant = 'standard',
  severity = 'error',
  showRetry = false,
  onRetry,
  className,
}: ErrorDisplayProps) {
  if (!error) return null;

  const getErrorMessage = () => {
    if (typeof error === 'string') return error;
    if (error instanceof Error) return error.message;
    if (error && typeof error === 'object' && 'message' in error) {
      return (error as { message: string }).message;
    }
    return 'An unexpected error occurred';
  };

  const errorMessage = getErrorMessage();
  const displayTitle = title || (severity === 'error' ? 'Error' : 'Warning');

  // Compact variant for inline errors
  if (variant === 'compact') {
    return (
      <Alert
        severity={severity}
        className={className}
        sx={{ mb: 1 }}
        action={
          showRetry && onRetry ? (
            <Button size="small" color="inherit" onClick={onRetry}>
              Retry
            </Button>
          ) : undefined
        }
      >
        <Typography variant="body2">{errorMessage}</Typography>
      </Alert>
    );
  }

  // Inline variant for very minimal errors
  if (variant === 'inline') {
    return (
      <Box
        sx={{
          display: 'flex',
          alignItems: 'center',
          color: severity === 'error' ? 'error.main' : 'warning.main',
          fontSize: '0.875rem',
          gap: 0.5,
        }}
        className={className}
      >
        {severity === 'error' ? (
          <ErrorIcon size={18} />
        ) : (
          <TriangleAlert size={18} />
        )}
        <Typography variant="body2" color="inherit">
          {errorMessage}
        </Typography>
      </Box>
    );
  }

  // Standard variant with full details
  return (
    <Alert severity={severity} className={className} sx={{ mb: 2 }}>
      <AlertTitle>{displayTitle}</AlertTitle>
      <Typography variant="body2" sx={{ mb: showRetry ? 2 : 0 }}>
        {errorMessage}
      </Typography>

      {showRetry && onRetry && (
        <Button
          variant="outlined"
          size="small"
          startIcon={<RefreshCw />}
          onClick={onRetry}
          sx={{ mt: 1 }}
        >
          Try Again
        </Button>
      )}
    </Alert>
  );
}
