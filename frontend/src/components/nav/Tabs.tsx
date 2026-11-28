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

import { Tabs as MuiTabs, Tab, Box } from '@wso2/oxygen-ui';
import { ReactElement } from 'react';

export interface TabItem {
  label: string;
  value: string;
  disabled?: boolean;
  icon?: ReactElement;
}

interface TabsProps {
  value: string;
  onChange: (value: string) => void;
  items: TabItem[];
  variant?: 'standard' | 'scrollable' | 'fullWidth';
  orientation?: 'horizontal' | 'vertical';
}

export function Tabs({
  value,
  onChange,
  items,
  variant = 'standard',
  orientation = 'horizontal',
}: TabsProps) {
  const handleChange = (_: React.SyntheticEvent, newValue: string) => {
    onChange(newValue);
  };

  return (
    <Box
      sx={{
        borderBottom: orientation === 'horizontal' ? 1 : 0,
        borderColor: 'divider',
        mb: 0,
      }}
    >
      <MuiTabs
        value={value}
        onChange={handleChange}
        variant={variant}
        orientation={orientation}
        scrollButtons="auto"
        allowScrollButtonsMobile
      >
        {items.map(item => (
          <Tab
            key={item.value}
            label={item.label}
            value={item.value}
            disabled={item.disabled}
            icon={item.icon}
            iconPosition={item.icon ? 'start' : undefined}
          />
        ))}
      </MuiTabs>
    </Box>
  );
}
