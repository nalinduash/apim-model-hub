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

import { useEffect, useRef } from 'react';
import { Box } from '@wso2/oxygen-ui';

/*
 * "Policies applied at the gateway": requests stream in from three API lanes, converge on a
 * gateway ring and pass a chain of policy checkpoints; cleared requests continue to the backend,
 * a few fail a check and dissolve.
 */

const TAU = Math.PI * 2;
const CB = '61,139,255';
const OR = '255,77,0';
const WH = '255,255,255';

// Scene coordinates; only the band [VY, VY + VH] around the gateway is shown.
const W = 1000;
const VY = 10;
const VH = 720;
const CX = 540;
const CY = 370;
const R = 120;
const X0 = 140;
const X1 = 880;
const LANES = [CY - 150, CY, CY + 150];
const POL = [
  { a: -2.2, n: 'AUTH' },
  { a: -1.1, n: 'RATE LIMIT' },
  { a: 0, n: 'GUARDRAIL' },
  { a: 1.1, n: 'TRANSFORM' },
  { a: 2.2, n: 'LOGGING' },
];
const N = 15;

const clamp = (x: number) => (x < 0 ? 0 : x > 1 ? 1 : x);
const fract = (x: number) => x - Math.floor(x);
const ease = (x: number) =>
  x < 0.5 ? 2 * x * x : 1 - Math.pow(-2 * x + 2, 2) / 2;

const inPt = (lane: number, u: number) => {
  const k = u * u * (3 - 2 * u);
  return {
    x: X0 + (CX - R - X0) * u,
    y: LANES[lane] + (CY - LANES[lane]) * k,
  };
};

const reducedMotion = () =>
  typeof window !== 'undefined' &&
  !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;

function startAnimation(cv: HTMLCanvasElement): () => void {
  const ctx = cv.getContext('2d');
  if (!ctx) return () => undefined;
  const g2d = ctx;
  const reduce = reducedMotion();
  const fontFamily = getComputedStyle(cv).fontFamily || 'sans-serif';
  let sc = 1;
  let ox = 0;
  let oy = 0;
  let t = reduce ? 5 : 0;
  let last = 0;
  let raf = 0;

  const size = () => {
    const r = cv.getBoundingClientRect();
    const d = Math.min(2, window.devicePixelRatio || 1);
    cv.width = Math.max(1, r.width * d);
    cv.height = Math.max(1, r.height * d);
    sc = Math.min(cv.width / W, cv.height / VH);
    ox = (cv.width - W * sc) / 2;
    oy = (cv.height - VH * sc) / 2 - VY * sc;
  };
  size();
  window.addEventListener('resize', size);

  const rrect = (x: number, y: number, w: number, h: number, r: number) => {
    g2d.beginPath();
    if (g2d.roundRect) g2d.roundRect(x, y, w, h, r);
    else g2d.rect(x, y, w, h);
  };
  const dot = (
    x: number,
    y: number,
    r: number,
    rgb: string,
    a: number,
    glow?: boolean
  ) => {
    if (a <= 0) return;
    if (glow) {
      const g = g2d.createRadialGradient(x, y, 0, x, y, r * 6);
      g.addColorStop(0, `rgba(${rgb},${a * 0.4})`);
      g.addColorStop(1, `rgba(${rgb},0)`);
      g2d.fillStyle = g;
      g2d.beginPath();
      g2d.arc(x, y, r * 6, 0, TAU);
      g2d.fill();
    }
    g2d.fillStyle = `rgba(${rgb},${a})`;
    g2d.beginPath();
    g2d.arc(x, y, r, 0, TAU);
    g2d.fill();
  };
  const ring = (
    x: number,
    y: number,
    r: number,
    rgb: string,
    a: number,
    lw = 1
  ) => {
    if (a <= 0) return;
    g2d.beginPath();
    g2d.arc(x, y, r, 0, TAU);
    g2d.strokeStyle = `rgba(${rgb},${a})`;
    g2d.lineWidth = lw;
    g2d.stroke();
  };
  const label = (s: string, x: number, y: number, a: number) => {
    g2d.fillStyle = `rgba(${WH},${a})`;
    g2d.font = `600 11px ${fontFamily}`;
    g2d.textAlign = 'center';
    g2d.textBaseline = 'middle';
    g2d.fillText(s, x, y);
  };

  const draw = () => {
    g2d.setTransform(1, 0, 0, 1, 0, 0);
    g2d.clearRect(0, 0, cv.width, cv.height);
    g2d.setTransform(sc, 0, 0, sc, ox, oy);

    // faint dot grid
    for (let gx = 20; gx < W; gx += 26) {
      for (let gy = VY - 10; gy < VY + VH + 10; gy += 26) {
        const d = Math.hypot(gx - CX, gy - CY);
        const f = clamp(1 - d / 520);
        if (f <= 0) continue;
        g2d.fillStyle = `rgba(${WH},${0.05 + 0.09 * f})`;
        g2d.fillRect(gx - 0.8, gy - 0.8, 1.6, 1.6);
      }
    }
    const bg = g2d.createRadialGradient(CX, CY, 0, CX, CY, 320);
    bg.addColorStop(0, 'rgba(31,79,255,.22)');
    bg.addColorStop(1, 'rgba(31,79,255,0)');
    g2d.fillStyle = bg;
    g2d.fillRect(0, VY, W, VH);

    // input lanes
    LANES.forEach((y, i) => {
      g2d.beginPath();
      for (let u = 0; u <= 1.001; u += 0.02) {
        const p = inPt(i, u);
        if (u === 0) g2d.moveTo(p.x, p.y);
        else g2d.lineTo(p.x, p.y);
      }
      g2d.strokeStyle = `rgba(${CB},.18)`;
      g2d.lineWidth = 0.9;
      g2d.stroke();
      rrect(X0 - 34, y - 16, 34, 32, 8);
      g2d.strokeStyle = `rgba(${CB},.45)`;
      g2d.lineWidth = 1;
      g2d.stroke();
      for (let l = 0; l < 3; l++) {
        g2d.fillStyle = `rgba(${WH},.45)`;
        g2d.fillRect(X0 - 26, y - 7 + l * 6, 18, 1.6);
      }
    });

    // backend
    g2d.beginPath();
    g2d.moveTo(CX + R, CY);
    g2d.lineTo(X1 - 30, CY);
    g2d.strokeStyle = `rgba(${OR},.25)`;
    g2d.lineWidth = 1;
    g2d.stroke();
    rrect(X1 - 30, CY - 30, 60, 60, 14);
    g2d.strokeStyle = `rgba(${OR},.7)`;
    g2d.lineWidth = 1.4;
    g2d.stroke();
    for (let s = 0; s < 2; s++) {
      rrect(X1 - 16, CY - 14 + s * 16, 32, 12, 3);
      g2d.strokeStyle = `rgba(${OR},.8)`;
      g2d.lineWidth = 1.2;
      g2d.stroke();
    }
    label('BACKEND', X1, CY + 48, 0.6);

    // gateway rings
    ring(CX, CY, R, CB, 0.4, 1.2);
    ring(CX, CY, R - 30, CB, 0.14, 0.8);
    const sa = t * 0.4;
    g2d.beginPath();
    g2d.arc(CX, CY, R, sa, sa + 1);
    g2d.strokeStyle = `rgba(${OR},.6)`;
    g2d.lineWidth = 1.8;
    g2d.stroke();

    // requests
    const hit = POL.map(() => 0);
    for (let k = 0; k < N; k++) {
      const f = fract(t * 0.075 + k / N);
      const lane = k % 3;
      const fail = k % 6 === 4;
      const failAt = k % POL.length;
      if (f < 0.42) {
        const p = inPt(lane, ease(f / 0.42));
        dot(p.x, p.y, 2.6, CB, 0.9 * clamp(f * 20));
        continue;
      }
      const v = (f - 0.42) / 0.32;
      if (v < 1) {
        const ang = -Math.PI + v * Math.PI;
        const st = Math.min(POL.length - 1, Math.floor(v * POL.length));
        const x = CX + Math.cos(ang) * (R - 15);
        const y = CY + Math.sin(ang) * (R - 15) * 0.2;
        if (fail && st >= failAt) {
          const b = clamp((v - failAt / POL.length) * 6);
          ring(x, y, 4 + b * 14, OR, (1 - b) * 0.7, 1.2);
          dot(x, y, 2.6 * (1 - b), CB, 0.9 * (1 - b));
          if (b < 0.5) hit[failAt] = Math.max(hit[failAt], 0.5);
          continue;
        }
        hit[st] = Math.max(hit[st], 1 - fract(v * POL.length));
        dot(x, y, 2.8, st > 2 ? OR : CB, 0.95, true);
        continue;
      }
      if (fail) continue;
      const q = ease((f - 0.74) / 0.26);
      dot(
        CX + R + (X1 - 30 - CX - R) * q,
        CY,
        2.6,
        OR,
        0.95 * clamp((1 - q) * 6 + 0.2)
      );
    }

    // policy checkpoints
    POL.forEach((P, i) => {
      const a = P.a - Math.PI / 2;
      const x = CX + Math.cos(a) * (R + 44);
      const y = CY + Math.sin(a) * (R + 44);
      const g = hit[i];
      g2d.beginPath();
      g2d.moveTo(CX + Math.cos(a) * R, CY + Math.sin(a) * R);
      g2d.lineTo(x, y);
      g2d.strokeStyle = `rgba(${g ? OR : CB},${0.16 + 0.4 * g})`;
      g2d.lineWidth = 0.9;
      g2d.stroke();
      g2d.fillStyle = 'rgba(7,13,34,.95)';
      g2d.beginPath();
      g2d.arc(x, y, 16, 0, TAU);
      g2d.fill();
      ring(x, y, 16, g ? OR : CB, 0.4 + 0.5 * g, 1.1);
      dot(x, y, 3, g ? OR : CB, 0.6 + 0.4 * g, g > 0.3);
      label(P.n, x, y + (y < CY ? -28 : 28), 0.55 + 0.35 * g);
    });

    // core + shield
    const core = g2d.createRadialGradient(CX, CY, 0, CX, CY, 44);
    core.addColorStop(0, 'rgba(28,42,77,1)');
    core.addColorStop(1, 'rgba(11,22,51,1)');
    g2d.fillStyle = core;
    g2d.beginPath();
    g2d.arc(CX, CY, 44, 0, TAU);
    g2d.fill();
    ring(CX, CY, 44, WH, 0.14, 1);
    g2d.save();
    g2d.translate(CX, CY - 2);
    g2d.beginPath();
    g2d.moveTo(0, -17);
    g2d.lineTo(14, -11);
    g2d.lineTo(14, 2);
    g2d.quadraticCurveTo(14, 13, 0, 19);
    g2d.quadraticCurveTo(-14, 13, -14, 2);
    g2d.lineTo(-14, -11);
    g2d.closePath();
    g2d.strokeStyle = `rgba(${OR},.95)`;
    g2d.lineWidth = 1.6;
    g2d.stroke();
    g2d.beginPath();
    g2d.moveTo(-6, 1);
    g2d.lineTo(-1, 6);
    g2d.lineTo(7, -4);
    g2d.stroke();
    g2d.restore();
    label('GATEWAY', CX, CY + 64, 0.7);
  };

  const frame = (now: number) => {
    const dt = last ? Math.min(0.05, (now - last) / 1000) : 0;
    last = now;
    if (!reduce) t += dt;
    draw();
    raf = requestAnimationFrame(frame);
  };
  raf = requestAnimationFrame(frame);

  return () => {
    cancelAnimationFrame(raf);
    window.removeEventListener('resize', size);
  };
}

/** Hero artwork: requests stream through the gateway, pass policy checkpoints and reach the backend. */
export function PolicyFlowHero() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const cv = canvasRef.current;
    if (!cv) return;
    return startAnimation(cv);
  }, []);

  return (
    <Box sx={{ position: 'relative', width: '100%' }}>
      <Box
        component="canvas"
        ref={canvasRef}
        aria-hidden
        sx={{
          display: 'block',
          width: '100%',
          my: { md: -8 },
          aspectRatio: `${W} / ${VH}`,
          maskImage:
            'radial-gradient(ellipse 62% 52% at 54% 50%, #000 60%, transparent 100%)',
          WebkitMaskImage:
            'radial-gradient(ellipse 62% 52% at 54% 50%, #000 60%, transparent 100%)',
        }}
      />
    </Box>
  );
}
