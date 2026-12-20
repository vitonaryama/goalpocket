import CategoryIcon from './CategoryIcon';
import ProgressBar from './ProgressBar';
import { formatRupiah } from '../../utils/format';

export default function GoalCard({ goal, onClick }) {
  const pct = Math.max(0, Math.min(100, Number(goal.progress_percent) || 0));

  return (
    <button
      type="button"
      onClick={onClick}
      className="w-full text-left bg-white rounded-3xl border border-gray-200/80 p-5 shadow-[0_2px_10px_rgba(44,110,73,0.03)] hover:border-primary/40 transition-all cursor-pointer"
    >
      <div className="flex items-start gap-3.5">
        <CategoryIcon category={goal.category} />
        <div className="flex-1 min-w-0">
          <h3 className="text-lg font-bold text-primary truncate">{goal.name}</h3>
          <p className="text-sm text-muted mt-0.5">Target {formatRupiah(goal.target_amount)}</p>
        </div>
      </div>
      <div className="mt-4">
        <div className="flex justify-end mb-1.5">
          <span className="text-sm font-semibold text-primary">{pct}%</span>
        </div>
        <ProgressBar percent={pct} />
      </div>
    </button>
  );
}
