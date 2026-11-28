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
  Box,
  Container,
  Typography,
  Paper,
  Link,
  Alert,
  Stack,
  Divider,
} from '@wso2/oxygen-ui';
import * as React from 'react';

import { ROUTES } from '@/lib/constants';
import { Breadcrumb } from '@/components/nav/Breadcrumb';
import { LoadingSkeleton } from '@/components/common/LoadingSkeleton';
import { useResponsive } from '@/hooks/ui/useResponsive';

// --- If you already have your own MarkdownRenderer, you can keep it,
// but it MUST render H2 headings with `id` attributes.
// This wrapper makes it work end-to-end.
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

type TocItem = {
  level: number; // only 2 used
  text: string;
  id: string;
};

function slugify(text: string) {
  return text
    .toLowerCase()
    .trim()
    .replace(/[^\w\s-]/g, '')
    .replace(/\s+/g, '-');
}

/** ✅ Only main headings: "## Heading" (no subtitles) */
function extractHeadings(markdown: string): TocItem[] {
  return markdown
    .split('\n')
    .filter(line => /^##\s+/.test(line)) // ONLY ##
    .map(line => {
      const text = line.replace(/^##\s+/, '').trim();
      return { level: 2, text, id: slugify(text) };
    });
}

function scrollToId(id: string) {
  const el = document.getElementById(id);
  if (!el) return;

  // adjust if you have a sticky app header
  const headerOffset = 88;
  const y = el.getBoundingClientRect().top + window.scrollY - headerOffset;

  window.scrollTo({ top: y, behavior: 'smooth' });
}

/**
 * ✅ Active tracking + default to first heading initially
 */
function useActiveHeading(toc: TocItem[]) {
  const [activeId, setActiveId] = React.useState<string>('');

  React.useEffect(() => {
    if (!toc.length) return;

    // default selection
    setActiveId(prev => prev || toc[0].id);

    const ids = toc.map(t => t.id);

    const onScroll = () => {
      const threshold = 120;
      let current = '';

      for (const id of ids) {
        const el = document.getElementById(id);
        if (!el) continue;
        const top = el.getBoundingClientRect().top;
        if (top <= threshold) current = id;
      }

      setActiveId(current || toc[0].id);
    };

    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, [toc]);

  return activeId;
}

function QuickLinks({ markdown }: { markdown: string }) {
  const toc = React.useMemo(() => extractHeadings(markdown), [markdown]);
  const activeId = useActiveHeading(toc);
  const { isMobile, isTablet } = useResponsive();

  if (!toc.length || isMobile) return null;

  return (
    <Paper
      variant="outlined"
      sx={{
        width: { lg: 320, xl: 360 },
        maxWidth: isTablet ? 280 : 320,
        flexShrink: 0,
        position: 'sticky',
        top: 96,
        alignSelf: 'flex-start',
        borderRadius: 2,
        overflow: 'hidden',
        display: { xs: 'none', md: 'block' },
        maxHeight: 'calc(100vh - 120px)',
      }}
    >
      <Box sx={{ p: { xs: 1.5, md: 2.5 } }}>
        <Typography
          variant="subtitle2"
          sx={{
            fontWeight: 700,
            mb: 1,
            fontSize: { xs: '0.875rem', md: '1rem' },
          }}
        >
          Quick links
        </Typography>

        <Divider sx={{ mb: 1.5 }} />

        <Stack spacing={0.75}>
          {toc.map(item => {
            const isActive = item.id === activeId;

            return (
              <Box
                key={item.id}
                onClick={() => scrollToId(item.id)}
                role="button"
                tabIndex={0}
                sx={{
                  cursor: 'pointer',
                  userSelect: 'none',
                  py: { xs: 0.375, md: 0.5 },
                  px: { xs: 0.5, md: 0.75 },
                  borderRadius: 1,
                  display: 'flex',
                  alignItems: 'center',
                  gap: { xs: 0.75, md: 1 },
                  bgcolor: isActive ? 'action.selected' : 'transparent',
                  '&:hover': {
                    bgcolor: isActive ? 'action.focus' : 'action.hover',
                  },
                  transition: 'background-color 150ms ease',
                }}
              >
                <Box
                  sx={{
                    width: 3,
                    height: { xs: 28, md: 36 },
                    borderRadius: 99,
                    bgcolor: isActive ? 'primary.main' : 'transparent',
                    transition: 'background-color 150ms ease',
                  }}
                />

                <Typography
                  variant={isActive ? 'body1' : 'body2'}
                  sx={{
                    fontWeight: isActive ? 700 : 500,
                    color: isActive ? 'text.primary' : 'text.secondary',
                    lineHeight: 1.35,
                    fontSize: { xs: '0.8rem', md: '0.875rem' },
                  }}
                >
                  {item.text}
                </Typography>
              </Box>
            );
          })}
        </Stack>
      </Box>
    </Paper>
  );
}

function MarkdownRendererWithAnchors({ content }: { content: string }) {
  const { isMobile } = useResponsive();

  return (
    <ReactMarkdown
      remarkPlugins={[remarkGfm]}
      components={{
        h2: ({ children }) => {
          const text = String(children);
          const id = slugify(text);
          return (
            <Typography
              variant={isMobile ? 'h6' : 'h5'}
              component="h2"
              id={id}
              sx={{
                mt: { xs: 3, md: 4 },
                mb: { xs: 1, md: 1.5 },
                fontWeight: 700,
                scrollMarginTop: 100,
                fontSize: { xs: '1.25rem', sm: '1.5rem', md: '1.75rem' },
                lineHeight: { xs: 1.3, md: 1.4 },
              }}
            >
              {children}
            </Typography>
          );
        },
        h3: ({ children }) => (
          <Typography
            variant={isMobile ? 'subtitle1' : 'h6'}
            component="h3"
            sx={{
              mt: { xs: 2.5, md: 3 },
              mb: { xs: 1, md: 1.5 },
              fontWeight: 600,
              fontSize: { xs: '1.125rem', sm: '1.25rem', md: '1.5rem' },
            }}
          >
            {children}
          </Typography>
        ),
        p: ({ children }) => (
          <Typography
            variant="body1"
            sx={{
              mb: { xs: 1.25, md: 1.5 },
              color: 'text.secondary',
              fontSize: { xs: '0.875rem', sm: '1rem' },
              lineHeight: { xs: 1.6, md: 1.7 },
            }}
          >
            {children}
          </Typography>
        ),
        li: ({ children }) => (
          <Typography
            component="li"
            variant="body1"
            sx={{
              color: 'text.secondary',
              mb: { xs: 0.375, md: 0.5 },
              fontSize: { xs: '0.875rem', sm: '1rem' },
              lineHeight: { xs: 1.5, md: 1.6 },
            }}
          >
            {children}
          </Typography>
        ),
        ul: ({ children }) => (
          <Box
            component="ul"
            sx={{
              mb: { xs: 1.5, md: 2 },
              pl: { xs: 2, md: 3 },
            }}
          >
            {children}
          </Box>
        ),
        ol: ({ children }) => (
          <Box
            component="ol"
            sx={{
              mb: { xs: 1.5, md: 2 },
              pl: { xs: 2, md: 3 },
            }}
          >
            {children}
          </Box>
        ),
        blockquote: ({ children }) => (
          <Box
            component="blockquote"
            sx={{
              borderLeft: 4,
              borderColor: 'primary.main',
              pl: { xs: 1.5, md: 2 },
              py: { xs: 0.5, md: 1 },
              mb: { xs: 1.5, md: 2 },
              bgcolor: 'action.hover',
              borderRadius: 1,
              '& p': {
                mb: 0,
                fontStyle: 'italic',
              },
            }}
          >
            {children}
          </Box>
        ),
        code: ({ children }) => (
          <Typography
            component="code"
            sx={{
              // bgcolor: 'action.hover',
              px: 0.5,
              py: 0.25,
              borderRadius: 0.5,
              fontSize: { xs: '0.75rem', md: '0.875rem' },
              fontFamily: 'monospace',
            }}
          >
            {children}
          </Typography>
        ),
        pre: ({ children }) => (
          <Box
            component="pre"
            sx={{
              bgcolor: 'action.hover',
              p: { xs: 1.5, md: 2 },
              borderRadius: 1,
              mb: { xs: 1.5, md: 2 },
              overflow: 'auto',
              fontSize: { xs: '0.75rem', md: '0.875rem' },
              lineHeight: 1.5,
            }}
          >
            {children}
          </Box>
        ),
        a: ({ href, children }) => (
          <Link
            href={href}
            target={href?.startsWith('http') ? '_blank' : undefined}
            rel={href?.startsWith('http') ? 'noopener noreferrer' : undefined}
            sx={{
              color: 'primary.main',
              textDecoration: 'underline',
              textDecorationColor: 'primary.main',
              fontWeight: 500,
              '&:hover': {
                color: 'primary.dark',
                textDecorationColor: 'primary.dark',
              },
              '&:visited': {
                color: 'primary.main',
              },
            }}
          >
            {children}
          </Link>
        ),
      }}
    >
      {content}
    </ReactMarkdown>
  );
}

export function CustomProviderGuidePage() {
  const [content, setContent] = React.useState<string>('');
  const [isLoading, setIsLoading] = React.useState(true);
  const [error, setError] = React.useState<string | null>(null);
  const { isMobile } = useResponsive();

  React.useEffect(() => {
    let cancelled = false;

    const loadContent = async () => {
      try {
        setIsLoading(true);
        setError(null);
        const modules = import.meta.glob(
          '/src/content/model-hub-contributor-guide.md',
          {
            as: 'raw',
          }
        );

        const loader = modules['/src/content/model-hub-contributor-guide.md'];
        if (!loader) {
          throw new Error('Guide markdown not found');
        }

        const text = (await loader()) as string;
        if (!cancelled) setContent(text);
      } catch (err) {
        if (!cancelled) {
          setError(
            err instanceof Error ? err.message : 'Failed to load content'
          );
        }
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    };

    loadContent();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <Container
      maxWidth="xl"
      sx={{
        py: { xs: 2, sm: 3, md: 4 },
        px: { xs: 2, sm: 3, md: 4 },
      }}
    >
      {/* Breadcrumb */}
      <Breadcrumb
        items={[
          { label: 'Model Hub', path: ROUTES.HOME },
          { label: 'Provider Guide', current: true },
        ]}
      />

      {/* Header */}
      <Box sx={{ mb: { xs: 3, md: 4 } }}>
        <Typography
          variant={isMobile ? 'h5' : 'h4'}
          component="h1"
          sx={{
            fontWeight: 600,
            mb: { xs: 1.5, md: 2 },
            fontSize: { xs: '1.5rem', sm: '2rem', md: '2.125rem' },
          }}
        >
          Provider Development Guide
        </Typography>

        <Typography
          variant={isMobile ? 'body1' : 'h6'}
          color="text.secondary"
          sx={{
            mb: { xs: 2, md: 3 },
            fontSize: { xs: '1rem', sm: '1.125rem', md: '1.25rem' },
            lineHeight: { xs: 1.5, md: 1.6 },
          }}
        >
          Learn how to define, validate, and publish LLM providers and models
          for the WSO2 AI Gateway
        </Typography>
        {/* 
        <Alert severity="info" sx={{ mb: { xs: 3, md: 4 } }}>
          <Typography variant="body2" sx={{ fontSize: { xs: '0.875rem', md: '1rem' } }}>
            This guide provides comprehensive instructions for defining custom
            providers. For questions or support, visit our{' '}
            <Link
              href="https://stackoverflow.com/questions/tagged/wso2"
              target="_blank"
              rel="noopener noreferrer"
            >
              community forums
            </Link>{' '}
            or check the{' '}
            <Link
              href="https://docs.wso2.com/"
              target="_blank"
              rel="noopener noreferrer"
            >
              official documentation
            </Link>
            .
          </Typography>
        </Alert> */}
      </Box>

      <Box
        sx={{
          display: 'flex',
          gap: { xs: 0, md: 3, lg: 4 },
          flexDirection: { xs: 'column', md: 'row' },
          alignItems: 'flex-start',
        }}
      >
        <Paper
          variant="outlined"
          sx={{
            flex: 1,
            overflow: 'hidden',
            width: { xs: '100%', md: 'auto' },
          }}
        >
          <Box sx={{ p: { xs: 2, sm: 3, md: 4 } }}>
            {isLoading && <LoadingSkeleton variant="detail" count={10} />}

            {error && (
              <Alert severity="error">
                <Typography variant="body2">{error}</Typography>
              </Alert>
            )}

            {!isLoading && !error && content && (
              <MarkdownRendererWithAnchors content={content} />
            )}
          </Box>
        </Paper>
        {!isLoading && !error && content && <QuickLinks markdown={content} />}
      </Box>
    </Container>
  );
}
