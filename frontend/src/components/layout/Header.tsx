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
  AppBar,
  Toolbar,
  Button,
  Box,
  Container,
  useMediaQuery,
} from '@wso2/oxygen-ui';
import { useTheme } from '@wso2/oxygen-ui';
import { Link, useLocation } from 'react-router-dom';
import { ThemeToggle } from '@/components/common/ThemeToggle';
import { ROUTES } from '@/lib/constants';
import ChoreoLabsLogoWhite from '@/images/Logo/ChoreoLabs-White.svg';
import ChoreoLabsLogoNavy from '@/images/Logo/ChoreoLabs-Navy.svg';
import { useTheme as useColorMode } from '@/contexts/ThemeContext';

const navigationItems: { label: string; path: string }[] = [
  { label: 'Models', path: ROUTES.HOME },
  { label: 'Providers', path: ROUTES.PROVIDERS },
  { label: 'Compare', path: ROUTES.COMPARE },
];

export function Header() {
  const theme = useTheme();
  const { mode } = useColorMode();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const location = useLocation();

  const isActivePath = (path: string) => {
    return location.pathname === path;
  };

  const renderDesktopNav = () => (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
      {navigationItems.map(item => {
        const active = isActivePath(item.path);
        return (
          <Button
            key={item.path}
            component={Link}
            to={item.path}
            sx={{
              color: active ? 'primary.main' : 'text.secondary',
              fontWeight: active ? 700 : 500,
              textTransform: 'none',
              px: 2.5,
              py: 1,
              borderRadius: 2,
              backgroundColor: active ? 'action.selected' : 'transparent',
              border: active ? '1px solid' : '1px solid transparent',
              '&:hover': {
                backgroundColor: 'action.hover',
                borderColor: 'divider',
              },
            }}
          >
            {item.label}
          </Button>
        );
      })}

      <Box sx={{ ml: 1 }}>
        <ThemeToggle />
      </Box>
    </Box>
  );

  const renderMobileNav = () => (
    <Box sx={{ display: 'flex', alignItems: 'center' }}>
      <ThemeToggle />
    </Box>
  );

  return (
    <AppBar
      position="sticky"
      elevation={0}
      color="inherit"
      sx={{
        bgcolor: 'background.paper',
        color: 'text.primary',
        backgroundImage: 'none',
        borderBottom: 1,
        borderColor: 'divider',
        boxShadow: 'none',
      }}
    >
      <Container
        maxWidth={false}
        sx={{
          maxWidth: '1600px',
          mx: 'auto',
          px: { xs: 2, sm: 3, md: 4 },
          position: 'relative',
        }}
      >
        <Toolbar
          sx={{
            justifyContent: 'space-between',
            py: 0,
            minHeight: { xs: 48, sm: 52 },
          }}
        >
          {/* Logo */}
          <Box
            component={Link}
            to={ROUTES.HOME}
            sx={{
              display: 'flex',
              alignItems: 'center',
              textDecoration: 'none',
              color: 'inherit',
            }}
          >
            <Box
              component="img"
              src={mode === 'dark' ? ChoreoLabsLogoWhite : ChoreoLabsLogoNavy}
              alt="Choreo Labs"
              sx={{
                height: { xs: 18, sm: 22 },
                width: 'auto',
                minWidth: 96,
                maxWidth: { xs: 130, sm: 160, md: 170 },
                objectFit: 'contain',
                '&:error': {
                  display: 'none',
                },
              }}
              onError={e => {
                // Fallback to simple text if image fails to load
                const target = e.target as HTMLImageElement;
                target.style.display = 'none';
                const parent = target.parentElement;
                if (parent) {
                  parent.innerHTML = `<span style="color: inherit; font-size: 1.2rem; font-weight: 700;">Model Hub</span>`;
                }
              }}
            />
          </Box>

          {isMobile ? renderMobileNav() : renderDesktopNav()}
        </Toolbar>
      </Container>
    </AppBar>
  );
}
