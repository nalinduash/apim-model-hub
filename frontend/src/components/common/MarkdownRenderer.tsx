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

import { Box, IconButton, Snackbar, Alert } from '@wso2/oxygen-ui';
import { Copy } from '@wso2/oxygen-ui-icons-react';
import ReactMarkdown, { defaultUrlTransform } from 'react-markdown';
import remarkGfm from 'remark-gfm';
import rehypeHighlight from 'rehype-highlight';
import rehypeSlug from 'rehype-slug';
import React, { useState, useEffect, useRef, useCallback } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useTheme as useColorMode } from '@/contexts/ThemeContext';
import { copyToClipboard, isInternalRoute, toProviderRoute } from '@/lib/utils';
import mermaid from 'mermaid';

interface MarkdownRendererProps {
  content: string;
  className?: string;
  baseUrl?: string;
}

/**
 * Pull the readable text out of a React subtree.
 *
 * `rehype-highlight` rewrites a code block's children into a tree of <span>
 * elements, so the source is no longer a plain string on `children`. Walking it
 * is what lets the copy button copy the code rather than an empty string.
 */
const nodeToText = (node: React.ReactNode): string => {
  if (node === null || node === undefined || typeof node === 'boolean')
    return '';
  if (typeof node === 'string' || typeof node === 'number') return String(node);
  if (Array.isArray(node)) return node.map(nodeToText).join('');
  if (React.isValidElement(node)) {
    return nodeToText((node.props as { children?: React.ReactNode }).children);
  }
  return '';
};

/** decodeURIComponent that returns its input rather than throwing on bad input. */
const safeDecode = (value: string) => {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
};

/** A plain left click, i.e. not one the browser should open in a new tab/window. */
const isPlainClick = (event: React.MouseEvent) =>
  !event.defaultPrevented &&
  event.button === 0 &&
  !event.metaKey &&
  !event.ctrlKey &&
  !event.shiftKey &&
  !event.altKey;

const MermaidDiagram = ({ content }: { content: string }) => {
  const ref = useRef<HTMLDivElement>(null);
  const [error, setError] = useState<string | null>(null);
  const { mode } = useColorMode();

  useEffect(() => {
    if (ref.current && content) {
      // Follow the app's colour mode: mermaid's 'default' theme draws dark text
      // and pale shapes, which is unreadable on the dark background.
      mermaid.initialize({
        startOnLoad: false,
        theme: mode === 'dark' ? 'dark' : 'default',
      });

      // Generate unique ID
      const id = `mermaid-${Math.random().toString(36).substr(2, 9)}`;

      mermaid
        .render(id, content)
        .then(result => {
          if (ref.current) {
            ref.current.innerHTML = result.svg;
            setError(null);
          }
        })
        .catch(err => {
          console.error('Mermaid render error:', err);
          setError('Failed to render diagram');
        });
    }
  }, [content, mode]);

  if (error) {
    return (
      <Box
        sx={{
          p: 2,
          bgcolor: 'error.light',
          color: 'error.contrastText',
          borderRadius: 1,
        }}
      >
        Error rendering diagram: {error}
      </Box>
    );
  }

  return (
    <Box ref={ref} sx={{ display: 'flex', justifyContent: 'center', my: 2 }} />
  );
};

export function MarkdownRenderer({
  content,
  className,
  baseUrl,
}: MarkdownRendererProps) {
  const [isCopySuccess, setIsCopySuccess] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();

  const handleLinkClick = useCallback(
    (event: React.MouseEvent<HTMLAnchorElement>, href: string) => {
      // Leave modified clicks (new tab/window) to the browser.
      if (!isPlainClick(event)) return;
      event.preventDefault();
      navigate(href);
    },
    [navigate]
  );

  /**
   * Scroll to an in-page heading ourselves.
   *
   * index.html injects a <base> element, and a <base> is what fragment-only
   * links resolve against -- so the browser would take `#section` to the hub
   * root rather than to the heading on this page. Scrolling here and writing
   * the fragment onto the current location keeps the link doing what it does
   * when the same markdown is read on GitHub.
   */
  const handleHashClick = useCallback(
    (event: React.MouseEvent<HTMLAnchorElement>, hash: string) => {
      if (!isPlainClick(event)) return;
      event.preventDefault();
      const id = hash.slice(1);
      const target =
        document.getElementById(id) ??
        document.getElementById(safeDecode(id)) ??
        null;
      target?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      navigate(`${location.pathname}${location.search}${hash}`, {
        replace: true,
        preventScrollReset: true,
      });
    },
    [navigate, location.pathname, location.search]
  );

  const handleCopy = async (code: string) => {
    const success = await copyToClipboard(code);
    setIsCopySuccess(success);
  };

  return (
    <>
      <Box
        className={className}
        sx={{
          minWidth: 0,
          maxWidth: '100%',
          '& h1, & h2, & h3, & h4, & h5, & h6': {
            fontWeight: 600,
            mt: 3,
            mb: 2,
            // Headings carry ids (rehype-slug), so any of them can be an anchor
            // target. Keep the jump clear of the sticky header, which otherwise
            // covers a heading scrolled to the top of the viewport.
            scrollMarginTop: '80px',
            '&:first-of-type': {
              mt: 0,
            },
          },
          '& h1': { fontSize: '2rem' },
          '& h2': {
            fontSize: '1.5rem',
            borderBottom: 1,
            borderColor: 'divider',
            pb: 1,
          },
          '& h3': { fontSize: '1.25rem' },
          '& h4': { fontSize: '1.125rem' },
          '& p': {
            mb: 2,
            lineHeight: 1.7,
          },
          '& ul, & ol': {
            pl: 3,
            mb: 2,
          },
          '& li': {
            mb: 0.5,
          },
          '& blockquote': {
            borderLeft: 4,
            borderColor: 'primary.main',
            pl: 2,
            ml: 0,
            fontStyle: 'italic',
            bgcolor: 'background.default',
            py: 1,
          },
          '& table': {
            width: '100%',
            borderCollapse: 'collapse',
            '& th, & td': {
              border: 1,
              borderColor: 'divider',
              p: 1,
              textAlign: 'left',
              minWidth: { xs: 120, sm: 'auto' },
            },
            '& th': {
              bgcolor: 'background.default',
              fontWeight: 600,
            },
          },
          '& code': {
            bgcolor: 'action.hover',
            px: 0.5,
            py: 0.25,
            borderRadius: 0.5,
            fontSize: '0.875em',
            fontFamily: 'monospace',
          },
          '& pre': {
            position: 'relative',
            bgcolor: 'background.paper',
            color: 'text.primary',
            border: 1,
            borderColor: 'divider',
            p: 2,
            borderRadius: 1,
            overflow: 'auto',
            mb: 2,
            '& code': {
              bgcolor: 'transparent',
              p: 0,
              color: 'inherit',
            },
          },
          '& a': {
            color: 'primary.main',
            textDecoration: 'underline',
            '&:hover': {
              textDecoration: 'none',
            },
          },
          '& img': {
            maxWidth: '100%',
            height: 'auto',
            borderRadius: 1,
          },
        }}
      >
        <ReactMarkdown
          remarkPlugins={[remarkGfm]}
          rehypePlugins={[rehypeHighlight, rehypeSlug]}
          urlTransform={u => {
            const route = toProviderRoute(u);
            if (route) return route;
            if (baseUrl && u.startsWith('.')) {
              return new URL(u, baseUrl).toString();
            }
            return defaultUrlTransform(u);
          }}
          components={{
            a: ({ node: _node, href, children, ...props }) => {
              const hash =
                typeof href === 'string' && href.startsWith('#') ? href : null;
              if (hash) {
                // Spell the target out in full: the <base> element would
                // otherwise resolve a bare fragment against the hub root, so
                // the href shown on hover, copied, or opened in a new tab has
                // to carry this page's path. That one is the browser's path,
                // basename included, unlike the router's.
                return (
                  <a
                    href={`${window.location.pathname}${window.location.search}${hash}`}
                    onClick={event => handleHashClick(event, hash)}
                    {...props}
                  >
                    {children}
                  </a>
                );
              }
              if (isInternalRoute(href)) {
                return (
                  <a
                    href={href}
                    onClick={event => handleLinkClick(event, href)}
                    {...props}
                  >
                    {children}
                  </a>
                );
              }
              return (
                <a href={href} {...props}>
                  {children}
                </a>
              );
            },
            table: ({ node: _node, children, ...props }) => (
              <Box
                sx={{
                  overflowX: 'auto',
                  maxWidth: '100%',
                  mb: 2,
                  WebkitOverflowScrolling: 'touch',
                }}
              >
                <table {...props}>{children}</table>
              </Box>
            ),
            code: ({ node: _node, className, children, ...props }) => {
              const match = /language-(\w+)/.exec(className || '');
              const language = match ? match[1] : '';

              if (language === 'mermaid') {
                return (
                  <MermaidDiagram
                    content={String(children).replace(/\n$/, '')}
                  />
                );
              }

              // Default code styling
              return (
                <code className={className} {...props}>
                  {children}
                </code>
              );
            },
            pre: ({ node: _node, children, ...props }) => {
              // Extract code content from children for copy button
              let code = '';
              let language = '';
              if (React.isValidElement(children) && children.props) {
                const childProps = children.props as {
                  children?: React.ReactNode;
                  className?: string;
                };
                code = nodeToText(childProps.children);
                const match = /language-(\w+)/.exec(childProps.className || '');
                language = match ? match[1] : '';
              }

              // Don't add copy button for mermaid
              if (language === 'mermaid') {
                return (
                  <Box {...(props as Record<string, unknown>)}>{children}</Box>
                );
              }

              return (
                <Box
                  component="pre"
                  sx={{ position: 'relative' }}
                  {...(props as Record<string, unknown>)}
                >
                  {code !== '' && (
                    <IconButton
                      size="small"
                      onClick={() => handleCopy(code)}
                      sx={{
                        position: 'absolute',
                        top: 8,
                        right: 8,
                        color: 'text.secondary',
                        '&:hover': {
                          color: 'text.primary',
                          bgcolor: 'action.hover',
                        },
                      }}
                    >
                      <Copy size={18} />
                    </IconButton>
                  )}
                  {children}
                </Box>
              );
            },
          }}
        >
          {content}
        </ReactMarkdown>
      </Box>

      <Snackbar
        open={isCopySuccess}
        autoHideDuration={2000}
        onClose={() => setIsCopySuccess(false)}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
      >
        <Alert severity="success" onClose={() => setIsCopySuccess(false)}>
          Code copied to clipboard!
        </Alert>
      </Snackbar>
    </>
  );
}
