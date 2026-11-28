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

import { FilterState, PoliciesListParams } from './types';
import { PAGINATION_DEFAULTS } from './constants';

/**
 * Converts filter state to API query parameters
 */
export function filterStateToParams(filters: FilterState): PoliciesListParams {
  const params: PoliciesListParams = {};

  if (filters.search.trim()) {
    params.search = filters.search.trim();
  }

  if (filters.categories.length > 0) {
    params.categories = filters.categories.join(',');
  }

  if (filters.providers.length > 0) {
    params.providers = filters.providers.join(',');
  }

  // Convert offset/limit to API parameters
  if (filters.offset > 0) {
    params.offset = filters.offset;
  }

  if (filters.limit !== PAGINATION_DEFAULTS.LIMIT) {
    params.limit = filters.limit;
  }

  return params;
}

/**
 * Converts URL search params to filter state
 */
export function paramsToFilterState(
  searchParams: URLSearchParams
): FilterState {
  const parseArrayParam = (param: string | null): string[] => {
    if (!param) return [];
    return param.split(',').filter(item => item.trim());
  };

  const offset = parseInt(searchParams.get('offset') || '0', 10);
  const limit = parseInt(
    searchParams.get('limit') || PAGINATION_DEFAULTS.LIMIT.toString(),
    10
  );

  return {
    search: searchParams.get('search') || '',
    categories: parseArrayParam(searchParams.get('categories')),
    providers: parseArrayParam(searchParams.get('providers')),
    offset: Math.max(0, offset),
    limit: Math.max(1, Math.min(limit, PAGINATION_DEFAULTS.MAX_LIMIT)),
  };
}

/**
 * Updates URL search params from filter state
 */
export function updateUrlParams(
  filters: FilterState,
  navigate: (path: string) => void,
  currentPath: string
) {
  const params = new URLSearchParams();

  if (filters.search.trim()) {
    params.set('search', filters.search.trim());
  }

  if (filters.categories.length > 0) {
    params.set('categories', filters.categories.join(','));
  }

  if (filters.providers.length > 0) {
    params.set('providers', filters.providers.join(','));
  }

  // Use offset/limit directly in URLs
  if (filters.offset > 0) {
    params.set('offset', filters.offset.toString());
  }

  if (filters.limit !== PAGINATION_DEFAULTS.LIMIT) {
    params.set('limit', filters.limit.toString());
  }

  const queryString = params.toString();
  const newPath = queryString ? `${currentPath}?${queryString}` : currentPath;
  navigate(newPath);
}

/**
 * Formats a date string for display
 */
export function formatDate(dateString: string): string {
  try {
    const date = new Date(dateString);
    return date.toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  } catch {
    return dateString;
  }
}

/**
 * Checks if a version is the latest version
 */
export function isLatestVersion(
  version: string,
  latestVersion?: string
): boolean {
  return latestVersion ? version === latestVersion : false;
}

/**
 * Capitalizes the first letter of a string
 */
export function capitalize(str: string): string {
  return str.charAt(0).toUpperCase() + str.slice(1);
}

/**
 * Creates a copy button handler for code blocks
 */
export function copyToClipboard(text: string): Promise<boolean> {
  if (navigator.clipboard) {
    return navigator.clipboard
      .writeText(text)
      .then(() => true)
      .catch(() => false);
  }

  // Fallback for older browsers
  try {
    const textArea = document.createElement('textarea');
    textArea.value = text;
    document.body.appendChild(textArea);
    textArea.focus();
    textArea.select();
    const successful = document.execCommand('copy');
    document.body.removeChild(textArea);
    return Promise.resolve(successful);
  } catch {
    return Promise.resolve(false);
  }
}

/**
 * Generate a route path for navigation
 */
export function generateRoute(
  template: string,
  params: Record<string, string>
): string {
  let path = template;
  Object.entries(params).forEach(([key, value]) => {
    path = path.replace(`:${key}`, encodeURIComponent(value));
  });
  return path;
}

// Route generators
export const routes = {
  policyDetail: (policyName: string) =>
    generateRoute('/policies/:name', { name: policyName }),
};

/**
 * Policy docs are authored with repo-relative links of the canonical shape
 * `../../../<policy>/v<major>.<minor>/docs/<file>.md`, which is what resolves
 * when the docs are browsed in Git. On the hub the markdown is served from blob
 * storage, where each policy version is uploaded as an isolated `docs/` folder,
 * so sibling policies are not reachable by any relative path. Such links are
 * therefore mapped to the hub's own policy route instead of being resolved
 * against the storage base URL.
 */
const POLICY_DOC_LINK =
  /^(?:\.\.\/)+([^/]+)\/v(\d+(?:\.\d+)+)\/docs\/[^/]+\.md$/;

export function toPolicyRoute(url: string): string | null {
  const [path, hash] = url.split('#');
  const match = POLICY_DOC_LINK.exec(path);
  if (!match) return null;
  const [, policy, version] = match;
  const route = `/policies/${encodeURIComponent(policy)}?version=${encodeURIComponent(version)}`;
  return hash ? `${route}#${hash}` : route;
}

export const isInternalRoute = (href?: string): href is string =>
  typeof href === 'string' && href.startsWith('/policies/');
