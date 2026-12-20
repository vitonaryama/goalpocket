export default function ProgressBar({ percent = 0, height = 'h-2.5' }) {
  const clamped = Math.max(0, Math.min(100, Number(percent) || 0));
  return (
    <div className={`w-full ${height} rounded-full bg-mint overflow-hidden`}>
      <div
        className="h-full rounded-full bg-primary transition-all duration-300"
        style={{ width: `${clamped}%` }}
      />
    </div>
  );
}
