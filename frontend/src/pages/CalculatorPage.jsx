import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import CurrencyInput from '../components/ui/CurrencyInput';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import { goalApi } from '../api';
import { getApiErrorMessage } from '../api/client';
import { formatRupiah } from '../utils/format';
import { calculateRecommendationByDeadline } from '../utils/finance';

export default function CalculatorPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [targetAmount, setTargetAmount] = useState(0);
  const [currentBalance, setCurrentBalance] = useState(0);
  const [deadline, setDeadline] = useState('');
  const [loading, setLoading] = useState(Boolean(id));
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    goalApi
      .get(id)
      .then((res) => {
        const g = res.data?.data;
        if (g) {
          setTargetAmount(Number(g.target_amount) || 0);
          setCurrentBalance(Number(g.current_balance) || 0);
          setDeadline(g.deadline || '');
        }
      })
      .catch((err) => setError(getApiErrorMessage(err, 'Gagal memuat data target.')))
      .finally(() => setLoading(false));
  }, [id]);

  const result = calculateRecommendationByDeadline(targetAmount, currentBalance, deadline);

  const handleGoSimulation = () => {
    const query = new URLSearchParams({
      remaining: String(result.remaining_amount),
      initial: String(result.monthly_recommendation || 100000),
    }).toString();
    if (id) {
      navigate(`/targets/${id}/simulation?${query}`);
    } else {
      navigate(`/simulation?${query}`);
    }
  };

  return (
    <MobileShell>
      <PageHeader
        title="Kalkulator"
        subtitle="Hitung kebutuhan menabungmu"
        backTo={id ? `/targets/${id}` : '/targets'}
      />

      {loading ? (
        <LoadingState text="Memuat data target..." />
      ) : (
        <div className="space-y-5">
          {error && (
            <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
              {error}
            </div>
          )}

          <CurrencyInput
            id="calc-target"
            label="Target Tabungan"
            value={targetAmount}
            onChange={setTargetAmount}
            placeholder="0"
          />

          <CurrencyInput
            id="calc-current"
            label="Sudah Terkumpul"
            value={currentBalance}
            onChange={setCurrentBalance}
            placeholder="0"
          />

          <div>
            <label htmlFor="calc-deadline" className="block text-sm font-semibold text-primary mb-2">
              Tenggat Waktu
            </label>
            <input
              id="calc-deadline"
              type="date"
              value={deadline}
              onChange={(e) => setDeadline(e.target.value)}
              className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-gray-800 text-base outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
            {deadline && !result.is_overdue && !result.is_achieved && (
              <p className="text-xs text-muted mt-1.5">
                Sisa waktu: {result.remaining_months} bulan ({result.remaining_days} hari)
              </p>
            )}
          </div>

          {/* Rekomendasi Menabung Card matching kalkulator.pdf */}
          <section
            className={`rounded-3xl p-6 ${
              result.is_overdue ? 'bg-amber-50 border border-amber-200' : 'bg-mint'
            }`}
          >
            <p className="text-base font-bold text-primary">
              {result.is_achieved
                ? 'Target Sudah Tercapai'
                : result.is_overdue
                ? 'Tenggat Sudah Lewat'
                : 'Rekomendasi Menabung'}
            </p>
            <p className="text-[34px] font-bold text-primary tracking-tight mt-2 leading-none">
              {formatRupiah(result.monthly_recommendation)}
            </p>
            <p className="text-sm text-muted mt-1.5">
              per bulan · Sisa {formatRupiah(result.remaining_amount)}
            </p>
            <div className="border-t border-primary/15 my-4" />
            <p className="text-sm font-bold text-primary">
              {result.is_achieved || result.is_overdue
                ? result.status_message
                : `Sekitar ${formatRupiah(result.daily_recommendation)} per hari`}
            </p>
          </section>

          <div className="pt-1">
            <PrimaryButton onClick={handleGoSimulation} disabled={result.is_overdue}>
              Lihat Simulasi
            </PrimaryButton>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
