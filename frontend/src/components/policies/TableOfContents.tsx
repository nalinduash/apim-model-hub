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

import { useEffect, useState } from 'react';
import { Box } from '@wso2/oxygen-ui';
import { ListTree } from '@wso2/oxygen-ui-icons-react';
import { SectionTitle } from '@/components/common/SectionTitle';

interface Heading {
  id: string;
  text: string;
  level: number;
}

interface TableOfContentsProps {
  /** id of the element that contains the rendered markdown */
  containerId: string;
}

const slugify = (text: string) =>
  text
    .toLowerCase()
    .replace(/[^\w\s-]/g, '')
    .trim()
    .replace(/\s+/g, '-');

/** "On this page" navigation built from the rendered docs' h2/h3 headings, with scroll-spy. */
export function TableOfContents({ containerId }: TableOfContentsProps) {
  const [headings, setHeadings] = useState<Heading[]>([]);
  const [activeId, setActiveId] = useState<string>('');

  useEffect(() => {
    const container = document.getElementById(containerId);
    if (!container) return;

    const collect = () => {
      const used = new Set<string>();
      const found = Array.from(
        container.querySelectorAll<HTMLHeadingElement>('h2, h3')
      ).map(el => {
        let id = el.id || slugify(el.textContent || '');
        while (used.has(id)) id += '-';
        used.add(id);
        el.id = id;
        el.style.scrollMarginTop = '80px';
        return {
          id,
          text: el.textContent || '',
          level: el.tagName === 'H2' ? 2 : 3,
        };
      });
      setHeadings(prev =>
        JSON.stringify(prev) === JSON.stringify(found) ? prev : found
      );
      setActiveId(prev => prev || found[0]?.id || '');
    };

    collect();
    const mutation = new MutationObserver(collect);
    mutation.observe(container, { childList: true, subtree: true });
    return () => mutation.disconnect();
  }, [containerId]);

  useEffect(() => {
    if (!headings.length) return;
    const observer = new IntersectionObserver(
      entries => {
        const visible = entries
          .filter(e => e.isIntersecting)
          .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
        if (visible[0]) setActiveId(visible[0].target.id);
      },
      { rootMargin: '-80px 0px -65% 0px' }
    );
    headings.forEach(h => {
      const el = document.getElementById(h.id);
      if (el) observer.observe(el);
    });
    return () => observer.disconnect();
  }, [headings]);

  if (headings.length < 2) return null;

  return (
    <Box sx={{ display: { xs: 'none', lg: 'block' } }}>
      <SectionTitle icon={<ListTree size={16} />}>On this page</SectionTitle>
      <Box
        component="nav"
        sx={{
          display: 'flex',
          flexDirection: 'column',
          maxHeight: '30vh',
          overflowY: 'auto',
        }}
      >
        {headings.map(h => {
          const active = h.id === activeId;
          return (
            <Box
              key={h.id}
              component="a"
              href={`${window.location.pathname}${window.location.search}#${h.id}`}
              onClick={e => {
                e.preventDefault();
                document
                  .getElementById(h.id)
                  ?.scrollIntoView({ behavior: 'smooth', block: 'start' });
                setActiveId(h.id);
              }}
              sx={{
                py: 0.5,
                pl: h.level === 3 ? 2.5 : 1.25,
                borderLeft: 2,
                borderColor: active ? 'primary.main' : 'divider',
                color: active ? 'primary.main' : 'text.secondary',
                fontSize: '0.8rem',
                fontWeight: active ? 600 : 400,
                textDecoration: 'none',
                transition: 'color 0.15s, border-color 0.15s',
                '&:hover': { color: 'text.primary' },
              }}
            >
              {h.text}
            </Box>
          );
        })}
      </Box>
    </Box>
  );
}
