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

import { describe, expect, it } from 'vitest';
import { Model } from './types';
import {
  toFieldLabel,
  filterStateToParams,
  formatTokens,
  formatUsd,
  toModelRef,
  paramsToFilterState,
  parseModelRef,
  toPricePerMillion,
  getPricingNumber,
  routes,
} from './utils';

const model: Model = {
  provider: 'openai',
  name: 'gpt-4o',
  status: 'unverified',
  pricing: { input_cost_per_token: 2.5e-6, provider: 'openai' },
};

describe('pricing helpers', () => {
  it('reads only numeric pricing fields', () => {
    expect(getPricingNumber(model, 'input_cost_per_token')).toBe(2.5e-6);
    expect(getPricingNumber(model, 'provider')).toBeUndefined();
    expect(getPricingNumber(model, 'missing')).toBeUndefined();
  });

  it('shows per-token prices per million tokens', () => {
    expect(toPricePerMillion(2.5e-6)).toBeCloseTo(2.5);
    expect(toPricePerMillion(undefined)).toBeUndefined();
  });

  it('formats dollars with enough digits for small prices', () => {
    expect(formatUsd(2.5)).toBe('$2.50');
    expect(formatUsd(0)).toBe('$0.00');
    expect(formatUsd(0.0004)).toBe('$0.0004');
    expect(formatUsd(undefined)).toBe('—');
  });

  it('formats token counts compactly', () => {
    expect(formatTokens(128000)).toBe('128K');
    expect(formatTokens(1048576)).toBe('1M');
    expect(formatTokens(undefined)).toBe('—');
  });

  it('turns pricing fields into labels', () => {
    expect(toFieldLabel('input_cost_per_token')).toBe('Input cost per token');
  });
});

describe('model references', () => {
  it('round-trips a model whose name holds a slash', () => {
    const ref = toModelRef({
      provider: 'openai',
      name: '1024-x-1024/dall-e-2',
    });
    expect(ref).toBe('openai/1024-x-1024/dall-e-2');
    expect(parseModelRef(ref)).toEqual({
      provider: 'openai',
      name: '1024-x-1024/dall-e-2',
    });
  });

  it('rejects references without a provider or a name', () => {
    expect(parseModelRef('gpt-4o')).toBeUndefined();
    expect(parseModelRef('/gpt-4o')).toBeUndefined();
    expect(parseModelRef('openai/')).toBeUndefined();
  });

  it('encodes the whole model name in its route', () => {
    expect(routes.modelDetail('openai', '1024-x-1024/dall-e-2')).toBe(
      '/models/openai/1024-x-1024%2Fdall-e-2'
    );
    expect(routes.providerDetail('azure-openai')).toBe(
      '/providers/azure-openai'
    );
  });
});

describe('provider filters', () => {
  it('reads hosting types and outbound templates from the URL', () => {
    const filters = paramsToFilterState(
      new URLSearchParams(
        'search=open&hostingTypes=hosted,self-hosted&outboundTemplates=openai&offset=20'
      )
    );
    expect(filters).toEqual({
      search: 'open',
      hostingTypes: ['hosted', 'self-hosted'],
      outboundTemplates: ['openai'],
      offset: 20,
      limit: 20,
    });
  });

  it('sends only the filters that are set', () => {
    expect(
      filterStateToParams({
        search: ' open ',
        hostingTypes: ['hosted'],
        outboundTemplates: [],
        offset: 0,
        limit: 20,
      })
    ).toEqual({ search: 'open', hostingTypes: 'hosted' });
  });
});
