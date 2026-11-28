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

import { FilterState, Model, ProvidersListParams } from './types';
import { PAGINATION_DEFAULTS } from './constants';

/**
 * Converts filter state to API query parameters
 */
export function filterStateToParams(filters: FilterState): ProvidersListParams {
  const params: ProvidersListParams = {};

  if (filters.search.trim()) {
    params.search = filters.search.trim();
  }

  if (filters.hostingTypes.length > 0) {
    params.hostingTypes = filters.hostingTypes.join(',');
  }

  if (filters.outboundTemplates.length > 0) {
    params.outboundTemplates = filters.outboundTemplates.join(',');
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
    hostingTypes: parseArrayParam(searchParams.get('hostingTypes')),
    outboundTemplates: parseArrayParam(searchParams.get('outboundTemplates')),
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

  if (filters.hostingTypes.length > 0) {
    params.set('hostingTypes', filters.hostingTypes.join(','));
  }

  if (filters.outboundTemplates.length > 0) {
    params.set('outboundTemplates', filters.outboundTemplates.join(','));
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
  providerDetail: (providerName: string) =>
    generateRoute('/providers/:name', { name: providerName }),
  // The model name may hold "/", so it is encoded whole and matched as the rest of the path
  modelDetail: (providerName: string, modelName: string) =>
    `/models/${encodeURIComponent(providerName)}/${encodeURIComponent(modelName)}`,
};

/**
 * A model picked for comparison is kept in the URL as "provider/name"
 */
export function toModelRef(model: { provider: string; name: string }): string {
  return `${model.provider}/${model.name}`;
}

/**
 * The provider name holds no "/", so the first one splits the reference
 */
export function parseModelRef(
  ref: string
): { provider: string; name: string } | undefined {
  const slashIndex = ref.indexOf('/');
  if (slashIndex <= 0 || slashIndex === ref.length - 1) return undefined;
  return {
    provider: ref.slice(0, slashIndex),
    name: ref.slice(slashIndex + 1),
  };
}

/**
 * Reads a numeric field of a model's pricing entry
 */
export function getPricingNumber(
  model: Model,
  field: string
): number | undefined {
  const value = model.pricing[field];
  return typeof value === 'number' ? value : undefined;
}

/**
 * Converts a per-token price to the per-million-tokens price providers publish
 */
export function toPricePerMillion(
  perToken: number | undefined
): number | undefined {
  return perToken === undefined ? undefined : perToken * 1_000_000;
}

/**
 * Formats US dollars, with enough digits for small prices
 */
export function formatUsd(value: number | undefined): string {
  if (value === undefined) return '—';
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: value !== 0 && Math.abs(value) < 0.01 ? 6 : 4,
  }).format(value);
}

/**
 * Formats a token count compactly, e.g. 128000 -> "128K"
 */
export function formatTokens(value: number | undefined): string {
  if (value === undefined) return '—';
  return new Intl.NumberFormat('en-US', {
    notation: 'compact',
    maximumFractionDigits: 1,
  }).format(value);
}

/**
 * Turns a pricing field into a label, e.g. "input_cost_per_token" -> "Input cost per token"
 */
export function toFieldLabel(field: string): string {
  return capitalize(field.replace(/_/g, ' '));
}

/**
 * Provider docs are authored with repo-relative links of the canonical shape
 * `../../../<provider>/v<major>.<minor>/docs/<file>.md`, which is what resolves
 * when the docs are browsed in Git. On the hub the markdown is served from blob
 * storage, where each provider version is uploaded as an isolated `docs/` folder,
 * so sibling providers are not reachable by any relative path. Such links are
 * therefore mapped to the hub's own provider route instead of being resolved
 * against the storage base URL.
 */
const PROVIDER_DOC_LINK =
  /^(?:\.\.\/)+([^/]+)\/v(\d+(?:\.\d+)+)\/docs\/[^/]+\.md$/;

export function toProviderRoute(url: string): string | null {
  const [path, hash] = url.split('#');
  const match = PROVIDER_DOC_LINK.exec(path);
  if (!match) return null;
  const [, provider, version] = match;
  const route = `/providers/${encodeURIComponent(provider)}?version=${encodeURIComponent(version)}`;
  return hash ? `${route}#${hash}` : route;
}

export const isInternalRoute = (href?: string): href is string =>
  typeof href === 'string' && href.startsWith('/providers/');
