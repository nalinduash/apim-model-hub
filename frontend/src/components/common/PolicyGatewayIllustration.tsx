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

const ORANGE = '#FF8C00';
const ORANGE_SOFT = '#FFB366';
const RED = '#F87171';

const CX = 280;
const CY = 150;
const RING = 78;
const CYCLE = '4s';

const BACKEND_X = 498;
const BLOCK_X = CX - 52; // blocked requests stop at the shield's edge

const lanePath = (y: number, blocked: boolean) => {
  if (blocked) return `M50 ${y} H${BLOCK_X}`;
  if (y === CY) return `M50 ${y} H${BACKEND_X}`;
  return `M50 ${y} H370 C430 ${y} 440 ${CY} ${BACKEND_X} ${CY}`;
};

const LANES = [
  { y: 84, begin: '0s', blocked: false },
  { y: 150, begin: '1.3s', blocked: false },
  { y: 216, begin: '2.6s', blocked: true },
];

// Orbiting policy badges: glyphs are drawn around (0,0)
const BADGES = [
  { angle: 0, glyph: <path d="M-5 -1v-3a5 5 0 0 1 10 0v3M-6 -1h12v8h-12z" /> }, // lock
  {
    angle: 90,
    glyph: (
      <>
        <path d="M-7 4a7 7 0 1 1 14 0" />
        <path d="M0 4l4-5" />
      </>
    ),
  }, // gauge
  { angle: 180, glyph: <path d="M-7 -5h14l-5 6v5l-4-2v-3z" /> }, // filter
  { angle: 270, glyph: <path d="M-6 -3h11l-3-3M6 3h-11l3 3" /> }, // transform
];

/** Animated illustration: gateway policies let valid requests through and block bad ones. */
export function PolicyGatewayIllustration() {
  return (
    <Box
      sx={{
        width: '100%',
        maxWidth: 580,
        '& .pg-flow': { animation: 'pg-dash 1.4s linear infinite' },
        '& .pg-shield': {
          transformBox: 'fill-box',
          transformOrigin: 'center',
          animation: 'pg-breathe 4s ease-in-out infinite',
        },
        '@keyframes pg-dash': { to: { strokeDashoffset: -18 } },
        '@keyframes pg-breathe': {
          '0%,100%': { transform: 'scale(1)' },
          '50%': { transform: 'scale(1.05)' },
        },
        '@media (prefers-reduced-motion: reduce)': {
          '& .pg-flow, & .pg-shield': { animation: 'none' },
        },
      }}
    >
      <svg
        viewBox="0 20 560 260"
        width="100%"
        style={{ overflow: 'visible' }}
        role="img"
        aria-label="Gateway policies allowing valid API requests and blocking an invalid one"
      >
        <defs>
          <radialGradient id="pg-glow" cx="0.5" cy="0.5" r="0.5">
            <stop offset="0" stopColor={ORANGE} stopOpacity="0.4" />
            <stop offset="1" stopColor={ORANGE} stopOpacity="0" />
          </radialGradient>
          <linearGradient id="pg-shield" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#FFB366" />
            <stop offset="1" stopColor="#E65100" />
          </linearGradient>
          <filter id="pg-blur" x="-100%" y="-100%" width="300%" height="300%">
            <feGaussianBlur stdDeviation="4" />
          </filter>
          {LANES.map(l => (
            <path
              key={l.y}
              id={`pg-lane-${l.y}`}
              d={lanePath(l.y, l.blocked)}
            />
          ))}
        </defs>

        <ellipse cx={CX} cy={CY} rx="300" ry="190" fill="url(#pg-glow)" />

        {/* Lanes */}
        {LANES.map(l => (
          <path
            key={l.y}
            d={lanePath(l.y, l.blocked)}
            fill="none"
            stroke="rgba(255,255,255,0.14)"
            strokeWidth="1.5"
            strokeDasharray="5 6"
            className="pg-flow"
          />
        ))}

        {/* Incoming request nodes */}
        {LANES.map(l => (
          <g key={`in-${l.y}`} transform={`translate(24 ${l.y - 16})`}>
            <rect
              width="32"
              height="32"
              rx="9"
              fill="rgba(255,255,255,0.07)"
              stroke="rgba(255,255,255,0.3)"
            />
            <path
              d="M10 12h12M10 16h12M10 20h7"
              stroke="rgba(255,255,255,0.75)"
              strokeWidth="2"
              strokeLinecap="round"
            />
          </g>
        ))}

        {/* Single backend API */}
        <g transform={`translate(${BACKEND_X} ${CY - 26})`}>
          <rect
            width="52"
            height="52"
            rx="14"
            fill="rgba(255,140,0,0.14)"
            stroke={ORANGE}
            strokeWidth="1.5"
          />
          <g
            transform="translate(26 26)"
            stroke={ORANGE_SOFT}
            strokeWidth="2.2"
            fill="none"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <rect x="-13" y="-14" width="26" height="11" rx="3" />
            <rect x="-13" y="3" width="26" height="11" rx="3" />
            <path d="M-7 -8.5h.01M-7 8.5h.01" />
          </g>
          {LANES.filter(l => !l.blocked).map(l => (
            <g key={`ok-${l.y}`} opacity="0">
              <circle cx="50" cy="2" r="9" fill="#16A34A" />
              <path
                d="M46 2l3 3 5.5-6"
                stroke="#fff"
                strokeWidth="2"
                fill="none"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              <animate
                attributeName="opacity"
                values="0;0;1;1;0"
                keyTimes="0;0.86;0.9;0.98;1"
                dur={CYCLE}
                begin={l.begin}
                repeatCount="indefinite"
              />
            </g>
          ))}
        </g>

        {/* Orbit ring + policy badges */}
        <circle
          cx={CX}
          cy={CY}
          r={RING}
          fill="none"
          stroke="rgba(255,179,102,0.35)"
          strokeDasharray="3 7"
        />
        <g>
          <animateTransform
            attributeName="transform"
            type="rotate"
            from={`0 ${CX} ${CY}`}
            to={`360 ${CX} ${CY}`}
            dur="24s"
            repeatCount="indefinite"
          />
          {BADGES.map(b => {
            const rad = (b.angle * Math.PI) / 180;
            const bx = CX + RING * Math.cos(rad);
            const by = CY + RING * Math.sin(rad);
            return (
              <g key={b.angle} transform={`translate(${bx} ${by})`}>
                <g>
                  <animateTransform
                    attributeName="transform"
                    type="rotate"
                    from="0"
                    to="-360"
                    dur="24s"
                    repeatCount="indefinite"
                  />
                  <circle
                    r="16"
                    fill="#1A1208"
                    stroke={ORANGE_SOFT}
                    strokeOpacity="0.7"
                  />
                  <g
                    stroke={ORANGE_SOFT}
                    strokeWidth="1.8"
                    fill="none"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  >
                    {b.glyph}
                  </g>
                </g>
              </g>
            );
          })}
        </g>

        {/* Gateway shield */}
        <g className="pg-shield">
          <circle
            cx={CX}
            cy={CY}
            r="44"
            fill="rgba(255,140,0,0.12)"
            stroke="rgba(255,179,102,0.5)"
          />
          <path
            d={`M${CX} ${CY - 32} l26 9 v17 c0 17 -11 28 -26 35 c-15 -7 -26 -18 -26 -35 v-17 z`}
            fill="url(#pg-shield)"
          />
          <path
            d={`M${CX - 11} ${CY + 2} l8 8 l15 -17`}
            stroke="#fff"
            strokeWidth="4.5"
            fill="none"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </g>

        {/* Request packets */}
        {LANES.map(l => (
          <g key={`pk-${l.y}`} opacity="0">
            <circle
              r="9"
              fill={l.blocked ? RED : ORANGE}
              filter="url(#pg-blur)"
            />
            <circle r="4.5" fill={l.blocked ? RED : '#fff'} />
            <animateMotion
              dur={CYCLE}
              begin={l.begin}
              repeatCount="indefinite"
              {...(l.blocked
                ? {
                    keyPoints: '0;1;1',
                    keyTimes: '0;0.5;1',
                    calcMode: 'linear',
                  }
                : {})}
            >
              <mpath href={`#pg-lane-${l.y}`} />
            </animateMotion>
            <animate
              attributeName="opacity"
              values={l.blocked ? '0;1;1;0;0' : '0;1;1;0'}
              keyTimes={l.blocked ? '0;0.06;0.5;0.52;1' : '0;0.06;0.9;1'}
              dur={CYCLE}
              begin={l.begin}
              repeatCount="indefinite"
            />
          </g>
        ))}

        {/* Blocked request: red burst at the shield */}
        {LANES.filter(l => l.blocked).map(l => {
          const bx = BLOCK_X;
          return (
            <g key="burst" transform={`translate(${bx} ${l.y})`} opacity="0">
              <circle r="6" fill="none" stroke={RED} strokeWidth="2">
                <animate
                  attributeName="r"
                  values="6;6;22;22"
                  keyTimes="0;0.5;0.68;1"
                  dur={CYCLE}
                  begin={l.begin}
                  repeatCount="indefinite"
                />
              </circle>
              <path
                d="M-5 -5l10 10M5 -5l-10 10"
                stroke={RED}
                strokeWidth="3"
                strokeLinecap="round"
              />
              <animate
                attributeName="opacity"
                values="0;0;1;1;0;0"
                keyTimes="0;0.5;0.52;0.72;0.8;1"
                dur={CYCLE}
                begin={l.begin}
                repeatCount="indefinite"
              />
            </g>
          );
        })}
      </svg>
    </Box>
  );
}
