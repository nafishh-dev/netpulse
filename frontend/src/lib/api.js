const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'
).replace(/\/+$/, '');

export class ApiError extends Error {
  constructor(message, { status = 0, code = 'network_error', retryAfter = null } = {}) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.retryAfter = retryAfter;
  }
}

export function asArray(value) {
  return Array.isArray(value) ? value : [];
}

export function safeExternalHref(value) {
  if (typeof value !== 'string') return null;
  try {
    const url = new URL(value);
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.href : null;
  } catch {
    return null;
  }
}

export async function api(path, { auth = true, ...options } = {}) {
  const headers = new Headers(options.headers || {});
  const token = auth ? sessionStorage.getItem('netpulse_token') : null;

  if (options.body !== undefined && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  let response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, { ...options, headers });
  } catch {
    throw new ApiError('Cannot reach the NetPulse API. Check your connection and try again.');
  }

  if (response.status === 204) {
    return null;
  }

  let payload;
  try {
    payload = await response.json();
  } catch {
    if (response.ok) {
      throw new ApiError('Respons API tidak valid.', {
        status: response.status,
        code: 'invalid_response',
      });
    }
  }

  if (response.ok) {
    return payload?.data ?? null;
  }

  const apiError = Array.isArray(payload?.errors) ? payload.errors[0] : null;
  const code = apiError?.code || 'request_failed';
  const retryAfter = parseRetryAfter(response.headers.get('Retry-After'));
  const message = errorMessage(response.status, code, retryAfter);

  if (response.status === 401 && auth) {
    sessionStorage.removeItem('netpulse_token');
    window.location.hash = '#/login';
  }

  throw new ApiError(message, {
    status: response.status,
    code,
    retryAfter,
  });
}

function parseRetryAfter(value) {
  if (typeof value !== 'string' || value.trim() === '') return null;
  const seconds = Number(value);
  if (Number.isFinite(seconds) && seconds >= 0) return Math.ceil(seconds);

  const retryAt = Date.parse(value);
  if (!Number.isFinite(retryAt)) return null;
  return Math.max(0, Math.ceil((retryAt - Date.now()) / 1000));
}

function errorMessage(status, code, retryAfter) {
  if (status === 400 || status === 422) {
    return 'Please check the form fields and try again.';
  }
  if (status === 401) {
    return 'Your email or password is incorrect.';
  }
  if (status === 403) {
    return 'This app origin is not allowed by the API. Check the CORS configuration.';
  }
  if (status === 404) {
    return 'Monitor not found or access denied.';
  }
  if (status === 409) {
    return code === 'scan_in_progress'
      ? 'A scan for this monitor is already in progress.'
      : 'This request conflicts with the current state.';
  }
  if (status === 429) {
    const retryNotice = retryAfter === null ? '' : ` Retry after ${retryAfter}s.`;
    return `Rate limit reached. Do not retry automatically.${retryNotice}`;
  }
  if (status === 503) {
    return 'The scan queue is full. Try again later.';
  }
  if (status === 504 || code === 'request_timeout') {
    return 'The scan timed out. Try again later.';
  }
  return 'The request failed. Try again.';
}
