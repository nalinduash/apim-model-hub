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

// Base response types
export interface BaseResponse<T = unknown> {
  data: T;
  meta: ResponseMeta;
}

export interface PaginatedResponse<T = unknown> {
  count: number;
  data: T;
  pagination: PaginationMeta;
  meta: ResponseMeta;
}

export interface ResponseMeta {
  trace_id: string;
  timestamp: string;
  request_id: string;
}

export interface ErrorResponse {
  code: number;
  message: string;
  description: string;
  moreInfo: string;
  error: string[];
}

export interface PaginationMeta {
  offset: number;
  limit: number;
  total: number;
}

// Unified Provider type - matches API spec Provider schema
export interface Provider {
  name: string;
  version: string;
  displayName: string;
  description?: string;
  provider: string;
  hosting: string;
  wireFormat: string;
  defaultUrl?: string;
  auth?: ProviderAuth;
  links?: Record<string, string>;
  certification?: Certification;
  modelCount: number;
  iconUrl?: string; // Relative to the API's base URL
  isLatest: boolean;
}

export interface ProviderAuth {
  type?: string;
  header?: string;
  valuePrefix?: string;
}

export interface Certification {
  level: string;
  since?: string;
}

// Documentation types
export interface DocsIndexData {
  provider: string;
  version: string;
  entry: string;
  navigation: DocsPage[];
  storagePath: string;
}

export interface DocsPage {
  type?: 'file' | 'folder';
  title: string;
  path?: string;
  children?: DocsPage[];
}

// Model types - match API spec Model schema
export type ModelStatus = 'unverified' | 'cross-checked' | 'verified';
export type ModelSort = 'name' | 'inputCost' | 'outputCost' | 'contextWindow';
export type SortOrder = 'asc' | 'desc';

export interface Model {
  provider: string;
  name: string;
  status: ModelStatus;
  source?: string;
  checkedOn?: string;
  deprecationDate?: string;
  successor?: string;
  pricing: Record<string, unknown>; // The gateway's model_prices.json entry
}

// Health check
export interface HealthData {
  status: string;
  timestamp: string;
}

// Resolve providers
export interface ProviderRequestItem {
  name: string;
  version: string;
  versionResolution: 'exact' | 'patch' | 'minor';
}

export interface ProviderResolveItem {
  provider_name: string;
  version: string;
}

// API request parameters
export interface ProvidersListParams {
  search?: string;
  hosting?: string;
  hostingTypes?: string;
  wireFormat?: string;
  wireFormats?: string;
  offset?: number;
  limit?: number;
}

export interface ModelsListParams {
  search?: string;
  provider?: string;
  status?: string;
  sort?: ModelSort;
  order?: SortOrder;
  offset?: number;
  limit?: number;
}

export interface ProviderVersionsParams {
  offset?: number;
  limit?: number;
}

// UI state types
export interface FilterState {
  search: string;
  hostingTypes: string[];
  wireFormats: string[];
  offset: number;
  limit: number;
}

export type ViewMode = 'grid' | 'list';

export interface ProviderCardProps {
  provider: Provider;
  viewMode?: ViewMode;
}

export interface ProviderHeaderProps {
  summary: Provider;
  versionDetail?: Provider;
}

export interface DocsTabViewProps {
  providerName: string;
  version: string;
}

// Error types
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public details?: Record<string, unknown>
  ) {
    super(message);
    this.name = 'ApiError';
  }
}
