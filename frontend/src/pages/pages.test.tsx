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

import { render, screen, within } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { ThemeProvider } from '@/contexts/ThemeContext';
import { apiClient } from '@/lib/apiClient';
import { ROUTES } from '@/lib/constants';
import { Model, Provider } from '@/lib/types';
import { ModelsPage } from './ModelsPage';
import { ModelDetailPage } from './ModelDetailPage';
import { ComparePage } from './ComparePage';

const meta = { trace_id: '', timestamp: '', request_id: '' };

const openai: Provider = {
  name: 'openai',
  version: '1.0',
  displayName: 'OpenAI',
  provider: 'WSO2',
  hosting: 'hosted',
  wireFormat: 'openai',
  modelCount: 2,
  isLatest: true,
};

const gpt4o: Model = {
  provider: 'openai',
  name: 'gpt-4o',
  status: 'unverified',
  pricing: {
    input_cost_per_token: 2.5e-6,
    output_cost_per_token: 1e-5,
    max_input_tokens: 128000,
  },
};

const dallE: Model = {
  provider: 'openai',
  name: '1024-x-1024/dall-e-2',
  status: 'verified',
  deprecationDate: '2026-12-31',
  successor: 'gpt-image-1',
  pricing: { input_cost_per_pixel: 1.9e-8 },
};

const page = <T,>(data: T[]) => ({
  count: data.length,
  data,
  pagination: { offset: 0, limit: 20, total: data.length },
  meta,
});

function renderAt(path: string) {
  return render(
    <ThemeProvider>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path={ROUTES.MODELS} element={<ModelsPage />} />
          <Route path={ROUTES.MODEL_DETAIL} element={<ModelDetailPage />} />
          <Route path={ROUTES.COMPARE} element={<ComparePage />} />
        </Routes>
      </MemoryRouter>
    </ThemeProvider>
  );
}

describe('ModelsPage', () => {
  it('lists the models with their prices per million tokens', async () => {
    vi.spyOn(apiClient, 'listProviders').mockResolvedValue(page([openai]));
    const listModels = vi
      .spyOn(apiClient, 'listModels')
      .mockResolvedValue(page([gpt4o, dallE]));

    renderAt('/models?provider=openai&sort=inputCost&order=desc');

    expect(await screen.findByText('gpt-4o')).toBeInTheDocument();
    expect(screen.getByText('1024-x-1024/dall-e-2')).toBeInTheDocument();
    expect(screen.getByText('$2.50')).toBeInTheDocument();
    expect(screen.getByText('128K')).toBeInTheDocument();
    expect(screen.getByText('2 models')).toBeInTheDocument();

    // The filters come from the URL
    expect(listModels).toHaveBeenCalledWith(
      expect.objectContaining({
        provider: 'openai',
        sort: 'inputCost',
        order: 'desc',
      })
    );
  });
});

describe('ModelDetailPage', () => {
  it('shows a model whose name holds a slash, with every pricing field', async () => {
    const getModel = vi
      .spyOn(apiClient, 'getModel')
      .mockResolvedValue({ data: dallE, meta });
    vi.spyOn(apiClient, 'getProviderSummary').mockResolvedValue({
      data: openai,
      meta,
    });

    renderAt('/models/openai/1024-x-1024%2Fdall-e-2');

    expect(
      await screen.findByRole('heading', { name: '1024-x-1024/dall-e-2' })
    ).toBeInTheDocument();
    expect(getModel).toHaveBeenCalledWith('openai', '1024-x-1024/dall-e-2');
    expect(screen.getByText('input_cost_per_pixel')).toBeInTheDocument();
    expect(screen.getByText('Verified')).toBeInTheDocument();
    expect(
      screen.getByText(/The provider retires this model on 2026-12-31/)
    ).toBeInTheDocument();
    expect(
      screen.getByRole('link', { name: 'Compare with other models' })
    ).toHaveAttribute('href', '/compare?m=openai%2F1024-x-1024%2Fdall-e-2');
  });
});

describe('ComparePage', () => {
  it('asks for two models before comparing', () => {
    vi.spyOn(apiClient, 'listModels').mockResolvedValue(page([]));
    renderAt('/compare?m=openai/gpt-4o');
    expect(screen.getByText('Pick models to compare')).toBeInTheDocument();
  });

  it('marks the lowest price in each row', async () => {
    const cheaper: Model = {
      provider: 'gemini',
      name: 'gemini-2.0-flash',
      status: 'unverified',
      pricing: { input_cost_per_token: 1e-7, output_cost_per_token: 4e-7 },
    };
    vi.spyOn(apiClient, 'listModels').mockResolvedValue(page([]));
    vi.spyOn(apiClient, 'getModel').mockImplementation(async provider => ({
      data: provider === 'openai' ? gpt4o : cheaper,
      meta,
    }));

    renderAt('/compare?m=openai/gpt-4o&m=gemini/gemini-2.0-flash');

    const inputRow = (
      await screen.findByRole('rowheader', { name: 'Input' })
    ).closest('tr')!;
    expect(within(inputRow).getByText('$2.50')).toBeInTheDocument();
    expect(within(inputRow).getByText('$0.10')).toBeInTheDocument();
    expect(within(inputRow).getAllByText('lowest')).toHaveLength(1);
  });
});
