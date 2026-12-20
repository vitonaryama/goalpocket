import { Target } from 'lucide-react';
import PrimaryButton from './PrimaryButton';

export default function EmptyState({ icon: Icon = Target, title, description, actionLabel, onAction }) {
  return (
    <div className="bg-white rounded-3xl border border-gray-200/80 p-7 text-center">
      <div className="w-14 h-14 mx-auto rounded-2xl bg-mint flex items-center justify-center mb-4">
        <Icon className="w-7 h-7 text-primary" />
      </div>
      <h3 className="text-base font-bold text-primary">{title}</h3>
      {description && <p className="text-sm text-muted mt-1.5">{description}</p>}
      {actionLabel && onAction && (
        <div className="mt-5">
          <PrimaryButton onClick={onAction}>{actionLabel}</PrimaryButton>
        </div>
      )}
    </div>
  );
}
