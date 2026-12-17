import { useState } from 'react';
import { ApiError } from '../lib/api.js';
import { useAuth } from '../context/AuthContext.jsx';

const initialFields = { name: '', email: '', password: '' };

export default function AuthPage() {
  const { login, register } = useAuth();
  const [mode, setMode] = useState('login');
  const [fields, setFields] = useState(initialFields);
  const [errors, setErrors] = useState({});
  const [notice, setNotice] = useState('');
  const [submitting, setSubmitting] = useState(false);

  function changeMode(nextMode) {
    setMode(nextMode);
    setErrors({});
    setNotice('');
  }

  function validate() {
    const nextErrors = {};
    if (mode === 'register' && !fields.name.trim()) {
      nextErrors.name = 'Name is required.';
    } else if (mode === 'register' && fields.name.trim().length > 100) {
      nextErrors.name = 'Name must be 100 characters or fewer.';
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(fields.email.trim())) {
      nextErrors.email = 'Enter a valid email address.';
    }
    if (fields.password.length < 8 || fields.password.length > 72) {
      nextErrors.password = 'Password must be 8–72 characters.';
    }
    setErrors(nextErrors);
    return Object.keys(nextErrors).length === 0;
  }

  async function handleSubmit(event) {
    event.preventDefault();
    setNotice('');
    if (!validate()) return;

    setSubmitting(true);
    try {
      if (mode === 'register') {
        await register(fields.name.trim(), fields.email.trim(), fields.password);
        setMode('login');
        setFields((current) => ({ ...current, name: '', password: '' }));
        setErrors({});
        setNotice('Account created. Sign in with the email address you just registered.');
      } else {
        await login(fields.email.trim(), fields.password);
        window.location.hash = '#/';
      }
    } catch (error) {
      setErrors({
        form: error instanceof ApiError
          ? error.message
          : 'Unable to complete the request. Please try again.',
      });
    } finally {
      setSubmitting(false);
    }
  }

  function updateField(event) {
    const { name, value } = event.target;
    setFields((current) => ({ ...current, [name]: value }));
    setErrors((current) => ({ ...current, [name]: '', form: '' }));
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-canvas px-4 py-10">
      <section className="w-full max-w-md border-2 border-ink bg-surface">
        <div className="space-y-6 px-6 py-6 sm:px-8">
          <a
            href="#/login"
            className="inline-flex items-center gap-2 font-mono text-sm font-semibold tracking-[0.08em] text-ink no-underline"
          >
            <span aria-hidden="true" className="h-2 w-2 bg-accent" />
            NETPULSE
          </a>
          <h1 className="text-2xl font-semibold tracking-tight text-ink">
            {mode === 'login' ? 'Monitor your endpoints.' : 'Create your account.'}
          </h1>
          <p className="text-balance text-sm leading-6 text-ink-secondary">
            {mode === 'login'
              ? 'Sign in to view monitor status and header audits.'
              : 'Create an account to start monitoring your APIs.'}
          </p>

          <div className="flex gap-6 border-b border-[#C8C8C0]">
            {['login', 'register'].map((tab) => (
              <button
                key={tab}
                type="button"
                onClick={() => changeMode(tab)}
                aria-pressed={mode === tab}
                className={`-mb-px min-h-10 border-b-2 px-1 font-mono text-[11px] uppercase tracking-[0.08em] ${
                  mode === tab
                    ? 'border-[#C2410C] font-semibold text-[#111111]'
                    : 'border-transparent font-medium text-[#686862] hover:text-[#111111]'
                }`}
              >
                {tab}
              </button>
            ))}
          </div>

          <form className="space-y-5" onSubmit={handleSubmit} noValidate>
          {notice && (
            <div
              role="status"
              className="border-2 border-[#14532D] bg-[#DCFCE7] px-3 py-3 text-sm text-[#14532D]"
            >
              {notice}
            </div>
          )}
          {errors.form && (
            <div
              role="alert"
              className="border-2 border-[#991B1B] bg-[#FEE2E2] px-3 py-3 text-sm text-[#991B1B]"
            >
              {errors.form}
            </div>
          )}
          {mode === 'register' && (
            <FormField
              label="NAMA"
              name="name"
              value={fields.name}
              error={errors.name}
              onChange={updateField}
              autoComplete="name"
              maxLength={100}
            />
          )}
          <FormField
            label="EMAIL"
            name="email"
            type="email"
            value={fields.email}
            error={errors.email}
            onChange={updateField}
            autoComplete="email"
            maxLength={150}
          />
          <FormField
            label="PASSWORD"
            name="password"
            type="password"
            value={fields.password}
            error={errors.password}
            onChange={updateField}
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            maxLength={72}
          />
          <button
            type="submit"
            disabled={submitting}
            className="min-h-12 w-full border border-ink bg-btn-primary px-4 font-mono text-[11px] font-semibold tracking-[0.08em] text-white hover:bg-accent disabled:cursor-wait disabled:opacity-60"
          >
            {submitting
              ? mode === 'login' ? 'SIGNING IN…' : 'CREATING ACCOUNT…'
              : mode === 'login' ? 'SIGN IN' : 'CREATE ACCOUNT'}
          </button>
          </form>
        </div>
      </section>
    </main>
  );
}

function FormField({
  label,
  name,
  value,
  error,
  onChange,
  type = 'text',
  ...inputProps
}) {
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
