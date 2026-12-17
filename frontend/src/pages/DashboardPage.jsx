import { useCallback, useEffect, useState } from 'react';
import Layout from '../components/Layout.jsx';
import MonitorFormModal from '../components/MonitorFormModal.jsx';
import StatusBadge from '../components/StatusBadge.jsx';
import { ApiError, api, asArray, safeExternalHref } from '../lib/api.js';

const gradeStyles = {
  A: 'border-[#14532D] bg-[#DCFCE7] text-[#14532D]',
  B: 'border-[#365314] bg-[#ECFCCB] text-[#365314]',
  C: 'border-[#92400E] bg-[#FEF3C7] text-[#92400E]',
  D: 'border-[#9A3412] bg-[#FFEDD5] text-[#9A3412]',
  F: 'border-[#991B1B] bg-[#FEE2E2] text-[#991B1B]',
};

function gradeForScore(score) {
  if (typeof score !== 'number' || !Number.isFinite(score)) return null;
  if (score >= 90) return 'A';
  if (score >= 75) return 'B';
  if (score >= 60) return 'C';
  if (score >= 40) return 'D';
  return 'F';
}

function calculateSummary(monitors) {
  const latencies = monitors
    .map((monitor) => monitor.last_latency_ms)
    .filter((latency) => typeof latency === 'number' && Number.isFinite(latency));
  const latencyTotal = latencies.reduce((total, latency) => total + latency, 0);

  return {
    total: monitors.length,
    up: monitors.filter((monitor) => monitor.last_status === 'UP').length,
    down: monitors.filter((monitor) => monitor.last_status === 'DOWN').length,
    avg_latency_ms:
      latencies.length === 0
        ? 0
        : Math.round((latencyTotal / latencies.length) * 100) / 100,
  };
}

function displayMetric(value, suffix = '') {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—';
  return `${value}${suffix}`;
}

export default function DashboardPage() {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [pageError, setPageError] = useState(null);
  const [actionError, setActionError] = useState(null);
  const [scanningIds, setScanningIds] = useState(() => new Set());
  const [formMonitor, setFormMonitor] = useState(undefined);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [deleting, setDeleting] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    setPageError(null);
    try {
      const result = await api('/monitors');
      setData({
        monitors: asArray(result?.monitors),
        summary: result?.summary ?? null,
      });
    } catch (error) {
      setPageError(errorInfo(error));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const monitors = asArray(data?.monitors);

  function saveMonitor(savedMonitor) {
    setData((current) => {
      const currentMonitors = asArray(current?.monitors);
      const updatedMonitors = currentMonitors.some((monitor) => monitor.id === savedMonitor.id)
        ? currentMonitors.map((monitor) =>
            monitor.id === savedMonitor.id ? savedMonitor : monitor,
          )
        : [savedMonitor, ...currentMonitors];
      return { monitors: updatedMonitors, summary: calculateSummary(updatedMonitors) };
    });
    setFormMonitor(undefined);
    setActionError(null);
  }

  async function scanMonitor(monitor) {
    setActionError(null);
    setScanningIds((current) => new Set(current).add(monitor.id));
    try {
      const outcome = await api(`/monitors/${monitor.id}/scan`, { method: 'POST' });
      if (!outcome?.scan_result) throw new Error('The API returned no scan result.');
      const result = outcome.scan_result;
      setData((current) => {
        const updatedMonitors = asArray(current?.monitors).map((item) =>
          item.id === monitor.id
            ? {
                ...item,
                last_status: result.status,
                last_status_code: result.status_code > 0 ? result.status_code : null,
                last_latency_ms: result.latency_ms,
                last_security_score: result.security_score,
                last_checked_at: outcome.check_log?.checked_at ?? item.last_checked_at,
              }
            : item,
        );
        return { monitors: updatedMonitors, summary: calculateSummary(updatedMonitors) };
      });
    } catch (error) {
      setActionError(errorInfo(error));
    } finally {
      setScanningIds((current) => {
        const next = new Set(current);
        next.delete(monitor.id);
        return next;
      });
    }
  }

  async function deleteMonitor() {
    if (!deleteTarget) return;
    setDeleting(true);
    setActionError(null);
    try {
      await api(`/monitors/${deleteTarget.id}`, { method: 'DELETE' });
      setData((current) => {
        const updatedMonitors = asArray(current?.monitors).filter(
          (monitor) => monitor.id !== deleteTarget.id,
        );
        return { monitors: updatedMonitors, summary: calculateSummary(updatedMonitors) };
      });
      setDeleteTarget(null);
    } catch (error) {
      setActionError(errorInfo(error));
    } finally {
      setDeleting(false);
    }
  }

  return (
    <Layout>
      <div className="flex flex-col justify-between gap-5 border-b border-border-subtle pb-5 sm:flex-row sm:items-end">
        <div>
          <p className="font-mono text-[11px] font-semibold tracking-[0.08em] text-ink-secondary">
            SERVICE MONITORING
          </p>
          <h1 className="mt-2 text-2xl font-semibold tracking-tight">Dashboard</h1>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={loadData}
            disabled={loading}
            className="min-h-11 border border-ink bg-surface px-4 font-mono text-[11px] font-semibold tracking-[0.08em] hover:bg-surface-muted disabled:cursor-wait disabled:opacity-60"
          >
            {loading ? 'REFRESHING…' : 'REFRESH'}
          </button>
          {!loading && !pageError && monitors.length > 0 && (
            <button
              type="button"
              onClick={() => setFormMonitor(null)}
              className="min-h-11 border border-ink bg-ink px-4 font-mono text-[11px] font-semibold tracking-[0.08em] text-white hover:bg-accent"
            >
              ADD MONITOR
            </button>
          )}
        </div>
      </div>

      {actionError && (
        <ErrorBanner error={actionError} onDismiss={() => setActionError(null)} />
      )}

      {loading ? (
        <DashboardSkeleton />
      ) : pageError ? (
        <ErrorState error={pageError} onRetry={loadData} />
      ) : (
        <>
          <KpiStrip summary={data?.summary} />
          {deleteTarget && (
            <div
              role="alertdialog"
              aria-label="Confirm monitor deletion"
              className="mt-6 flex flex-col gap-3 border-2 border-[#991B1B] bg-[#FEE2E2] p-4 text-sm sm:flex-row sm:items-center sm:justify-between"
            >
              <p>
                Delete <strong>{deleteTarget.name}</strong>? This action cannot be undone.
              </p>
              <div className="flex gap-2">
                <button
                  type="button"
                  onClick={() => setDeleteTarget(null)}
                  disabled={deleting}
                  className="min-h-10 border border-ink bg-surface px-3 font-mono text-[11px] font-semibold tracking-[0.08em]"
                >
                  CANCEL
                </button>
                <button
                  type="button"
                  onClick={deleteMonitor}
                  disabled={deleting}
                  className="min-h-10 border border-[#991B1B] bg-[#991B1B] px-3 font-mono text-[11px] font-semibold tracking-[0.08em] text-white"
                >
                  {deleting ? 'DELETING…' : 'DELETE'}
                </button>
              </div>
            </div>
          )}

          {monitors.length === 0 ? (
            <div className="mt-6 border-2 border-ink bg-surface px-5 py-10 text-center sm:px-8">
              <h2 className="text-xl font-semibold">No monitors yet</h2>
              <p className="mx-auto mt-2 max-w-md text-sm leading-6 text-ink-secondary">
                Add a public endpoint to track its availability and security headers.
              </p>
              <button
                type="button"
                onClick={() => setFormMonitor(null)}
                className="mt-6 min-h-11 border border-ink bg-ink px-5 font-mono text-[11px] font-semibold tracking-[0.08em] text-white hover:bg-accent"
              >
                ADD MONITOR
              </button>
            </div>
          ) : (
            <MonitorList
              monitors={monitors}
              scanningIds={scanningIds}
              onScan={scanMonitor}
              onEdit={(monitor) => setFormMonitor(monitor)}
              onDelete={(monitor) => setDeleteTarget(monitor)}
            />
          )}
        </>
      )}

      {formMonitor !== undefined && (
        <MonitorFormModal
          key={formMonitor?.id ?? 'new'}
          monitor={formMonitor}
          onClose={() => setFormMonitor(undefined)}
          onSaved={saveMonitor}
        />
      )}
    </Layout>
  );
}

function KpiStrip({ summary }) {
  const metrics = [
    { label: 'TOTAL MONITORS', value: displayMetric(summary?.total) },
    { label: 'UP', value: displayMetric(summary?.up) },
    { label: 'DOWN', value: displayMetric(summary?.down) },
    {
      label: 'AVERAGE LATENCY',
      value:
        summary?.avg_latency_ms === null || summary?.avg_latency_ms === undefined
          ? '—'
          : displayMetric(summary.avg_latency_ms, ' ms'),
    },
  ];

  return (
    <section
      aria-label="Monitor summary"
      className="mt-6 grid grid-cols-2 border-2 border-ink bg-surface lg:grid-cols-4"
    >
      {metrics.map((metric, index) => (
        <div
          key={metric.label}
          className={`min-w-0 px-4 py-4 sm:px-5 ${
            index % 2 === 1 ? 'border-l border-ink' : ''
          } ${index >= 2 ? 'border-t border-ink lg:border-t-0' : ''} ${
            index === 2 ? 'lg:border-l' : ''
          } ${index === 3 ? 'lg:border-l' : ''}`}
        >
          <p className="font-mono text-[11px] font-semibold tracking-[0.08em] text-ink-secondary">
            {metric.label}
          </p>
          <p className="telemetry mt-2 text-2xl font-semibold text-ink">{metric.value}</p>
        </div>
      ))}
    </section>
  );
}

function MonitorList({ monitors, scanningIds, onScan, onEdit, onDelete }) {
  return (
    <section className="mt-6" aria-label="Monitors">
      <div className="space-y-3 md:hidden">
        {monitors.map((monitor) => (
          <article key={monitor.id} className="border border-ink bg-surface">
            <div className="flex items-center justify-between gap-3 border-b border-border-subtle px-4 py-3">
              <StatusBadge status={monitor.last_status} />
              <GradeBadge score={monitor.last_security_score} />
            </div>
            <div className="min-w-0 px-4 py-4">
              <h2 className="break-words text-base font-semibold">{monitor.name}</h2>
              <MonitorUrl value={monitor.url} />
            </div>
            <TelemetryStrip monitor={monitor} />
            <MonitorActions
              monitor={monitor}
              scanning={scanningIds.has(monitor.id)}
              onScan={onScan}
              onEdit={onEdit}
              onDelete={onDelete}
            />
          </article>
        ))}
      </div>

      <div className="hidden overflow-x-auto border-2 border-ink md:block">
        <table className="w-full min-w-[900px] table-fixed border-collapse text-left">
          <thead className="bg-surface-muted">
            <tr className="font-mono text-[11px] font-semibold tracking-[0.08em]">
              <th className="w-[23%] px-3 py-3">MONITOR</th>
              <th className="w-[10%] px-3 py-3">STATUS</th>
              <th className="w-[7%] px-3 py-3">GRADE</th>
              <th className="w-[8%] px-3 py-3">HTTP</th>
              <th className="w-[10%] px-3 py-3">LATENCY</th>
              <th className="w-[8%] px-3 py-3">SCORE</th>
              <th className="w-[14%] px-3 py-3">LAST CHECK</th>
              <th className="w-[20%] px-3 py-3">ACTIONS</th>
            </tr>
          </thead>
          <tbody>
            {monitors.map((monitor) => (
              <tr
                key={monitor.id}
                className="group border-t border-border-subtle hover:bg-surface-hover"
              >
                <td className="border-l-[3px] border-transparent px-3 py-3 group-hover:border-ink">
                  <a
                    href={`#/monitors/${encodeURIComponent(monitor.id)}`}
                    className="font-semibold text-ink underline underline-offset-2"
                  >
                    {monitor.name}
                  </a>
                  <MonitorUrl value={monitor.url} compact />
                </td>
                <td className="px-3 py-3">
                  <StatusBadge status={monitor.last_status} />
                </td>
                <td className="telemetry px-3 py-3">
                  <GradeBadge score={monitor.last_security_score} />
                </td>
                <td className="telemetry px-3 py-3">
                  {displayMetric(monitor.last_status_code)}
                </td>
                <td className="telemetry px-3 py-3">
                  {displayMetric(monitor.last_latency_ms, ' ms')}
                </td>
                <td className="telemetry px-3 py-3">
                  {displayMetric(monitor.last_security_score)}
                </td>
                <td className="telemetry break-words px-3 py-3 text-xs">
                  {monitor.last_checked_at || '—'}
                </td>
                <td className="px-3 py-3">
                  <MonitorActions
                    monitor={monitor}
                    scanning={scanningIds.has(monitor.id)}
                    onScan={onScan}
                    onEdit={onEdit}
                    onDelete={onDelete}
                    desktop
                  />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function MonitorUrl({ value, compact = false }) {
  const href = safeExternalHref(value);
  const className = `telemetry mt-1 block break-all text-xs text-ink-secondary ${
    compact ? 'line-clamp-2' : ''
  }`;
  return href ? (
    <a href={href} target="_blank" rel="noopener noreferrer" className={className}>
      {value}
    </a>
  ) : (
    <span className={className}>{value || '—'}</span>
  );
}

function TelemetryStrip({ monitor }) {
  const values = [
    ['HTTP STATUS', displayMetric(monitor.last_status_code)],
    ['LATENCY', displayMetric(monitor.last_latency_ms, ' ms')],
    ['SECURITY SCORE', displayMetric(monitor.last_security_score)],
    ['LAST CHECK', monitor.last_checked_at || '—'],
  ];

  return (
    <dl className="grid grid-cols-2 border-y border-border-subtle bg-surface-muted">
      {values.map(([label, value], index) => (
        <div
          key={label}
          className={`min-w-0 px-4 py-3 ${index % 2 === 1 ? 'border-l border-border-subtle' : ''} ${
            index > 1 ? 'border-t border-border-subtle' : ''
          }`}
        >
          <dt className="font-mono text-[10px] font-semibold tracking-[0.08em] text-ink-secondary">
            {label}
          </dt>
          <dd className="telemetry mt-1 break-all text-xs text-ink">{value}</dd>
        </div>
      ))}
    </dl>
  );
}

function GradeBadge({ score }) {
  const grade = gradeForScore(score);
  return grade ? (
    <span
      className={`inline-flex min-h-6 items-center border px-2 font-mono text-[11px] font-semibold tabular-nums ${gradeStyles[grade]}`}
      aria-label={`Security grade ${grade}`}
    >
      {grade}
    </span>
  ) : (
    <span className="telemetry text-ink-muted">—</span>
  );
}

function MonitorActions({
  monitor,
  scanning,
  onScan,
  onEdit,
  onDelete,
  desktop = false,
}) {
  const buttonClass =
    'min-h-10 min-w-0 border border-ink bg-surface px-2 font-mono text-[10px] font-semibold tracking-[0.04em] hover:bg-surface-muted';
  return (
    <div className={`grid grid-cols-4 ${desktop ? 'gap-1' : 'gap-2 border-t border-border-subtle p-3'}`}>
      <button
        type="button"
        onClick={() => onScan(monitor)}
        disabled={scanning}
        className={`${buttonClass} hover:border-accent hover:text-accent disabled:cursor-wait disabled:opacity-60`}
      >
        {scanning ? 'WAIT…' : 'SCAN'}
      </button>
      <a
        href={`#/monitors/${encodeURIComponent(monitor.id)}`}
        className={`${buttonClass} inline-flex items-center justify-center no-underline`}
      >
        DETAIL
      </a>
      <button type="button" onClick={() => onEdit(monitor)} className={buttonClass}>
        EDIT
      </button>
      <button
        type="button"
        onClick={() => onDelete(monitor)}
        className={`${buttonClass} border-[#991B1B] text-[#991B1B]`}
      >
        DEL
      </button>
    </div>
  );
}

function DashboardSkeleton() {
  return (
    <div aria-label="Loading monitors" className="mt-6 animate-pulse space-y-4">
      <div className="grid grid-cols-2 border-2 border-ink bg-surface lg:grid-cols-4">
        {Array.from({ length: 4 }, (_, index) => (
          <div
            key={index}
            className={`h-20 bg-surface-muted ${
              index % 2 === 1 ? 'border-l border-ink' : ''
            } ${index >= 2 ? 'border-t border-ink lg:border-t-0' : ''}`}
          />
        ))}
      </div>
      <div className="h-52 border border-ink bg-surface-muted" />
      <div className="h-52 border border-ink bg-surface-muted" />
    </div>
  );
}

function ErrorState({ error, onRetry }) {
  const notice = [409, 429, 503].includes(error.status);
  return (
    <div
      className={`mt-6 border-2 p-5 ${
        notice
          ? 'border-[#92400E] bg-[#FEF3C7] text-[#92400E]'
          : 'border-[#991B1B] bg-[#FEE2E2] text-[#991B1B]'
      }`}
    >
      <p className="text-sm">{error.message}</p>
      <button
        type="button"
        onClick={onRetry}
        className="mt-4 min-h-10 border border-[#991B1B] bg-surface px-4 font-mono text-[11px] font-semibold tracking-[0.08em]"
      >
        RETRY
      </button>
    </div>
  );
}

function ErrorBanner({ error, onDismiss }) {
  const notice = [409, 429, 503].includes(error.status);
  return (
    <div
      role="alert"
      className={`mt-5 flex flex-col gap-3 border-2 p-4 text-sm sm:flex-row sm:items-center sm:justify-between ${
        notice
          ? 'border-[#92400E] bg-[#FEF3C7] text-[#92400E]'
          : 'border-[#991B1B] bg-[#FEE2E2] text-[#991B1B]'
      }`}
    >
      <p>{error.message}</p>
      <button
        type="button"
        onClick={onDismiss}
        aria-label="Dismiss error"
        className={`min-h-9 self-start border bg-surface px-3 font-mono text-[11px] font-semibold tracking-[0.08em] sm:self-auto ${
          notice ? 'border-[#92400E]' : 'border-[#991B1B]'
        }`}
      >
        DISMISS
      </button>
    </div>
  );
}

function errorInfo(error) {
  return {
    message:
      error instanceof ApiError
        ? error.message
        : 'Unable to load monitor data. Check your connection and try again.',
    status: error instanceof ApiError ? error.status : 0,
  };
}
