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

import { describe, expect, it, vi } from 'vitest';
import { ModelHubApiClient } from './apiClient';
import { API_CONFIG } from './constants';
import { ApiError, Provider } from './types';

const BASE = API_CONFIG.BASE_URL;

/** Replaces fetch with one that answers every request with the given response. */
function mockFetch(body: string, init: ResponseInit = { status: 200 }) {
  const fetchMock = vi.fn(async () => new Response(body, init));
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

const requestedUrl = (fetchMock: ReturnType<typeof mockFetch>) =>
  String((fetchMock.mock.calls[0] as unknown[])[0]);

describe('ModelHubApiClient', () => {
  it('resolves a relative icon URL against the API base URL', () => {
    const client = new ModelHubApiClient();
    const provider = {
      name: 'openai',
      iconUrl: 'providers/openai/versions/1.0/icon',
    } as Provider;
    expect(client.getIconUrl(provider)).toBe(
      `${BASE}/providers/openai/versions/1.0/icon`
    );
    expect(
      client.getIconUrl({ ...provider, iconUrl: undefined })
    ).toBeUndefined();
  });

  it('lists models with only the set query parameters', async () => {
    const fetchMock = mockFetch(
      JSON.stringify({ count: 0, data: [], pagination: {}, meta: {} })
    );
    await new ModelHubApiClient().listModels({
      provider: 'openai',
      search: '',
      sort: 'inputCost',
      order: 'desc',
    });
    expect(requestedUrl(fetchMock)).toBe(
      `${BASE}/models?provider=openai&sort=inputCost&order=desc`
    );
  });

  it('keeps the slashes of a model name as path segments', async () => {
    const fetchMock = mockFetch(JSON.stringify({ data: {}, meta: {} }));
    await new ModelHubApiClient().getModel('openai', '1024-x-1024/dall e');
    expect(requestedUrl(fetchMock)).toBe(
      `${BASE}/models/openai/1024-x-1024/dall%20e`
    );
  });

  it('returns templates as text, the platform template pretty-printed', async () => {
    mockFetch('{"id":"openai"}');
    await expect(
      new ModelHubApiClient().getProviderPlatformTemplate('openai', '1.0')
    ).resolves.toBe('{\n  "id": "openai"\n}');

    const fetchMock = mockFetch('kind: LlmProviderTemplate\n');
    await expect(
      new ModelHubApiClient().getProviderGatewayTemplate('openai', '1.0')
    ).resolves.toBe('kind: LlmProviderTemplate\n');
    expect(requestedUrl(fetchMock)).toBe(
      `${BASE}/providers/openai/versions/1.0/templates/gateway`
    );
  });

  it('turns an error response into an ApiError', async () => {
    mockFetch(
      JSON.stringify({ code: 404, message: 'Provider template not found' }),
      { status: 404 }
    );
    const error = await new ModelHubApiClient()
      .getProviderPlatformTemplate('vllm', '1.0')
      .catch(e => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({
      status: 404,
      message: 'Provider template not found',
    });
  });
});
