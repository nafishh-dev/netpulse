import { useEffect, useState } from 'react';
import { ApiError, api } from '../lib/api.js';

function initialValues(monitor) {
  return {
    name: monitor?.name || '',
    url: monitor?.url || '',
    interval_seconds: String(monitor?.interval_seconds ?? 60),
    is_active: monitor?.is_active ?? true,
  };
}

export default function MonitorFormModal({ monitor = null, onClose, onSaved }) {
  const [values, setValues] = useState(() => initialValues(monitor));
  const [fieldErrors, setFieldErrors] = useState({});
  const [formError, setFormError] = useState('');
  const [saving, setSaving] = useState(false);
  const editing = monitor !== null;

  useEffect(() => {
    function handleKeyDown(event) {
      if (event.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [onClose]);

  function updateField(event) {
    const { name, value, checked, type } = event.target;
    setValues((current) => ({
      ...current,
      [name]: type === 'checkbox' ? checked : value,
    }));
    setFieldErrors((current) => ({ ...current, [name]: '' }));
    setFormError('');
  }

  function validate() {
    const nextErrors = {};
    if (!values.name.trim()) nextErrors.name = 'Name is required.';
    else if (values.name.trim().length > 100) {
      nextErrors.name = 'Name must be 100 characters or fewer.';
    }
    if (!values.url.trim()) nextErrors.url = 'URL is required.';
    else {
      try {
        const url = new URL(values.url.trim());
        if (!['http:', 'https:'].includes(url.protocol)) {
          nextErrors.url = 'URL must use http:// or https://.';
        }
      } catch {
        nextErrors.url = 'Enter a valid http:// or https:// URL.';
      }
    }
    const interval = Number(values.interval_seconds);
    if (!Number.isInteger(interval) || interval < 1) {
      nextErrors.interval_seconds = 'Interval must be a positive whole number.';
    }
    setFieldErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  }

  async function handleSubmit(event) {
    event.preventDefault();
    setFormError('');
    if (!validate()) return;

    setSaving(true);
    try {
      const body = JSON.stringify({
        name: values.name.trim(),
        url: values.url.trim(),
        interval_seconds: Number(values.interval_seconds),
        is_active: values.is_active,
      });
      const savedMonitor = await api(
        editing ? `/monitors/${monitor.id}` : '/monitors',
        { method: editing ? 'PUT' : 'POST', body },
      );
      if (!savedMonitor) throw new Error('The API did not return the saved monitor.');
      onSaved(savedMonitor);
    } catch (error) {
      setFormError(
        error instanceof ApiError
          ? error.message
          : 'Unable to save this monitor. Your changes are still in the form.',
      );
    } finally {
      setSaving(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-[#111111]/50 px-4 py-8 sm:items-center"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <section
        role="dialog"
        aria-modal="true"
        aria-labelledby="monitor-form-title"
        className="w-full max-w-xl border-2 border-ink bg-surface"
      >
        <div className="flex items-start justify-between gap-4 border-b border-border-subtle px-5 py-5 sm:px-7">
          <div>
            <p className="font-mono text-[11px] font-semibold tracking-[0.08em] text-ink-secondary">
              MONITOR CONFIGURATION
            </p>
            <h2 id="monitor-form-title" className="mt-2 text-xl font-semibold">
              {editing ? 'Edit monitor' : 'Add monitor'}
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close dialog"
            className="min-h-10 border border-ink px-3 font-mono text-[11px] font-semibold tracking-[0.08em] hover:bg-surface-muted"
          >
            CLOSE
          </button>
        </div>

        <form className="space-y-5 px-5 py-6 sm:px-7" onSubmit={handleSubmit} noValidate>
          {formError && (
            <div
              role="alert"
              className="border-2 border-[#991B1B] bg-[#FEE2E2] px-3 py-3 text-sm text-[#991B1B]"
            >
              {formError}
            </div>
          )}
          <FormField
            label="NAME"
            name="name"
            value={values.name}
            error={fieldErrors.name}
            onChange={updateField}
            maxLength={100}
            autoFocus
          />
          <FormField
            label="URL"
            name="url"
            type="url"
            value={values.url}
            error={fieldErrors.url}
            onChange={updateField}
            maxLength={500}
            placeholder="https://api.example.com"
          />
          <FormField
            label="CHECK INTERVAL (SECONDS)"
            name="interval_seconds"
            type="number"
            value={values.interval_seconds}
            error={fieldErrors.interval_seconds}
            onChange={updateField}
            min="1"
            step="1"
          />
          <label className="flex min-h-11 items-center gap-3 text-sm text-ink">
            <input
              type="checkbox"
              name="is_active"
              checked={values.is_active}
              onChange={updateField}
              className="h-4 w-4 accent-accent"
            />
            Keep monitor active
          </label>
          <div className="flex flex-col-reverse gap-3 border-t border-border-subtle pt-5 sm:flex-row sm:justify-end">
            <button
              type="button"
              onClick={onClose}
              className="min-h-11 border border-ink bg-surface px-4 font-mono text-[11px] font-semibold tracking-[0.08em] hover:bg-surface-muted"
            >
              CANCEL
            </button>
            <button
              type="submit"
              disabled={saving}
              className="min-h-11 border border-ink bg-ink px-4 font-mono text-[11px] font-semibold tracking-[0.08em] text-white hover:bg-accent disabled:cursor-wait disabled:opacity-60"
            >
              {saving ? 'SAVING…' : editing ? 'SAVE CHANGES' : 'CREATE MONITOR'}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}

function FormField({ label, name, value, error, onChange, type = 'text', ...inputProps }) {
  const errorId = `${name}-error`;
  return (
    <div>
      <label
        htmlFor={name}
        className="mb-2 block font-mono text-[11px] font-semibold tracking-[0.08em] text-ink"
      >
        {label}
      </label>
      <input
        id={name}
        name={name}
        type={type}
        value={value}
        onChange={onChange}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? errorId : undefined}
        className="min-h-11 w-full border border-ink bg-surface px-3 text-sm text-ink placeholder:text-ink-muted"
        {...inputProps}
      />
      {error && (
        <p id={errorId} className="mt-2 text-sm text-[#991B1B]">
          {error}
        </p>
      )}
    </div>
  );
}
