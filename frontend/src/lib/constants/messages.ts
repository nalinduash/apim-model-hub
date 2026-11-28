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

// Loading and error messages
export const MESSAGES = {
  PROVIDER_NOT_FOUND: 'Provider not found',
  MODEL_NOT_FOUND: 'Model not found',
  VERSION_NOT_FOUND: 'Version not found',
  TEMPLATE_NOT_AVAILABLE: 'Template not available',
  ERROR_LOADING_DETAILS: 'Error loading provider details',
  ERROR_NETWORK:
    'We’re sorry - due to an issue on our end, this feature isn’t available right now. Please try again in a little while.',
  ERROR_TIMEOUT: 'The request timed out. Please try again.',
  ERROR_UNKNOWN: 'An unexpected error occurred',
} as const;
