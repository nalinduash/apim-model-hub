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

import { ChipProps } from '@wso2/oxygen-ui';
import { Chip } from '@/components/common/Chip';
import { capitalize } from '@/lib/utils';

interface TagProps extends Omit<ChipProps, 'label'> {
  label: string;
  variant?: 'filled' | 'outlined';
}

export function Tag({ label, variant = 'filled', ...props }: TagProps) {
  return (
    <Chip label={capitalize(label)} variant={variant} size="small" {...props} />
  );
}
