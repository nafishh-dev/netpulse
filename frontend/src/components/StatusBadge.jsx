const statusStyles = {
  UP: 'border-[#14532D] bg-[#14532D] text-white',
  DOWN: 'border-[#991B1B] bg-[#991B1B] text-white',
  PENDING: 'border-ink bg-surface-muted text-[#3F3F3A]',
  UNSCANNED: 'border-ink bg-surface-muted text-[#3F3F3A]',
};

export default function StatusBadge({ status }) {
  const normalizedStatus = typeof status === 'string' ? status.toUpperCase() : 'PENDING';
  const styles = statusStyles[normalizedStatus] || statusStyles.PENDING;

  return (
    <span
      className={`inline-flex min-h-6 items-center gap-2 border px-2 font-mono text-[11px] font-semibold tracking-[0.08em] ${styles}`}
    >
      <span aria-hidden="true" className="h-[6px] w-[6px] shrink-0 bg-current" />
      {normalizedStatus in statusStyles ? normalizedStatus : 'PENDING'}
    </span>
  );
}
