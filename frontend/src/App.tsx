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
  BrowserRouter as Router,
  Routes,
  Route,
  Navigate,
} from 'react-router-dom';
import { ROUTES } from '@/lib/constants';
import { ThemeProvider } from './contexts/ThemeContext';
import { AppDataProvider } from './contexts/AppDataContext';
import { ErrorBoundary } from '@/components/common/ErrorBoundary';
import { AppLayout } from '@/components/layout/AppLayout';
import { HomePage } from '@/pages/HomePage';
import { ProviderDetailPage } from '@/pages/ProviderDetailPage';
import { ProvidersPage } from '@/pages/ProvidersPage';
import { ModelDetailPage } from '@/pages/ModelDetailPage';
import { ComparePage } from '@/pages/ComparePage';
import { CustomProviderGuidePage } from '@/pages/ProviderDevelopmentGuidePage';

export function App() {
  // Derived from the <base> tag index.html injects at runtime, so the mount
  // paths are defined in exactly one place and nothing per-environment (e.g. a
  // deployed config.js) has to agree with them.
  const basePath = new URL(document.baseURI).pathname;
  const basename = basePath.replace(/\/$/, '') || '/';
  return (
    <ErrorBoundary>
      <ThemeProvider>
        <AppDataProvider>
          <Router basename={basename}>
            <AppLayout>
              <Routes>
                <Route path={ROUTES.HOME} element={<HomePage />} />
                <Route path={ROUTES.PROVIDERS} element={<ProvidersPage />} />
                <Route
                  path={ROUTES.PROVIDER_DETAIL}
                  element={<ProviderDetailPage />}
                />
                <Route
                  path={ROUTES.MODELS}
                  element={<Navigate to={ROUTES.HOME} replace />}
                />
                <Route
                  path={ROUTES.MODEL_DETAIL}
                  element={<ModelDetailPage />}
                />
                <Route path={ROUTES.COMPARE} element={<ComparePage />} />
                <Route
                  path={ROUTES.PROVIDER_GUIDE}
                  element={<CustomProviderGuidePage />}
                />
              </Routes>
            </AppLayout>
          </Router>
        </AppDataProvider>
      </ThemeProvider>
    </ErrorBoundary>
  );
}
