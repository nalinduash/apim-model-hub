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

import { Avatar, AvatarProps } from '@wso2/oxygen-ui';

interface ProviderAvatarProps extends Omit<
  AvatarProps,
  'children' | 'variant'
> {
  /** Provider display name; its first letter is shown when there is no image. */
  name: string;
}

/** Rounded Oxygen UI Avatar showing a provider's logo on a white tile, or its initial when there is no logo. */
export function ProviderAvatar({ name, sx, ...props }: ProviderAvatarProps) {
  return (
    <Avatar
      variant="rounded"
      sx={[
        // White tile behind logos so dark icons stay visible in dark mode; the img is absent when it fails, so the letter fallback keeps theme colours.
        {
          '&:has(img)': { bgcolor: 'common.white' },
          '& img': { objectFit: 'contain', p: '12%', boxSizing: 'border-box' },
        },
        ...(Array.isArray(sx) ? sx : [sx]),
      ]}
      {...props}
    >
      {name.charAt(0).toUpperCase()}
    </Avatar>
  );
}
