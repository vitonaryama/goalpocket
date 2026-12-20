import { Loader2 } from 'lucide-react';

export default function LoadingState({ text = 'Memuat data...' }) {
  return (
    <div className="flex flex-col items-center justify-center py-12 text-center">
      <Loader2 className="w-8 h-8 text-primary animate-spin mb-3" />
      <p className="text-sm text-muted">{text}</p>
    </div>
  );
}
