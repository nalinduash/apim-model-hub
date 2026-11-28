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

import {
  BaseResponse,
  PaginatedResponse,
  Provider,
  Model,
  ModelsListParams,
  ProvidersListParams,
  ProviderVersionsParams,
  ApiError,
  ProviderRequestItem,
  ProviderResolveItem,
  HealthData,
} from './types';
import { API_CONFIG, TIMING } from './constants';
import { MESSAGES } from './constants/messages';
// Helper utilities can be added here if needed

/**
 * Central API client for Model Hub backend
 */
class ModelHubApiClient {
  private baseUrl: string;
  private timeout: number;

  constructor() {
    this.baseUrl = window.config?.apiUrl || API_CONFIG.BASE_URL;
    this.timeout = TIMING.API_TIMEOUT;
  }

  /**
   * Generic fetch wrapper with error handling
   */
  private async fetchWithError<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseUrl}${endpoint}`;

    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), this.timeout);

    try {
      const response = await fetch(url, {
        ...options,
        signal: controller.signal,
        headers: {
          'Content-Type': 'application/json',
          ...options.headers,
        },
      });

      clearTimeout(timeoutId);

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new ApiError(
          response.status,
          errorData.code?.toString() || 'HTTP_ERROR',
          errorData.message ||
            `HTTP ${response.status}: ${response.statusText}`,
          {
            description: errorData.description,
            moreInfo: errorData.moreInfo,
            errors: errorData.error,
          }
        );
      }

      return await response.json();
    } catch (error) {
      clearTimeout(timeoutId);

      if (error instanceof ApiError) {
        throw error;
      }

      if (error instanceof Error) {
        if (error.name === 'AbortError') {
          throw new ApiError(408, 'TIMEOUT', MESSAGES.ERROR_TIMEOUT);
        }
        throw new ApiError(0, 'NETWORK_ERROR', MESSAGES.ERROR_NETWORK);
      }

      throw new ApiError(0, 'UNKNOWN_ERROR', MESSAGES.ERROR_UNKNOWN);
    }
  }

  /**
   * Build query string from parameters
   */
  private buildQueryString(params: object): string {
    const searchParams = new URLSearchParams();

    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== '') {
        if (Array.isArray(value) && value.length > 0) {
          // Convert array to comma-separated string for API spec compliance
          searchParams.append(key, value.join(','));
        } else if (!Array.isArray(value)) {
          searchParams.append(key, String(value));
        }
      }
    });

    const queryString = searchParams.toString();
    return queryString ? `?${queryString}` : '';
  }

  /**
   * Health check endpoint
   */
  async healthCheck(): Promise<BaseResponse<HealthData>> {
    return this.fetchWithError('/internal/health');
  }

  /**
   * List all providers with filtering and pagination
   */
  async listProviders(
    params: ProvidersListParams = {}
  ): Promise<PaginatedResponse<Provider[]>> {
    const queryString = this.buildQueryString(params);
    return this.fetchWithError(`/providers${queryString}`);
  }

  /**
   * Retrieve multiple providers with strategy-based version selection
   */
  async resolveProviders(
    requests: ProviderRequestItem[]
  ): Promise<BaseResponse<ProviderResolveItem[]>> {
    return this.fetchWithError('/providers/resolve', {
      method: 'POST',
      body: JSON.stringify(requests),
    });
  }

  /**
   * Get all available hosting types
   */
  async getHostingTypes(): Promise<BaseResponse<string[]>> {
    return this.fetchWithError('/providers/hosting-types');
  }

  /**
   * Get all available outbound templates
   */
  async getOutboundTemplates(): Promise<BaseResponse<string[]>> {
    return this.fetchWithError('/providers/outbound-templates');
  }

  /**
   * Get provider summary with latest version
   */
  async getProviderSummary(name: string): Promise<BaseResponse<Provider>> {
    const encodedName = encodeURIComponent(name);
    return this.fetchWithError(`/providers/${encodedName}`);
  }

  /**
   * List provider versions
   */
  async listProviderVersions(
    name: string,
    params: ProviderVersionsParams = {}
  ): Promise<PaginatedResponse<Provider[]>> {
    const encodedName = encodeURIComponent(name);
    const queryString = this.buildQueryString(params);
    return this.fetchWithError(
      `/providers/${encodedName}/versions${queryString}`
    );
  }

  /**
   * Get latest provider version
   */
  async getLatestVersion(name: string): Promise<BaseResponse<Provider>> {
    const encodedName = encodeURIComponent(name);
    return this.fetchWithError(`/providers/${encodedName}/versions/latest`);
  }

  /**
   * Get provider version metadata
   */
  async getProviderVersionDetail(
    name: string,
    version: string
  ): Promise<BaseResponse<Provider>> {
    const encodedName = encodeURIComponent(name);
    const encodedVersion = encodeURIComponent(version);
    return this.fetchWithError(
      `/providers/${encodedName}/versions/${encodedVersion}`
    );
  }

  /**
   * Get raw provider definition YAML
   */
  async getProviderDefinition(name: string, version: string): Promise<string> {
    const encodedName = encodeURIComponent(name);
    const encodedVersion = encodeURIComponent(version);
    const url = `${this.baseUrl}/providers/${encodedName}/versions/${encodedVersion}/definition`;

    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), this.timeout);

    try {
      const response = await fetch(url, {
        signal: controller.signal,
        headers: {
          Accept: 'text/yaml',
        },
      });

      clearTimeout(timeoutId);

      if (!response.ok) {
        throw new ApiError(
          response.status,
          'HTTP_ERROR',
          `HTTP ${response.status}: ${response.statusText}`
        );
      }

      return await response.text();
    } catch (error) {
      clearTimeout(timeoutId);

      if (error instanceof ApiError) {
        throw error;
      }

      if (error instanceof Error) {
        if (error.name === 'AbortError') {
          throw new ApiError(408, 'TIMEOUT', MESSAGES.ERROR_TIMEOUT);
        }
        throw new ApiError(0, 'NETWORK_ERROR', MESSAGES.ERROR_NETWORK);
      }

      throw new ApiError(0, 'UNKNOWN_ERROR', MESSAGES.ERROR_UNKNOWN);
    }
  }

  /**
   * List the models of every provider's latest version with filtering, sorting and pagination
   */
  async listModels(
    params: ModelsListParams = {}
  ): Promise<PaginatedResponse<Model[]>> {
    const queryString = this.buildQueryString(params);
    return this.fetchWithError(`/models${queryString}`);
  }

  /**
   * Get a model of a provider's latest version (the model name may hold "/")
   */
  async getModel(provider: string, name: string): Promise<BaseResponse<Model>> {
    const encodedProvider = encodeURIComponent(provider);
    const encodedName = name.split('/').map(encodeURIComponent).join('/');
    return this.fetchWithError(`/models/${encodedProvider}/${encodedName}`);
  }

  /**
   * Get raw gateway template YAML (the LlmProviderTemplate the gateway imports)
   */
  async getProviderGatewayTemplate(
    name: string,
    version: string
  ): Promise<string> {
    const encodedName = encodeURIComponent(name);
    const encodedVersion = encodeURIComponent(version);
    return this.fetchText(
      `/providers/${encodedName}/versions/${encodedVersion}/templates/gateway`,
      'text/yaml'
    );
  }

  /**
   * Get raw platform template JSON (the template AI Workspace imports)
   */
  async getProviderPlatformTemplate(
    name: string,
    version: string
  ): Promise<string> {
    const encodedName = encodeURIComponent(name);
    const encodedVersion = encodeURIComponent(version);
    const template = await this.fetchText(
      `/providers/${encodedName}/versions/${encodedVersion}/templates/platform`,
      'application/json'
    );
    return JSON.stringify(JSON.parse(template), null, 2);
  }

  /**
   * Fetch a raw document (not wrapped in the response envelope) as text
   */
  private async fetchText(endpoint: string, accept: string): Promise<string> {
    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), this.timeout);

    try {
      const response = await fetch(`${this.baseUrl}${endpoint}`, {
        signal: controller.signal,
        headers: {
          Accept: accept,
        },
      });

      clearTimeout(timeoutId);

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new ApiError(
          response.status,
          errorData.code?.toString() || 'HTTP_ERROR',
          errorData.message || `HTTP ${response.status}: ${response.statusText}`
        );
      }

      return await response.text();
    } catch (error) {
      clearTimeout(timeoutId);

      if (error instanceof ApiError) {
        throw error;
      }

      if (error instanceof Error) {
        if (error.name === 'AbortError') {
          throw new ApiError(408, 'TIMEOUT', MESSAGES.ERROR_TIMEOUT);
        }
        throw new ApiError(0, 'NETWORK_ERROR', MESSAGES.ERROR_NETWORK);
      }

      throw new ApiError(0, 'UNKNOWN_ERROR', MESSAGES.ERROR_UNKNOWN);
    }
  }

  /**
   * Get asset URL for provider-specific assets
   */
  getAssetUrl(provider: string, version: string, file: string): string {
    const encodedProvider = encodeURIComponent(provider);
    const encodedVersion = encodeURIComponent(version);
    const encodedFile = encodeURIComponent(file);
    return `${this.baseUrl}/assets/${encodedProvider}/${encodedVersion}/${encodedFile}`;
  }

  /**
   * Get the icon URL of a provider version (the API returns it relative to its base URL)
   */
  getIconUrl(provider: Provider): string | undefined {
    return provider.iconUrl ? `${this.baseUrl}/${provider.iconUrl}` : undefined;
  }

  /**
   * Get global asset URL
   */
  getGlobalAssetUrl(filename: string): string {
    const encodedFilename = encodeURIComponent(filename);
    return `${this.baseUrl}/assets/global/${encodedFilename}`;
  }

  /**
   * Prefetch multiple providers for better performance
   */
  async prefetchProviders(names: string[]): Promise<void> {
    const promises = names.map(
      name => this.getProviderSummary(name).catch(() => null) // Ignore errors for prefetch
    );
    await Promise.all(promises);
  }
}

// Export singleton instance
export const apiClient = new ModelHubApiClient();

// Export class for testing or custom instances
export { ModelHubApiClient };
