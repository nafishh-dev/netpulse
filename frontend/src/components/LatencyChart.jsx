import { useMemo, useState } from 'react';
import { asArray } from '../lib/api.js';

const CHART_WIDTH = 640;
const CHART_HEIGHT = 180;
const PLOT_TOP = 12;
const PLOT_BOTTOM = CHART_HEIGHT - 12;
const PLOT_HEIGHT = PLOT_BOTTOM - PLOT_TOP;
const PLOT_LEFT = 8;
const PLOT_RIGHT = CHART_WIDTH - 8;

export default function LatencyChart({ checkLogs }) {
  const points = useMemo(() => asArray(checkLogs).slice(0, 20).reverse(), [checkLogs]);
  const [selectedIndex, setSelectedIndex] = useState(null);

  if (points.length === 0) {
    return (
      <section className="border border-border-subtle bg-surface px-4 py-6 text-sm text-ink-secondary">
        No scan history is available for this monitor yet.
      </section>
    );
  }

  const maxLatency = Math.max(
    1,
    ...points.map((point) => {
      const latency = Number(point?.latency_ms);
      return Number.isFinite(latency) ? Math.max(0, latency) : 0;
    }),
  );
  const slotWidth = (PLOT_RIGHT - PLOT_LEFT) / points.length;
  const barWidth = Math.max(4, Math.min(20, slotWidth * 0.58));
  const selectedPoint = selectedIndex === null ? null : points[selectedIndex];

  return (
    <section aria-label="Latency history">
      <div
        aria-live="polite"
        className="mb-3 min-h-12 border border-ink bg-surface-muted px-3 py-2 font-mono text-[11px] leading-5 tabular-nums"
      >
        {selectedPoint ? (
          <div className="grid gap-x-4 sm:grid-cols-4">
            <Readout label="CHECKED AT" value={selectedPoint.checked_at || '—'} />
            <Readout label="STATUS" value={selectedPoint.status || '—'} />
            <Readout label="HTTP" value={displayValue(selectedPoint.status_code)} />
            <Readout
              label="LATENCY"
              value={`${displayValue(selectedPoint.latency_ms)} ms`}
            />
          </div>
        ) : (
          <span className="text-ink-muted">Hover, focus, or select a bar to inspect a scan.</span>
        )}
      </div>

      <div className="border border-border-subtle bg-surface px-2 py-3">
        <svg
          viewBox={`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`}
          role="img"
          aria-label={`Latency chart with ${points.length} scan results, oldest on the left`}
          className="block h-40 w-full"
          preserveAspectRatio="none"
        >
          {[0, 1, 2, 3].map((line) => {
            const y = PLOT_TOP + (PLOT_HEIGHT / 3) * line;
            return (
              <line
                key={line}
                x1={PLOT_LEFT}
                x2={PLOT_RIGHT}
                y1={y}
                y2={y}
                stroke="#C8C8C0"
                strokeWidth="1"
              />
            );
          })}
          {points.map((point, index) => {
            const numericLatency = Number(point?.latency_ms);
            const latency = Number.isFinite(numericLatency) ? Math.max(0, numericLatency) : 0;
            const barHeight = Math.max(2, (latency / maxLatency) * (PLOT_HEIGHT - 4));
            const x = PLOT_LEFT + slotWidth * index + (slotWidth - barWidth) / 2;
            const y = PLOT_BOTTOM - barHeight;
            const isSelected = selectedIndex === index;
            const fill = point?.status === 'DOWN' ? '#991B1B' : '#111111';
            const accessibleLabel =
              `${point?.checked_at || 'Unknown time'}, ${point?.status || 'unknown status'}, ` +
              `HTTP ${displayValue(point?.status_code)}, ${displayValue(point?.latency_ms)} ms`;

            return (
              <rect
                key={point?.id ?? `${point?.checked_at ?? 'scan'}-${index}`}
                x={x}
                y={y}
                width={barWidth}
                height={barHeight}
                fill={fill}
                stroke={isSelected ? '#C2410C' : 'none'}
                strokeWidth={isSelected ? 2 : 0}
                role="button"
                tabIndex={0}
                aria-label={accessibleLabel}
                onMouseEnter={() => setSelectedIndex(index)}
                onFocus={() => setSelectedIndex(index)}
                onClick={() => setSelectedIndex(index)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault();
                    setSelectedIndex(index);
                  }
                }}
              />
            );
          })}
        </svg>
      </div>
    </section>
  );
}

function Readout({ label, value }) {
  return (
    <div className="min-w-0">
      <span className="mr-2 font-semibold tracking-[0.08em] text-ink-secondary">{label}</span>
      <span className="break-all text-ink">{value}</span>
    </div>
  );
}

function displayValue(value) {
  return value === null || value === undefined || value === '' ? '—' : String(value);
}
