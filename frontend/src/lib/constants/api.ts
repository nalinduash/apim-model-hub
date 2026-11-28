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

// API configuration
export const API_CONFIG = {
  BASE_URL: 'http://localhost:8080/api/v1',
} as const;

// Route constants
export const ROUTES = {
  HOME: '/',
  PROVIDERS: '/providers',
  PROVIDER_DETAIL: '/providers/:name',
  MODELS: '/models',
  MODEL_DETAIL: '/models/:provider/*',
  COMPARE: '/compare',
  PROVIDER_GUIDE: '/provider-development-guide',
} as const;
