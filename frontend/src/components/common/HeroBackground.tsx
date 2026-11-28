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

import { Box } from '@wso2/oxygen-ui';

// Thin "request streams" drifting across a faint dotted grid. Kept deliberately low-contrast.
const STREAMS = [
  { top: '18%', duration: 11, delay: 0, width: 160 },
  { top: '36%', duration: 14, delay: 3, width: 220 },
  { top: '54%', duration: 10, delay: 6, width: 140 },
  { top: '72%', duration: 13, delay: 1.5, width: 200 },
  { top: '88%', duration: 12, delay: 8, width: 150 },
];

interface HeroBackgroundProps {
  /** 'hero' fades out towards the right; 'page' covers the whole viewport behind the content */
  variant?: 'hero' | 'page';
}

const MASKS = {
  hero: 'linear-gradient(90deg, #000 0%, #000 30%, transparent 55%)',
  page: 'radial-gradient(ellipse 90% 90% at 50% 40%, #000 35%, transparent 100%)',
};

export function HeroBackground({ variant = 'hero' }: HeroBackgroundProps) {
  const mask = MASKS[variant];
  return (
    <Box
      aria-hidden
      sx={{
        position: variant === 'page' ? 'fixed' : 'absolute',
        inset: 0,
        zIndex: 0,
        overflow: 'hidden',
        pointerEvents: 'none',
        backgroundImage:
          'radial-gradient(rgba(255,255,255,0.07) 1px, transparent 1px)',
        backgroundSize: '28px 28px',
        maskImage: mask,
        WebkitMaskImage: mask,
        '@keyframes hb-stream': {
          from: { transform: 'translateX(-30vw)' },
          to: {
            transform:
              variant === 'page' ? 'translateX(130vw)' : 'translateX(60vw)',
          },
        },
        '@keyframes hb-grid': {
          from: { backgroundPosition: '0 0' },
          to: { backgroundPosition: '28px 28px' },
        },
        animation: 'hb-grid 20s linear infinite',
        '@media (prefers-reduced-motion: reduce)': {
          animation: 'none',
          '& > *': { animation: 'none' },
        },
      }}
    >
      {STREAMS.map(s => (
        <Box
          key={s.top}
          sx={{
            position: 'absolute',
            top: s.top,
            left: 0,
            width: s.width,
            height: '1.5px',
            borderRadius: 1,
            background:
              'linear-gradient(90deg, transparent, rgba(255,140,0,0.45), transparent)',
            opacity: 0.5,
            animation: `hb-stream ${s.duration}s linear ${s.delay}s infinite`,
          }}
        />
      ))}
    </Box>
  );
}
