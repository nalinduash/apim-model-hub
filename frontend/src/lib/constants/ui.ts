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

// UI limits for filter components
export const UI_LIMITS = {
  MAX_HOSTING_TYPES_VISIBLE: 10,
  MAX_OUTBOUND_TEMPLATES_VISIBLE: 5,
} as const;

// Timing constants
export const TIMING = {
  DEBOUNCE_DELAY: 300,
  API_TIMEOUT: 10000,
  CACHE_DURATION: 5 * 60 * 1000, // 5 minutes
} as const;

// Model statuses, in the order the status filter lists them
export const MODEL_STATUSES = [
  'unverified',
  'cross-checked',
  'verified',
] as const;

export const MODEL_STATUS_LABELS = {
  unverified: 'Unverified',
  'cross-checked': 'Cross-checked',
  verified: 'Verified',
} as const;

// What each status means, shown on hover
export const MODEL_STATUS_HINTS = {
  unverified:
    'Imported from the gateway pricing file. Nobody has checked it against the provider yet.',
  'cross-checked':
    'Agrees with an independent price list. Both could still share an old value.',
  verified: "A person checked the price on the provider's own pricing page.",
} as const;

// Most models the Compare page puts side by side
export const MAX_COMPARE_MODELS = 4;

// Pagination defaults
export const PAGINATION_DEFAULTS = {
  OFFSET: 0,
  LIMIT: 20,
  MAX_LIMIT: 100,
} as const;
