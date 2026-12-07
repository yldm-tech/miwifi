import { useEffect, useRef } from "react";

interface NodePoint {
  x: number;
  y: number;
  vx: number;
  vy: number;
  r: number;
  hub: boolean;
}

interface Packet {
  from: number;
  to: number;
  t: number;
  speed: number;
}

interface Ripple {
  x: number;
  y: number;
  r: number;
  maxR: number;
  alpha: number;
}

/**
 * Renders a restrained Mesh/LAN topology field on a full-viewport canvas:
 * subtle drifting nodes, faint hairline links, occasional lavender-blue packet
 * pulses, and expanding radio ripples on arrival. Pauses when hidden or when
 * prefers-reduced-motion is enabled.
 */
export function NetworkBackground() {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    let width = 0;
    let height = 0;
    let dpr = 1;
    let nodes: NodePoint[] = [];
    let packets: Packet[] = [];
    let ripples: Ripple[] = [];
    let rafId = 0;
    let lastTime = 0;
    let packetTimer = 0;

    const seedNodes = () => {
      const count = Math.min(34, Math.max(16, Math.floor((width * height) / 48000)));
      const next: NodePoint[] = [];
      for (let i = 0; i < count; i++) {
        // Deterministic pseudo-random spread so initial render is well balanced.
        const a = Math.sin(i * 12.9898 + 78.233) * 43758.5453;
        const b = Math.sin(i * 93.9898 + 17.131) * 28461.1234;
        const rx = a - Math.floor(a);
        const ry = b - Math.floor(b);
        const angle = (i / count) * Math.PI * 2;
        const speed = 4 + (i % 4) * 2.2;
        next.push({
          x: rx * width,
          y: ry * height,
          vx: Math.cos(angle) * speed,
          vy: Math.sin(angle) * speed,
          r: i < 4 ? 2.4 : 1.5,
          hub: i < 4,
        });
      }
      nodes = next;
      packets = [];
      ripples = [];
    };

    const resize = () => {
      width = window.innerWidth;
      height = window.innerHeight;
      dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.floor(width * dpr);
      canvas.height = Math.floor(height * dpr);
      canvas.style.width = `${width}px`;
      canvas.style.height = `${height}px`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      seedNodes();
    };

    const linkDist = () => Math.min(240, Math.max(150, width * 0.16));

    const spawnPacket = () => {
      if (nodes.length < 2 || packets.length >= 9) return;
      const maxD = linkDist();
      const from = Math.floor(Math.random() * nodes.length);
      const a = nodes[from];
      if (!a) return;
      const candidates: number[] = [];
      for (let i = 0; i < nodes.length; i++) {
        if (i === from) continue;
        const b = nodes[i];
        if (!b) continue;
        const dx = a.x - b.x;
        const dy = a.y - b.y;
        if (dx * dx + dy * dy <= maxD * maxD) {
          candidates.push(i);
        }
      }
      if (candidates.length === 0) return;
      const to = candidates[Math.floor(Math.random() * candidates.length)];
      if (to === undefined) return;
      packets.push({
        from,
        to,
        t: 0,
        speed: 0.45 + Math.random() * 0.45,
      });
    };

    const drawFrame = (dt: number) => {
      ctx.clearRect(0, 0, width, height);
      const maxD = linkDist();
      const maxD2 = maxD * maxD;

      if (!reducedMotion) {
        for (const n of nodes) {
          n.x += n.vx * dt;
          n.y += n.vy * dt;
          if (n.x < -20) n.x = width + 20;
          if (n.x > width + 20) n.x = -20;
          if (n.y < -20) n.y = height + 20;
          if (n.y > height + 20) n.y = -20;
        }
      }

      // Faint hairline links between nearby nodes.
      ctx.lineWidth = 1;
      for (let i = 0; i < nodes.length; i++) {
        const a = nodes[i];
        if (!a) continue;
        for (let j = i + 1; j < nodes.length; j++) {
          const b = nodes[j];
          if (!b) continue;
          const dx = a.x - b.x;
          const dy = a.y - b.y;
          const d2 = dx * dx + dy * dy;
          if (d2 > maxD2) continue;
          const strength = 1 - Math.sqrt(d2) / maxD;
          const alpha = strength * (a.hub || b.hub ? 0.28 : 0.16);
          ctx.strokeStyle = `rgba(94, 106, 210, ${alpha.toFixed(3)})`;
          ctx.beginPath();
          ctx.moveTo(a.x, a.y);
          ctx.lineTo(b.x, b.y);
          ctx.stroke();
        }
      }

      // Radio ripples at hub arrivals.
      if (!reducedMotion) {
        for (let i = ripples.length - 1; i >= 0; i--) {
          const rp = ripples[i];
          if (!rp) continue;
          rp.r += dt * 36;
          rp.alpha = Math.max(0, (1 - rp.r / rp.maxR) * 0.45);
          if (rp.r >= rp.maxR) {
            ripples.splice(i, 1);
            continue;
          }
          ctx.strokeStyle = `rgba(130, 143, 255, ${rp.alpha.toFixed(3)})`;
          ctx.lineWidth = 1.2;
          ctx.beginPath();
          ctx.arc(rp.x, rp.y, rp.r, 0, Math.PI * 2);
          ctx.stroke();
        }
      }

      // Nodes.
      for (const n of nodes) {
        ctx.fillStyle = n.hub ? "rgba(130, 143, 255, 0.78)" : "rgba(138, 143, 152, 0.46)";
        ctx.beginPath();
        ctx.arc(n.x, n.y, n.r, 0, Math.PI * 2);
        ctx.fill();
      }

      // Data packets gliding along edges.
      if (!reducedMotion) {
        packetTimer += dt;
        if (packetTimer >= 0.42) {
          packetTimer = 0;
          spawnPacket();
        }

        for (let i = packets.length - 1; i >= 0; i--) {
          const p = packets[i];
          if (!p) continue;
          p.t += p.speed * dt;
          const a = nodes[p.from];
          const b = nodes[p.to];
          if (!a || !b || p.t >= 1) {
            if (b && ripples.length < 10) {
              ripples.push({ x: b.x, y: b.y, r: 2, maxR: 26, alpha: 0.28 });
            }
            packets.splice(i, 1);
            continue;
          }
          const x = a.x + (b.x - a.x) * p.t;
          const y = a.y + (b.y - a.y) * p.t;
          const tailT = Math.max(0, p.t - 0.14);
          const tx = a.x + (b.x - a.x) * tailT;
          const ty = a.y + (b.y - a.y) * tailT;

          const grad = ctx.createLinearGradient(tx, ty, x, y);
          grad.addColorStop(0, "rgba(94, 106, 210, 0)");
          grad.addColorStop(1, "rgba(130, 143, 255, 0.85)");
          ctx.strokeStyle = grad;
          ctx.lineWidth = 1.6;
          ctx.beginPath();
          ctx.moveTo(tx, ty);
          ctx.lineTo(x, y);
          ctx.stroke();

          ctx.fillStyle = "rgba(247, 248, 248, 0.9)";
          ctx.beginPath();
          ctx.arc(x, y, 1.8, 0, Math.PI * 2);
          ctx.fill();
        }
      }
    };

    const tick = (now: number) => {
      const dt = lastTime ? Math.min(0.05, (now - lastTime) / 1000) : 0.016;
      lastTime = now;
      drawFrame(dt);
      rafId = window.requestAnimationFrame(tick);
    };

    const handleVisibility = () => {
      if (document.hidden) {
        window.cancelAnimationFrame(rafId);
        rafId = 0;
      } else if (!reducedMotion && !rafId) {
        lastTime = 0;
        rafId = window.requestAnimationFrame(tick);
      }
    };

    resize();
    if (reducedMotion) {
      drawFrame(0);
    } else {
      // Pre-seed two packets so the canvas is alive immediately on first paint.
      spawnPacket();
      spawnPacket();
      rafId = window.requestAnimationFrame(tick);
    }

    window.addEventListener("resize", resize);
    document.addEventListener("visibilitychange", handleVisibility);
    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener("resize", resize);
      document.removeEventListener("visibilitychange", handleVisibility);
    };
  }, []);

  return (
    <div className="pointer-events-none fixed inset-0 z-0 overflow-hidden" aria-hidden="true">
      {/* Subtle 48px architectural hairline grid faded at the edges */}
      <div className="bg-grid-field absolute inset-0" />
      {/* Restrained single-hue breathing radio aura near top viewport */}
      <div className="bg-signal-aura absolute left-1/2 top-[-180px] h-[520px] w-[860px] -translate-x-1/2 rounded-full" />
      {/* Slow horizontal telemetry scan line */}
      <div className="bg-scan-beam absolute inset-x-0 top-14 h-px" />
      {/* Interactive Mesh/LAN packet canvas */}
      <canvas ref={canvasRef} className="absolute inset-0 h-full w-full opacity-90" />
    </div>
  );
}
