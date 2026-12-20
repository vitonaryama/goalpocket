import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import CategoryIcon from '../components/ui/CategoryIcon';
import ProgressBar from '../components/ui/ProgressBar';
import PrimaryButton from '../components/ui/PrimaryButton';
import SecondaryButton from '../components/ui/SecondaryButton';
import LoadingState from '../components/ui/LoadingState';
import { goalApi } from '../api';
import { formatDateID, formatRupiah } from '../utils/format';
import { calculateSimulation } from '../utils/finance';

export default function GoalDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [goal, setGoal] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    goalApi
      .get(id)
      .then((res) => setGoal(res.data?.data))
      .catch((err) => setError(err.response?.data?.message || 'Target tidak ditemukan.'))
      .finally(() => setLoading(false));
  }, [id]);

  return (
    <MobileShell>
      <PageHeader
        title="Detail Target"
        subtitle="Pantau perkembangan tabunganmu"
        backTo="/targets"
      />

      {loading ? (
        <LoadingState text="Memuat detail target..." />
      ) : error || !goal ? (
        <div className="space-y-4">
          <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
            {error || 'Target tidak ditemukan.'}
          </div>
          <SecondaryButton onClick={() => navigate('/targets')}>
            Kembali ke Semua Target
          </SecondaryButton>
        </div>
      ) : (
        <div className="space-y-5">
          {/* Summary Card matching detail_target.pdf */}
          <section className="bg-white rounded-3xl border border-gray-200/80 p-6">
            <div className="flex items-center gap-2.5">
              <CategoryIcon category={goal.category} bare size="md" />
              <h2 className="text-xl font-bold text-primary">{goal.name}</h2>
            </div>
            <p className="text-sm text-muted mt-2">
              Target {formatRupiah(goal.target_amount)}
            </p>
            <p className="text-[32px] font-bold text-primary tracking-tight mt-2 leading-none">
              {formatRupiah(goal.current_balance)}
            </p>

            <div className="mt-5">
              <ProgressBar percent={goal.progress_percent} />
              <div className="flex items-center justify-between mt-3 text-sm">
                <span className="font-semibold text-primary">
                  {goal.progress_percent}% tercapai
                </span>
                <span className="text-muted">
                  Sisa {formatRupiah(goal.remaining_amount)}
                </span>
              </div>
            </div>
          </section>

          {/* Prediksi Pencapaian Card */}
          {(() => {
            const isAchieved = goal.remaining_amount <= 0;

            // Backend sudah menghitung predicted_date dari remaining + monthly_plan.
            // Jika monthly_plan=0 (belum di-set), predicted_date kosong —
            // hitung sendiri di frontend agar prediksi tetap terbaru setelah setiap setoran.
            let displayDate = '';
            let planLabel = '';

            if (isAchieved) {
              displayDate = 'Target Tercapai!';
            } else if (goal.predicted_date) {
              // Backend menghitung berdasarkan saldo terkini + monthly_plan
              displayDate = formatDateID(goal.predicted_date);
              planLabel = `Jika rutin menabung ${formatRupiah(goal.monthly_plan)}/bulan`;
            } else if (goal.monthly_plan > 0) {
              // Fallback: hitung di frontend jika backend tidak kirim predicted_date
              const sim = calculateSimulation(goal.remaining_amount, goal.monthly_plan, goal.monthly_plan);
              displayDate = sim.predicted_date ? formatDateID(sim.predicted_date) : formatDateID(goal.deadline);
              planLabel = `Jika rutin menabung ${formatRupiah(goal.monthly_plan)}/bulan`;
            } else {
              // monthly_plan=0: tampilkan tenggat waktu sebagai acuan, beri penjelasan jelas
              displayDate = formatDateID(goal.deadline);
              planLabel = 'Atur rencana bulanan untuk prediksi yang lebih akurat';
            }

            return (
              <section className="rounded-3xl bg-mint p-6">
                <p className="text-base font-bold text-primary">Prediksi Pencapaian</p>
                <p className="text-[26px] font-bold text-primary mt-2 leading-tight">
                  {displayDate}
                </p>
                {!isAchieved && (
                  <p className="text-sm text-[#245B3C] mt-3">{planLabel}</p>
                )}
                {isAchieved && (
                  <p className="text-sm text-[#245B3C] mt-3">
                    Selamat, seluruh target tabunganmu sudah terpenuhi.
                  </p>
                )}
              </section>
            );
          })()}

          {/* 3 Vertical Action Buttons matching detail_target.pdf */}
          <div className="space-y-3 pt-1">
            <PrimaryButton onClick={() => navigate(`/targets/${goal.id}/deposit`)}>
              + Catat Tabungan
            </PrimaryButton>
            <SecondaryButton onClick={() => navigate(`/targets/${goal.id}/history`)}>
              Riwayat Tabungan
            </SecondaryButton>
            <SecondaryButton onClick={() => navigate(`/targets/${goal.id}/calculator`)}>
              Kalkulator
            </SecondaryButton>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
