import { useAuth } from '../context/AuthContext.jsx';

export default function Layout({ children }) {
  const { user, logout } = useAuth();

  return (
    <div className="min-h-screen bg-canvas text-ink">
      <header className="border-b-2 border-ink bg-surface">
        <div className="mx-auto flex min-h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
          <a
            href="#/"
            aria-label="NetPulse dashboard"
            className="inline-flex items-center gap-2 font-mono text-sm font-semibold tracking-[0.08em] text-ink no-underline"
          >
            <span aria-hidden="true" className="h-2 w-2 shrink-0 bg-accent" />
            NETPULSE
          </a>
          <div className="flex min-w-0 items-center gap-3 sm:gap-5">
            <span className="hidden max-w-36 truncate text-sm text-ink-secondary sm:block sm:max-w-none">
              {user?.name || user?.email}
            </span>
            <button
              type="button"
              onClick={logout}
              className="min-h-10 border border-ink bg-surface px-3 font-mono text-[11px] font-semibold tracking-[0.08em] text-ink hover:bg-surface-muted"
            >
              LOGOUT
            </button>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6 sm:py-10">
        {children}
      </main>
    </div>
  );
}
