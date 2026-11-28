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

// Unified Policy type - matches API spec Policy schema
export interface Policy {
  name: string;
  version: string;
  displayName: string;
  description?: string;
  provider: string;
  categories: string[];
  logoUrl?: string;
  bannerUrl?: string;
  isLatest: boolean;
}

// Documentation types
export interface DocsIndexData {
  policy: string;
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

// Health check
export interface HealthData {
  status: string;
  timestamp: string;
}

// Resolve policies
export interface PolicyRequestItem {
  name: string;
  version: string;
  versionResolution: 'exact' | 'patch' | 'minor';
}

export interface PolicyResolveItem {
  policy_name: string;
  version: string;
}

// API request parameters
export interface PoliciesListParams {
  search?: string;
  category?: string;
  categories?: string;
  provider?: string;
  providers?: string;
  offset?: number;
  limit?: number;
}

export interface PolicyVersionsParams {
  offset?: number;
  limit?: number;
}

// UI state types
export interface FilterState {
  search: string;
  categories: string[];
  providers: string[];
  offset: number;
  limit: number;
}

export type ViewMode = 'grid' | 'list';

export interface PolicyCardProps {
  policy: Policy;
  viewMode?: ViewMode;
}

export interface PolicyHeaderProps {
  summary: Policy;
  versionDetail?: Policy;
}

export interface DocsTabViewProps {
  policyName: string;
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
