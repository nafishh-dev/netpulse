import { useEffect, useState } from 'react';
import { useAuth } from './context/AuthContext.jsx';
import AuthPage from './pages/AuthPage.jsx';
import DashboardPage from './pages/DashboardPage.jsx';
import MonitorDetailPage from './pages/MonitorDetailPage.jsx';

function readRoute() {
  const hash = window.location.hash;
  if (!hash || hash === '#' || hash === '#/') return { page: 'dashboard' };
  if (hash === '#/login') return { page: 'login' };
  const detailMatch = hash.match(/^#\/monitors\/([^/]+)$/);
  if (detailMatch) {
    try {
      return { page: 'detail', monitorId: decodeURIComponent(detailMatch[1]) };
    } catch {
      return { page: 'not-found' };
    }
  }
  return { page: 'not-found' };
}

export default function App() {
  const { user, loading } = useAuth();
  const [route, setRoute] = useState(readRoute);

  useEffect(() => {
    function updateRoute() {
      setRoute(readRoute());
    }
    window.addEventListener('hashchange', updateRoute);
    return () => window.removeEventListener('hashchange', updateRoute);
  }, []);

  useEffect(() => {
    if (loading) return;
    if (!user && route.page !== 'login') {
      window.location.hash = '#/login';
    } else if (user && route.page === 'login') {
      window.location.hash = '#/';
    }
  }, [loading, route.page, user]);

  if (loading && route.page !== 'login') {
    return (
      <main className="min-h-screen bg-canvas px-4 py-10">
        <div className="mx-auto max-w-6xl space-y-4 sm:px-2" aria-label="Loading session">
          <div className="h-16 border-b-2 border-ink bg-surface" />
          <div className="h-8 w-1/3 bg-surface-muted" />
          <div className="h-40 border border-border-subtle bg-surface" />
        </div>
      </main>
    );
  }

  if (!loading && !user && route.page !== 'login') return <AuthPage />;
  if (route.page === 'login') return <AuthPage />;
  if (route.page === 'detail') return <MonitorDetailPage monitorId={route.monitorId} />;
  if (route.page === 'dashboard') return <DashboardPage />;

  return (
    <main className="min-h-screen bg-canvas px-4 py-12">
      <div className="mx-auto max-w-6xl border-2 border-ink bg-surface p-6">
        <h1 className="text-xl font-semibold">Page not found</h1>
        <a href="#/" className="mt-4 inline-block text-sm underline underline-offset-4">
          Return to dashboard
        </a>
      </div>
    </main>
  );
}
