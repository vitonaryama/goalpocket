import { useNavigate } from 'react-router-dom';
import { ChevronLeft } from 'lucide-react';

export default function PageHeader({ title, subtitle, backTo, onBack, showBack = true }) {
  const navigate = useNavigate();

  const handleBack = () => {
    if (onBack) {
      onBack();
      return;
    }
    if (backTo) {
      navigate(backTo);
      return;
    }
    navigate(-1);
  };

  return (
    <header className="mb-6">
      <div className="flex items-center gap-2">
        {showBack && (
          <button
            type="button"
            onClick={handleBack}
            aria-label="Kembali"
            className="-ml-2 p-1.5 rounded-xl text-primary hover:bg-mint/70 transition-colors cursor-pointer"
          >
            <ChevronLeft className="w-6 h-6" strokeWidth={2.6} />
          </button>
        )}
        <h1 className="text-[26px] font-bold tracking-tight text-primary leading-tight">
          {title}
        </h1>
      </div>
      {subtitle && <p className="text-sm text-muted mt-1.5">{subtitle}</p>}
    </header>
  );
}
