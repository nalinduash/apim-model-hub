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

import { useState, useEffect, useCallback, useRef } from 'react';
import { Box, TextField, InputAdornment, IconButton } from '@wso2/oxygen-ui';
import { Search, X } from '@wso2/oxygen-ui-icons-react';
import { useDebouncedValue } from '@/hooks/ui/useDebouncedValue';

interface SearchInputProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  debounceMs?: number;
  fullWidth?: boolean;
  size?: 'small' | 'medium';
}

export function SearchInput({
  value,
  onChange,
  placeholder = 'Search providers...',
  debounceMs = 300,
  fullWidth = true,
}: SearchInputProps) {
  const [internalValue, setInternalValue] = useState(value);
  const debouncedValue = useDebouncedValue(internalValue, debounceMs);
  const lastClearTime = useRef<number>(0);

  useEffect(() => {
    setInternalValue(value);
  }, [value]);

  useEffect(() => {
    // Prevent debounced updates from overriding recent manual clears
    const now = Date.now();
    const timeSinceLastClear = now - lastClearTime.current;

    if (debouncedValue.value !== value && timeSinceLastClear > debounceMs) {
      onChange(debouncedValue.value);
    }
  }, [debouncedValue, value, onChange, debounceMs]);

  const handleClear = useCallback(() => {
    lastClearTime.current = Date.now();
    setInternalValue('');
    onChange('');
  }, [onChange]);

  return (
    <Box>
      <TextField
        value={internalValue}
        onChange={e => setInternalValue(e.target.value)}
        placeholder={placeholder}
        fullWidth={fullWidth}
        variant="outlined"
        size="small"
        InputProps={{
          startAdornment: (
            <InputAdornment position="start">
              <Search size={20} color="currentColor" />
            </InputAdornment>
          ),
          endAdornment: internalValue && (
            <InputAdornment position="end">
              <IconButton
                size="small"
                onClick={handleClear}
                aria-label="Clear search"
              >
                <X size={18} />
              </IconButton>
            </InputAdornment>
          ),
        }}
      />
    </Box>
  );
}
