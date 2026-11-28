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

import { useLayoutEffect, useRef, useState } from 'react';
import { Stack } from '@wso2/oxygen-ui';
import { Chip } from '@/components/common/Chip';

interface CategoryChipsProps {
  categories: string[];
}

const GAP = 6;
const MORE_CHIP_WIDTH = 44;

/** Renders category chips on a single line; the ones that don't fit collapse into a "+N" chip. */
export function CategoryChips({ categories }: CategoryChipsProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [visibleCount, setVisibleCount] = useState(categories.length);

  useLayoutEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const measure = () => {
      const widths = Array.from(
        container.querySelectorAll<HTMLElement>('[data-measure]')
      ).map(el => el.offsetWidth);
      const available = container.clientWidth;
      const total =
        widths.reduce((sum, w) => sum + w, 0) + GAP * (widths.length - 1);
      if (total <= available) {
        setVisibleCount(widths.length);
        return;
      }
      let used = 0;
      let count = 0;
      for (const w of widths) {
        const next = used + w + (count > 0 ? GAP : 0);
        if (next + GAP + MORE_CHIP_WIDTH > available) break;
        used = next;
        count++;
      }
      setVisibleCount(Math.max(count, 1));
    };

    measure();
    document.fonts?.ready.then(measure);
    const observer = new ResizeObserver(measure);
    observer.observe(container);
    return () => observer.disconnect();
  }, [categories]);

  const hidden = categories.length - visibleCount;

  return (
    <Stack
      direction="row"
      spacing={`${GAP}px`}
      sx={{ position: 'relative', overflow: 'hidden', flexWrap: 'nowrap' }}
      ref={containerRef}
    >
      {categories.map((category, i) => (
        <Chip
          key={category}
          data-measure
          size="small"
          label={category}
          sx={{
            flexShrink: 0,
            ...(i >= visibleCount && {
              visibility: 'hidden',
              position: 'absolute',
            }),
          }}
        />
      ))}
      {hidden > 0 && (
        <Chip
          size="small"
          variant="outlined"
          label={`+${hidden}`}
          sx={{ flexShrink: 0 }}
        />
      )}
    </Stack>
  );
}
