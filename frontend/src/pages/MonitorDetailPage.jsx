import { useCallback, useEffect, useState } from 'react';
import Layout from '../components/Layout.jsx';
import LatencyChart from '../components/LatencyChart.jsx';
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

function displayMetric(value, suffix = '') {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—';
  return `${value}${suffix}`;
}

export default function MonitorDetailPage({ monitorId }) {
  const [detail, setDetail] = useState(null);
  const [loading, setLoading] = useState(true);
  const [pageError, setPageError] = useState(null);
  const [actionError, setActionError] = useState(null);
  const [scanning, setScanning] = useState(false);
  const [editing, setEditing] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const loadDetail = useCallback(async () => {
    setLoading(true);
    setPageError(null);
    try {
      const result = await api(`/monitors/${encodeURIComponent(monitorId)}`);
      if (!result?.monitor) throw new Error('The API returned no monitor detail.');
      setDetail({
        ...result,
        headers_snapshot: asArray(result.headers_snapshot),
        check_logs: asArray(result.check_logs),
      });
    } catch (error) {
      setPageError(errorInfo(error));
    } finally {
      setLoading(false);
    }
  }, [monitorId]);

  useEffect(() => {
    loadDetail();
  }, [loadDetail]);

  async function scanNow() {
    setActionError(null);
    setScanning(true);
    try {
      const outcome = await api(`/monitors/${encodeURIComponent(monitorId)}/scan`, {
        method: 'POST',
      });
      if (!outcome?.scan_result) throw new Error('The API returned no scan result.');
      const result = outcome.scan_result;
      const headers = asArray(result.headers).map((header) => ({
        name: header.name,
        present: Boolean(header.present),
        value: typeof header.value === 'string' ? header.value : '',
      }));

      setDetail((current) => {
        if (!current) return current;
        const checkLog = outcome.check_log;
        const checkLogs = checkLog
          ? [
              checkLog,
              ...asArray(current.check_logs).filter((log) => log.id !== checkLog.id),
            ].slice(0, 20)
          : asArray(current.check_logs);
        return {
          ...current,
          monitor: {
            ...current.monitor,
            last_status: result.status,
            last_status_code: result.status_code > 0 ? result.status_code : null,
            last_latency_ms: result.latency_ms,
            last_security_score: result.security_score,
            last_checked_at: checkLog?.checked_at ?? current.monitor.last_checked_at,
          },
          headers_snapshot: headers,
          check_logs: checkLogs,
        };
      });
    } catch (error) {
      setActionError(errorInfo(error));
    } finally {
      setScanning(false);
    }
  }

  function saveMonitor(updatedMonitor) {
    setDetail((current) => (current ? { ...current, monitor: updatedMonitor } : current));
    setEditing(false);
    setActionError(null);
  }

  async function deleteMonitor() {
    setDeleting(true);
    setActionError(null);
    try {
      await api(`/monitors/${encodeURIComponent(monitorId)}`, { method: 'DELETE' });
      window.location.hash = '#/';
    } catch (error) {
      setActionError(errorInfo(error));
    } finally {
      setDeleting(false);
      setConfirmDelete(false);
    }
  }

  if (loading) {
    return (
      <Layout>
        <div aria-label="Loading monitor detail" className="animate-pulse space-y-4">
          <div className="h-8 w-40 bg-surface-muted" />
          <div className="h-32 border-2 border-ink bg-surface" />
          <div className="h-52 border border-border-subtle bg-surface-muted" />
        </div>
      </Layout>
    );
  }

  if (pageError || !detail) {
    return (
      <Layout>
        <a
          href="#/"
          className="font-mono text-[11px] font-semibold tracking-[0.08em] text-ink underline underline-offset-4"
        >
          BACK
        </a>
        <div
          role="alert"
          className={`mt-6 border-2 p-5 ${
            [409, 429, 503].includes(pageError?.status)
              ? 'border-[#92400E] bg-[#FEF3C7] text-[#92400E]'
              : 'border-[#991B1B] bg-[#FEE2E2] text-[#991B1B]'
          }`}
        >
          <h1 className="text-lg font-semibold">
            {pageError?.message.includes('not found')
              ? 'Monitor not found'
              : 'Unable to load monitor'}
          </h1>
          <p className="mt-2 text-sm">{pageError?.message || 'Monitor not found or access denied.'}</p>
          <a
            href="#/"
            className="mt-4 inline-flex min-h-10 items-center border border-[#991B1B] bg-surface px-4 font-mono text-[11px] font-semibold tracking-[0.08em] text-ink no-underline"
          >
            BACK TO DASHBOARD
          </a>
        </div>
      </Layout>
    );
  }

  const monitor = detail.monitor;
  const headers = asArray(detail.headers_snapshot);
  const checkLogs = asArray(detail.check_logs);
  const grade = gradeForScore(monitor.last_security_score);
  const externalHref = safeExternalHref(monitor.url);

  return (
    <Layout>
      <a
        href="#/"
        className="font-mono text-[11px] font-semibold tracking-[0.08em] text-ink underline underline-offset-4"
      >
        BACK
      </a>

      {actionError && (
        <div
          role="alert"
          className={`mt-5 border-2 p-4 text-sm ${
            [409, 429, 503].includes(actionError.status)
              ? 'border-[#92400E] bg-[#FEF3C7] text-[#92400E]'
              : 'border-[#991B1B] bg-[#FEE2E2] text-[#991B1B]'
          }`}
        >
          {actionError.message}
        </div>
      )}

      <section className="mt-5 border-2 border-ink bg-surface">
        <div className="flex flex-col gap-5 p-4 sm:flex-row sm:items-start sm:justify-between sm:p-6">
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-3">
              <StatusBadge status={monitor.last_status} />
              {grade ? (
                <span
                  className={`inline-flex min-h-6 items-center border px-2 font-mono text-[11px] font-semibold tabular-nums ${gradeStyles[grade]}`}
                >
                  GRADE {grade}
                </span>
              ) : (
                <span className="font-mono text-[11px] text-ink-muted">GRADE —</span>
              )}
            </div>
            <h1 className="mt-4 break-words text-2xl font-semibold tracking-tight">
              {monitor.name}
            </h1>
            {externalHref ? (
              <a
                href={externalHref}
                target="_blank"
                rel="noopener noreferrer"
                className="telemetry mt-2 block break-all text-sm text-ink-secondary underline underline-offset-2"
              >
                {monitor.url}
              </a>
            ) : (
              <p className="telemetry mt-2 break-all text-sm text-ink-secondary">
                {monitor.url || '—'}
              </p>
            )}
          </div>
          <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap sm:justify-end">
            <button
              type="button"
              onClick={scanNow}
              disabled={scanning}
              className="min-h-10 border border-ink bg-ink px-3 font-mono text-[11px] font-semibold tracking-[0.08em] text-white hover:bg-accent disabled:cursor-wait disabled:opacity-60"
            >
              {scanning ? 'SCANNING…' : 'SCAN'}
            </button>
            <button
              type="button"
              onClick={() => setEditing(true)}
              className="min-h-10 border border-ink bg-surface px-3 font-mono text-[11px] font-semibold tracking-[0.08em] hover:bg-surface-muted"
            >
              EDIT
            </button>
            <button
              type="button"
              onClick={() => setConfirmDelete(true)}
              className="min-h-10 border border-[#991B1B] bg-surface px-3 font-mono text-[11px] font-semibold tracking-[0.08em] text-[#991B1B]"
            >
              DEL
            </button>
          </div>
        </div>

        <dl className="grid grid-cols-2 border-t border-ink bg-surface-muted lg:grid-cols-4">
          <DetailMetric index={0} label="HTTP STATUS" value={displayMetric(monitor.last_status_code)} />
          <DetailMetric index={1} label="LATENCY" value={displayMetric(monitor.last_latency_ms, ' ms')} />
          <DetailMetric
            index={2}
            label="SECURITY SCORE"
            value={displayMetric(monitor.last_security_score)}
          />
          <DetailMetric index={3} label="LAST CHECK" value={monitor.last_checked_at || '—'} />
        </dl>
      </section>

      {confirmDelete && (
        <div
          role="alertdialog"
          aria-label="Confirm monitor deletion"
          className="mt-5 flex flex-col gap-3 border-2 border-[#991B1B] bg-[#FEE2E2] p-4 text-sm sm:flex-row sm:items-center sm:justify-between"
        >
          <p>
            Delete <strong>{monitor.name}</strong>? This action cannot be undone.
          </p>
          <div className="flex gap-2">
            <button
              type="button"
              onClick={() => setConfirmDelete(false)}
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

      <section className="mt-8">
        <SectionHeading title="LATENCY HISTORY" caption="LATEST 20 CHECKS" />
        <div className="mt-4">
          <LatencyChart checkLogs={checkLogs} />
        </div>
      </section>

      <section className="mt-8">
        <SectionHeading title="SECURITY HEADER AUDIT" caption="OWASP 5-HEADER CHECK" />
        {headers.length === 0 ? (
          <div className="mt-4 border border-border-subtle bg-surface px-4 py-6 text-sm text-ink-secondary">
            No header audit is available yet. Run a scan to check these security headers.
          </div>
        ) : (
          <div className="mt-4 overflow-x-auto border-2 border-ink">
            <table className="w-full min-w-[640px] border-collapse text-left">
              <thead className="bg-surface-muted font-mono text-[11px] font-semibold tracking-[0.08em]">
                <tr>
                  <th className="px-3 py-3">HEADER</th>
                  <th className="px-3 py-3">RESULT</th>
                  <th className="px-3 py-3">SCORE</th>
                  <th className="px-3 py-3">VALUE</th>
                </tr>
              </thead>
              <tbody>
                {headers.map((header, index) => (
                  <tr
                    key={`${header.name ?? 'header'}-${index}`}
                    className="border-t border-border-subtle align-top hover:bg-surface-hover"
                  >
                    <th scope="row" className="telemetry break-all px-3 py-3 text-xs font-medium">
                      {header.name || '—'}
                    </th>
                    <td className="px-3 py-3">
                      <span
                        className={`inline-flex items-center border px-2 py-1 font-mono text-[10px] font-semibold tracking-[0.08em] ${
                          header.present
                            ? 'border-[#14532D] bg-[#DCFCE7] text-[#14532D]'
                            : 'border-[#991B1B] bg-[#FEE2E2] text-[#991B1B]'
                        }`}
                      >
                        [{header.present ? 'PASS' : 'MISS'}]
                      </span>
                    </td>
                    <td className="telemetry px-3 py-3 text-sm">
                      {header.present ? '20' : '0'}
                    </td>
                    <td className="px-3 py-3">
                      <div className="telemetry min-h-9 break-all border border-border-subtle bg-surface-muted p-2 text-xs">
                        {header.value || '—'}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="mt-8">
        <SectionHeading title="CHECK HISTORY" caption={`${checkLogs.length} OF 20 CHECKS`} />
        {checkLogs.length === 0 ? (
          <div className="mt-4 border border-border-subtle bg-surface px-4 py-6 text-sm text-ink-secondary">
            No check history is available yet.
          </div>
        ) : (
          <div className="mt-4 overflow-x-auto border-2 border-ink">
            <table className="w-full min-w-[850px] border-collapse text-left">
              <thead className="bg-surface-muted font-mono text-[11px] font-semibold tracking-[0.08em]">
                <tr>
                  <th className="px-3 py-3">CHECKED AT</th>
                  <th className="px-3 py-3">STATUS</th>
                  <th className="px-3 py-3">HTTP</th>
                  <th className="px-3 py-3">LATENCY</th>
                  <th className="px-3 py-3">SCORE</th>
                  <th className="px-3 py-3">ERROR</th>
                </tr>
              </thead>
              <tbody>
                {checkLogs.map((log, index) => (
                  <tr
                    key={log.id ?? `${log.checked_at ?? 'check'}-${index}`}
                    className="border-t border-border-subtle align-top hover:bg-surface-hover"
                  >
                    <td className="telemetry whitespace-nowrap px-3 py-3 text-xs">
                      {log.checked_at || '—'}
                    </td>
                    <td className="px-3 py-3">
                      <StatusBadge status={log.status} />
                    </td>
                    <td className="telemetry px-3 py-3 text-sm">
                      {displayMetric(log.status_code)}
                    </td>
                    <td className="telemetry whitespace-nowrap px-3 py-3 text-sm">
                      {displayMetric(log.latency_ms, ' ms')}
                    </td>
                    <td className="telemetry px-3 py-3 text-sm">
                      {displayMetric(log.security_score)}
                    </td>
                    <td className="max-w-64 break-words px-3 py-3 text-sm text-ink-secondary">
                      {log.error_message || '—'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {editing && (
        <MonitorFormModal
          monitor={monitor}
          onClose={() => setEditing(false)}
          onSaved={saveMonitor}
        />
      )}
    </Layout>
  );
}

function DetailMetric({ index, label, value }) {
  return (
    <div
      className={`min-w-0 border-border-subtle px-3 py-3 ${
        index % 2 === 1 ? 'border-l' : ''
      } ${index >= 2 ? 'border-t' : ''} ${
        index > 0 ? 'lg:border-l' : ''
      } lg:border-t-0`}
    >
      <dt className="font-mono text-[10px] font-semibold tracking-[0.08em] text-ink-secondary">
        {label}
      </dt>
      <dd className="telemetry mt-1 break-all text-sm text-ink">{value}</dd>
    </div>
  );
}

function SectionHeading({ title, caption }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-3 border-b border-border-subtle pb-3">
      <h2 className="font-mono text-xs font-semibold tracking-[0.08em]">{title}</h2>
      <span className="font-mono text-[10px] font-medium tracking-[0.08em] text-ink-secondary">
        {caption}
      </span>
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
