import { useEffect, useState } from 'react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import { goalApi } from '../api';
import { getApiErrorMessage } from '../api/client';
import { useToast } from '../context/ToastContext';
import { formatDateID, formatRupiah } from '../utils/format';
import { calculateSimulation } from '../utils/finance';

// Snap nilai ke kelipatan step terdekat dalam batas [min, max].
function snapToStep(value, step, min, max) {
  const snapped = Math.round(value / step) * step;
  return Math.max(min, Math.min(max, snapped));
}

export default function SimulationPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [searchParams] = useSearchParams();

  const [remainingAmount, setRemainingAmount] = useState(
    Number(searchParams.get('remaining')) || 0
  );
  const [initialMonthly, setInitialMonthly] = useState(
    Number(searchParams.get('initial')) || 0
  );
  // Nilai awal simulatedMonthly dari searchParams juga di-snap ke step saat pertama render.
  // Step dihitung dari basePlan yang sama dengan logika render agar konsisten.
  const [simulatedMonthly, setSimulatedMonthly] = useState(() => {
    const raw = Number(searchParams.get('initial')) || 100000;
    const base = Math.max(50000, raw);
    const st = base >= 500000 ? 50000 : 25000;
    const mn = Math.max(st, Math.floor((base * 0.25) / st) * st);
    const mx = Math.max(mn + st * 4, Math.ceil((base * 2) / st) * st);
    return snapToStep(raw, st, mn, mx);
  });
  const [loading, setLoading] = useState(Boolean(id && !searchParams.get('remaining')));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id || searchParams.get('remaining')) return;
    goalApi
      .get(id)
      .then((res) => {
        const g = res.data?.data;
        if (g) {
          const rem = Number(g.remaining_amount) || 0;
          const plan = Number(g.monthly_plan) || (rem > 0 ? Math.ceil(rem / 12) : 0);
          const base = Math.max(50000, plan || 100000);
          const st = base >= 500000 ? 50000 : 25000;
          const mn = Math.max(st, Math.floor((base * 0.25) / st) * st);
          const mx = Math.max(mn + st * 4, Math.ceil((base * 2) / st) * st);
          setRemainingAmount(rem);
          setInitialMonthly(plan);
          // Snap nilai awal ke step agar label dan posisi slider selalu sinkron
          setSimulatedMonthly(snapToStep(plan || 100000, st, mn, mx));
        }
      })
      .catch((err) => setError(getApiErrorMessage(err, 'Gagal memuat data target.')))
      .finally(() => setLoading(false));
  }, [id, searchParams]);

  const basePlan = Math.max(50000, initialMonthly || 100000);
  const step = basePlan >= 500000 ? 50000 : 25000;
  const minVal = Math.max(step, Math.floor((basePlan * 0.25) / step) * step);
  const maxVal = Math.max(minVal + step * 4, Math.ceil((basePlan * 2) / step) * step);
  const clampedSim = Math.max(minVal, Math.min(maxVal, simulatedMonthly));
  const fillPct = maxVal > minVal ? ((clampedSim - minVal) / (maxVal - minVal)) * 100 : 0;

  // Read-only simulation (tidak mengubah saldo aktual)
  const sim = calculateSimulation(remainingAmount, initialMonthly, clampedSim);

  const handleApply = async () => {
    setError('');
    if (!id) {
      navigate('/targets');
      return;
    }

    setSaving(true);
    try {
      await goalApi.updatePlan(id, clampedSim);
      toast.success('Rencana tabungan baru berhasil diterapkan!');
      navigate(`/targets/${id}`, { replace: true });
    } catch (err) {
      const msg = getApiErrorMessage(err, 'Gagal menerapkan rencana tabungan.');
      setError(msg);
      toast.error(msg);
    } finally {
      setSaving(false);
    }
  };

  return (
    <MobileShell>
      <PageHeader
        title="Simulasi Tabungan"
        subtitle="Ubah jumlah tabungan per bulan"
        backTo={id ? `/targets/${id}/calculator` : '/calculator'}
      />

      {loading ? (
        <LoadingState text="Memuat data simulasi..." />
      ) : (
        <div className="space-y-6">
          {error && (
            <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
              {error}
            </div>
          )}

          {/* Sisa Target Summary Card */}
          <section className="rounded-3xl bg-white border border-gray-200/80 p-6">
            <p className="text-sm text-muted">Sisa Target</p>
            <p className="text-[32px] font-bold text-primary tracking-tight mt-1.5 leading-none">
              {formatRupiah(remainingAmount)}
            </p>
            <p className="text-sm text-muted mt-3">
              Rencana awal: {formatRupiah(initialMonthly)}/bulan
            </p>
          </section>

          {/* Slider Control */}
          <section>
            <p className="text-sm font-semibold text-primary">Tabungan per Bulan</p>
            <p className="text-[30px] font-bold text-primary tracking-tight mt-1.5 mb-4 leading-none">
              {formatRupiah(clampedSim)}
            </p>
            <input
              type="range"
              min={minVal}
              max={maxVal}
              step={step}
              value={clampedSim}
              onChange={(e) => setSimulatedMonthly(Number(e.target.value))}
              className="gp-slider w-full cursor-pointer"
              style={{
                background: `linear-gradient(to right, #2C6E49 0%, #2C6E49 ${fillPct}%, #E1F3E7 ${fillPct}%, #E1F3E7 100%)`,
              }}
            />
            <div className="flex items-center justify-between mt-2.5 text-xs text-muted">
              <span>{formatRupiah(minVal)}</span>
              <span>{formatRupiah(maxVal)}</span>
            </div>
          </section>

          {/* Hasil Simulasi Card */}
          <section className="rounded-3xl bg-mint p-6">
            <p className="text-base font-bold text-primary">Hasil Simulasi</p>
            <p className="text-[34px] font-bold text-primary tracking-tight mt-2 leading-none">
              {sim.simulated_months} bulan
            </p>
            <p className="text-sm text-muted mt-2.5">
              {sim.predicted_date
                ? `Estimasi tercapai: ${formatDateID(sim.predicted_date)}`
                : 'Estimasi waktu untuk mencapai target'}
            </p>
            <p
              className={`text-sm font-bold mt-2 ${
                sim.month_diff < 0 ? 'text-amber-700' : 'text-primary'
              }`}
            >
              {sim.comparison_text}
            </p>
            <p className="text-[11px] text-muted mt-3">
              Simulasi tidak mengubah saldo aktual kamu.
            </p>
          </section>

          <PrimaryButton onClick={handleApply} disabled={saving || remainingAmount <= 0}>
            {saving ? 'Menerapkan...' : 'Terapkan Rencana'}
          </PrimaryButton>
        </div>
      )}
    </MobileShell>
  );
}
