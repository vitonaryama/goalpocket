import { Laptop, BookOpen, Sparkles } from 'lucide-react';

export default function CategoryIcon({ category = 'lainnya', size = 'md', bare = false }) {
  const Icon =
    category === 'elektronik'
      ? Laptop
      : category === 'pendidikan'
      ? BookOpen
      : Sparkles;

  const iconSize = size === 'sm' ? 'w-4 h-4' : size === 'lg' ? 'w-6 h-6' : 'w-5 h-5';
  if (bare) {
    return <Icon className={`${iconSize} text-primary`} strokeWidth={2} />;
  }

  const boxSize = size === 'sm' ? 'w-9 h-9 rounded-xl' : size === 'lg' ? 'w-14 h-14 rounded-2xl' : 'w-12 h-12 rounded-2xl';
  return (
    <div className={`${boxSize} bg-mint flex items-center justify-center shrink-0`}>
      <Icon className={`${iconSize} text-primary`} strokeWidth={2} />
    </div>
  );
}
