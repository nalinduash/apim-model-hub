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

/*
 * "Provider file → validation hub → Model Hub catalog". Orange packets carry the provider across, the hub
 * rings while it validates, and the new catalog card lights up when the provider lands.
 */

const W = 1200;
const VY = 110;
const VH = 520;
const Y = 360;
const COBALT = '#1F4FFF';
const AZURE = '#3D8BFF';
const ICE = '#BCE7FF';
const ORANGE = '#FF4600';
const APRICOT = '#FFB594';
const LINE = '#6F8BE8';
const ICON = '#AFC2F2';
const T2 = '#AEB6C6';
const T3 = '#8A93A6';
const HAIR2 = 'rgba(150,175,255,.26)';
const BAR = 'rgba(175,194,242,.26)';
const DUR = '3.6s';
const ROUTE = `M440 ${Y} L860 ${Y} L1095 460`;

const round = (n: number) => Math.round(n * 10) / 10;
const rng = (seed: number) => {
  let s = seed >>> 0 || 7;
  return () => {
    s = (s * 1664525 + 1013904223) >>> 0;
    return s / 4294967296;
  };
};
const mix = (a: string, b: string, t: number) => {
  const p = (h: string) => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16));
  const A = p(a);
  const B = p(b);
  return `rgb(${A.map((v, i) => Math.round(v + (B[i] - v) * t)).join(',')})`;
};

interface Dot {
  x: number;
  y: number;
  r: number;
  fill: string;
  op: number;
}

/** Soft cobalt halftone field behind the hub. */
function buildField(): Dot[] {
  const cx = 640;
  const cy = Y;
  const pitch = 16;
  const sx = 460 * 0.82;
  const sy = 320 * 0.82;
  const r = rng(11);
  const blobs = [0, 1, 2].map(() => ({
    x: cx + (r() - 0.5) * sx,
    y: cy + (r() - 0.5) * sy,
    a: 0.4 + r() * 0.5,
  }));
  const out: Dot[] = [];
  for (let y = pitch / 2; y < 720; y += pitch) {
    for (let x = pitch / 2; x < W; x += pitch) {
      const dx = (x - cx) / sx;
      const dy = (y - cy) / sy;
      let v = Math.exp(-(dx * dx + dy * dy) / 2) * 0.8;
      blobs.forEach(b => {
        const ex = (x - b.x) / (sx * 0.45);
        const ey = (y - b.y) / (sy * 0.45);
        v += b.a * 0.35 * Math.exp(-(ex * ex + ey * ey) / 2);
      });
      v = Math.min(1, v);
      const rad = v * pitch * 0.19;
      if (rad < 1.05) continue;
      out.push({
        x: round(x),
        y: round(y),
        r: round(rad),
        fill: mix(COBALT, AZURE, v),
        op: Math.round((0.12 + 0.45 * v) * 100) / 100,
      });
    }
  }
  return out;
}

/** Scattered specks around the hub (sprinkle) plus the hub's own particle cloud. */
function buildSpecks(): Dot[] {
  const out: Dot[] = [];
  const r = rng(41);
  for (let i = 0; i < 46; i++) {
    const a = r() * Math.PI * 2;
    const d = 150 + (380 - 150) * Math.sqrt(r());
    const x = 640 + Math.cos(a) * d * 1.5;
    const y = Y + Math.sin(a) * d;
    if (x < 8 || y < 8 || x > W - 8 || y > 712) continue;
    out.push({
      x: round(x),
      y: round(y),
      r: round(1 + r() * 2.8),
      fill: r() < 0.5 ? AZURE : ICE,
      op: Math.round((0.15 + r() * 0.45) * 100) / 100,
    });
  }
  const hr = rng(Math.round(640 * 7 + Y * 3));
  for (let i = 0; i < 120; i++) {
    const a = hr() * Math.PI * 2;
    const d = 78 + 40 + Math.pow(hr(), 1.7) * 120;
    const s = 1 - (d - 78 - 40) / 125;
    out.push({
      x: round(640 + Math.cos(a) * d),
      y: round(Y + Math.sin(a) * d),
      r: round(0.8 + 2.4 * s),
      fill: hr() < 0.7 ? AZURE : ICE,
      op: Math.round((0.15 + 0.6 * s) * 100) / 100,
    });
  }
  return out;
}

/** Dotted ring around the hub; front dots are larger. */
function buildRing(): Dot[] {
  const rx = 78 + 26;
  const n = Math.max(12, Math.round((2 * Math.PI * rx) / 9));
  const out: Dot[] = [];
  for (let i = 0; i < n; i++) {
    const t = (Math.PI * 2 * i) / n;
    const front = (Math.sin(t) + 1) / 2;
    out.push({
      x: round(640 + Math.cos(t) * rx),
      y: round(Y + Math.sin(t) * rx),
      r: round(1.6 * (0.55 + 0.9 * front)),
      fill: LINE,
      op: Math.round((0.25 + 0.6 * front) * 100) / 100,
    });
  }
  return out;
}

/** Evenly spaced dots along a straight line. */
const dotsLine = (x1: number, x2: number, gap = 9) => {
  const out: number[] = [];
  for (let x = x1; x <= x2; x += gap) out.push(x);
  return out;
};

const ICONS = {
  lock: (
    <>
      <rect x="5" y="11" width="14" height="10" rx="2" />
      <circle cx="12" cy="16" r="1" />
      <path d="M8 11v-4a4 4 0 0 1 8 0v4" />
    </>
  ),
  filter: (
    <path d="M4 4h16v2.172a2 2 0 0 1 -.586 1.414l-4.414 4.414v7l-6 2v-8.5l-4.48 -4.928a2 2 0 0 1 -.52 -1.345v-2.227z" />
  ),
  exchange: (
    <>
      <path d="M7 10h14l-4 -4" />
      <path d="M17 14h-14l4 4" />
    </>
  ),
  star: (
    <path d="M12 17.75l-6.172 3.245l1.179 -6.873l-5 -4.867l6.9 -1l3.086 -6.253l3.086 6.253l6.9 1l-5 4.867l1.179 6.873z" />
  ),
  shield: (
    <>
      <path d="M11.46 20.846a12 12 0 0 1 -7.96 -14.846a12 12 0 0 0 8.5 -3a12 12 0 0 0 8.5 3a12 12 0 0 1 -.09 7.06" />
      <path d="M15 19l2 2l4 -4" />
    </>
  ),
  check: <path d="M5 12l5 5l10 -10" />,
};

function Icon({
  x,
  y,
  size,
  color,
  sw,
  name,
}: {
  x: number;
  y: number;
  size: number;
  color: string;
  sw: number;
  name: keyof typeof ICONS;
}) {
  return (
    <g
      transform={`translate(${x - size / 2},${y - size / 2}) scale(${size / 24})`}
      fill="none"
      stroke={color}
      strokeWidth={sw}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {ICONS[name]}
    </g>
  );
}

function Card({
  x,
  y,
  w,
  h,
  rx,
  active,
  chrome,
}: {
  x: number;
  y: number;
  w: number;
  h: number;
  rx: number;
  active?: boolean;
  chrome?: boolean;
}) {
  return (
    <g>
      <ellipse
        cx={x + w / 2}
        cy={y + h * 0.62}
        rx={w * 0.62}
        ry={h * 0.58}
        fill="url(#ci-shade)"
      />
      <rect
        x={x}
        y={y}
        width={w}
        height={h}
        rx={rx}
        fill="url(#ci-card)"
        stroke={active ? 'rgba(255,70,0,.55)' : HAIR2}
      />
      <rect
        x={x + 1}
        y={y + 1}
        width={w - 2}
        height={Math.min(h - 2, 60)}
        rx={rx - 1}
        fill="url(#ci-sheen)"
      />
      {chrome && (
        <>
          {[0, 1, 2].map(i => (
            <circle
              key={i}
              cx={x + 22 + i * 14}
              cy={y + 20}
              r="3.6"
              fill="rgba(175,194,242,.45)"
            />
          ))}
          <line
            x1={x}
            y1={y + 40}
            x2={x + w}
            y2={y + 40}
            stroke="rgba(150,175,255,.18)"
          />
        </>
      )}
    </g>
  );
}

const Bar = ({
  x,
  y,
  w,
  warm,
}: {
  x: number;
  y: number;
  w: number;
  warm?: boolean;
}) => (
  <rect
    x={x}
    y={y - 4.5}
    width={w}
    height="9"
    rx="4.5"
    fill={warm ? ORANGE : BAR}
  />
);

const CELLS = [
  { x: 880, y: 245, icon: 'lock' },
  { x: 1030, y: 245, icon: 'filter' },
  { x: 880, y: 395, icon: 'exchange' },
  { x: 1030, y: 395, icon: 'star' },
] as const;

const YAML_BARS: [number, number, boolean][] = [
  [300, 150, true],
  [336, 230, false],
  [372, 190, false],
  [408, 120, true],
  [444, 250, false],
  [480, 170, false],
];

const reducedMotion = () =>
  typeof window !== 'undefined' &&
  !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;

// Static geometry, computed once at load.
const field = buildField();
const specks = buildSpecks();
const ringDots = buildRing();

/** Illustration: a provider file is validated and published into the Model Hub catalog. */
export function ContributeIllustration() {
  const animate = !reducedMotion();

  const packet = (
    <g opacity="0">
      <animate
        attributeName="opacity"
        dur={DUR}
        repeatCount="indefinite"
        values="0;1;1;0;0;1;1;0"
        keyTimes="0;.04;.27;.28;.6;.61;.9;1"
      />
      <circle r="16" fill={APRICOT} opacity=".2" />
      <circle r="6" fill={ORANGE} />
      <animateMotion
        dur={DUR}
        repeatCount="indefinite"
        path={ROUTE}
        keyPoints="0;.25;.25;.62;1"
        keyTimes="0;.27;.6;.85;1"
        calcMode="linear"
      />
    </g>
  );

  return (
    <Box
      sx={{
        width: '100%',
        '& svg': { display: 'block', width: '100%', height: 'auto' },
      }}
    >
      <svg
        viewBox={`0 ${VY} ${W} ${VH}`}
        role="img"
        aria-label="A provider file is validated and published to the Model Hub catalog"
        fontFamily="inherit"
      >
        <defs>
          <radialGradient id="ci-glow">
            <stop offset="0" stopColor={COBALT} stopOpacity=".38" />
            <stop offset=".45" stopColor={COBALT} stopOpacity=".12" />
            <stop offset="1" stopColor={COBALT} stopOpacity="0" />
          </radialGradient>
          <radialGradient id="ci-hub" cx=".38" cy=".3" r=".85">
            <stop offset="0" stopColor="#5E8DFF" />
            <stop offset=".45" stopColor="#2554FF" />
            <stop offset="1" stopColor="#1433B8" />
          </radialGradient>
          <linearGradient id="ci-card" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#111C42" stopOpacity=".97" />
            <stop offset="1" stopColor="#0A122E" stopOpacity=".97" />
          </linearGradient>
          <linearGradient id="ci-sheen" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#fff" stopOpacity=".05" />
            <stop offset="1" stopColor="#fff" stopOpacity="0" />
          </linearGradient>
          <linearGradient id="ci-node" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#18264F" />
            <stop offset="1" stopColor="#0A1231" />
          </linearGradient>
          <radialGradient id="ci-shade">
            <stop offset="0" stopColor="#000" stopOpacity=".55" />
            <stop offset=".6" stopColor="#000" stopOpacity=".22" />
            <stop offset="1" stopColor="#000" stopOpacity="0" />
          </radialGradient>
          <radialGradient
            id="ci-fade"
            cx="640"
            cy={Y}
            r="560"
            gradientUnits="userSpaceOnUse"
            gradientTransform={`translate(640 ${Y}) scale(1 .45) translate(-640 -${Y})`}
          >
            <stop offset=".3" stopColor="#fff" />
            <stop offset="1" stopColor="#000" />
          </radialGradient>
          <mask
            id="ci-mask"
            maskUnits="userSpaceOnUse"
            x="0"
            y="0"
            width={W}
            height="720"
          >
            <rect width={W} height="720" fill="url(#ci-fade)" />
          </mask>
        </defs>

        <g mask="url(#ci-mask)">
          {field.map((d, i) => (
            <circle
              key={i}
              cx={d.x}
              cy={d.y}
              r={d.r}
              fill={d.fill}
              opacity={d.op}
            />
          ))}
          {specks.map((d, i) => (
            <circle
              key={i}
              cx={d.x}
              cy={d.y}
              r={d.r}
              fill={d.fill}
              opacity={d.op}
            />
          ))}
        </g>
        <circle cx="640" cy={Y} r="218" fill="url(#ci-glow)" opacity=".9" />
        {ringDots.map((d, i) => (
          <circle
            key={i}
            cx={d.x}
            cy={d.y}
            r={d.r}
            fill={d.fill}
            opacity={d.op}
          />
        ))}

        {/* source: provider.yaml */}
        <Card x={60} y={200} w={380} h={320} rx={22} chrome />
        <text
          x="124"
          y={225}
          fontSize="17"
          fontWeight="500"
          fill={T3}
          textAnchor="start"
        >
          provider.yaml
        </text>
        {YAML_BARS.map(([y, w, warm]) => (
          <Bar key={y} x={96} y={y} w={w} warm={warm} />
        ))}

        {/* links */}
        <g fill={LINE} opacity=".78">
          {dotsLine(440, 562).map(x => (
            <circle key={x} cx={x} cy={Y} r="2" />
          ))}
          {dotsLine(718, 860).map(x => (
            <circle key={x} cx={x} cy={Y} r="2" />
          ))}
        </g>
        <circle cx="440" cy={Y} r="4.5" fill={LINE} />
        <circle cx="860" cy={Y} r="4.5" fill={LINE} />

        {/* validation hub */}
        <circle
          cx="640"
          cy={Y}
          r="90"
          fill="rgba(31,79,255,.10)"
          stroke="rgba(150,175,255,.18)"
        />
        <circle
          cx="640"
          cy={Y}
          r="78"
          fill="url(#ci-hub)"
          stroke="rgba(255,255,255,.30)"
        />
        <circle
          cx="640"
          cy={Y}
          r="62"
          fill="none"
          stroke="rgba(255,255,255,.28)"
          strokeWidth="1.5"
        />
        <path
          d={`M${640 - 58},${Y - 39}A70,70 0 0 1 ${640 + 58},${Y - 39}`}
          fill="none"
          stroke="rgba(255,255,255,.22)"
          strokeWidth="2"
        />
        <Icon x={640} y={Y} size={64} color="#fff" sw={1.3} name="shield" />
        <text
          x="640"
          y={Y + 78 + 44}
          fontSize="22"
          fontWeight="600"
          fill="#fff"
          textAnchor="middle"
        >
          Validate
        </text>
        <circle cx={640 + 44} cy={Y + 44} r="22" fill="#050A1C" />
        <circle cx={640 + 44} cy={Y + 44} r="18" fill={ORANGE} />
        <Icon
          x={640 + 44}
          y={Y + 44}
          size={21}
          color="#fff"
          sw={2.4}
          name="check"
        />

        {/* destination: catalog */}
        <Card x={860} y={170} w={320} h={380} rx={22} />
        <text
          x="1020"
          y={214}
          fontSize="20"
          fontWeight="500"
          fill={T2}
          textAnchor="middle"
        >
          Model Hub
        </text>
        {CELLS.map((c, i) => {
          const last = i === 3;
          return (
            <g key={c.icon}>
              <Card x={c.x} y={c.y} w={130} h={130} rx={16} active={last} />
              <circle
                cx={c.x + 34}
                cy={c.y + 36}
                r="18"
                fill="url(#ci-node)"
                stroke={HAIR2}
              />
              <Icon
                x={c.x + 34}
                y={c.y + 36}
                size={17}
                color={last ? ORANGE : ICON}
                sw={1.7}
                name={c.icon}
              />
              <Bar x={c.x + 18} y={c.y + 86} w={last ? 84 : 74} warm={last} />
              <Bar x={c.x + 18} y={c.y + 106} w={52} />
            </g>
          );
        })}

        {animate && (
          <>
            <circle
              cx="640"
              cy={Y}
              r="96"
              fill="none"
              stroke={ORANGE}
              strokeWidth="2"
              opacity="0"
            >
              <animate
                attributeName="r"
                dur={DUR}
                repeatCount="indefinite"
                values="90;90;118;118"
                keyTimes="0;.28;.6;1"
              />
              <animate
                attributeName="opacity"
                dur={DUR}
                repeatCount="indefinite"
                values="0;0;.8;0;0"
                keyTimes="0;.28;.32;.6;1"
              />
            </circle>
            <rect
              x="1030"
              y="395"
              width="130"
              height="130"
              rx="16"
              fill="rgba(255,70,0,.10)"
              stroke={ORANGE}
              strokeWidth="2"
              opacity="0"
            >
              <animate
                attributeName="opacity"
                dur={DUR}
                repeatCount="indefinite"
                values="0;0;1;0"
                keyTimes="0;.84;.9;1"
              />
            </rect>
            {packet}
          </>
        )}
      </svg>
    </Box>
  );
}
