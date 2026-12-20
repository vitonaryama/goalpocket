import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ChevronRight, Sparkles } from 'lucide-react';
import MobileShell from '../components/layout/MobileShell';
import GoalCard from '../components/ui/GoalCard';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import EmptyState from '../components/ui/EmptyState';
import { dashboardApi } from '../api';
import { formatRupiah } from '../utils/format';

export default function DashboardPage() {
  const navigate = useNavigate();
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    dashboardApi
      .get()
      .then((res) => setData(res.data?.data))
      .catch((err) => setError(err.response?.data?.message || 'Gagal memuat data beranda.'))
      .finally(() => setLoading(false));
  }, []);

  return (
    <MobileShell>
      {/* Greeting header matching beranda.pdf */}
      <header className="mb-6">
        <p className="text-sm text-muted">Selamat datang 👋</p>
        <h1 className="text-[30px] font-bold text-primary tracking-tight leading-tight">
          GoalPocket
        </h1>
      </header>

      {loading ? (
        <LoadingState text="Memuat ringkasan tabungan..." />
      ) : error ? (
        <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
          {error}
        </div>
      ) : (
        <div className="space-y-6">
          {/* Hero Total Tabungan Card (sage green) */}
          <section className="rounded-3xl bg-sage p-6">
            <p className="text-sm font-medium text-primary">Total Tabungan Kamu</p>
            <p className="text-[34px] font-bold text-[#1E4D33] tracking-tight mt-2 leading-none">
              {formatRupiah(data?.total_saved || 0)}
            </p>
            <p className="text-xs font-medium text-[#245B3C] mt-4">
              Sedikit demi sedikit, target tercapai!
            </p>
          </section>

          {/* Target Tabungan section */}
          <section>
            <div className="flex items-center justify-between mb-3.5">
              <h2 className="text-xl font-bold text-primary">Target Tabungan</h2>
              <Link
                to="/targets"
                className="inline-flex items-center gap-0.5 text-sm font-semibold text-primary hover:underline"
              >
                Lihat Semua
                <ChevronRight className="w-4 h-4" />
              </Link>
            </div>

            {data?.featured_goal ? (
              <GoalCard
                goal={data.featured_goal}
                onClick={() => navigate(`/targets/${data.featured_goal.id}`)}
              />
            ) : (
              <EmptyState
                title="Belum ada target tabungan"
                description="Buat target impian pertamamu untuk mulai melacak progres tabungan."
              />
            )}
          </section>

          {/* Tips Menabung Card */}
          <section className="rounded-3xl bg-mint p-5">
            <div className="flex items-center gap-2 text-primary font-bold text-base mb-2">
              <Sparkles className="w-4 h-4" strokeWidth={2.4} />
              <span>Tips Menabung</span>
            </div>
            <p className="text-sm text-[#245B3C] leading-relaxed">
              {data?.saving_tip?.text ||
                'Tambahkan target tabungan dan tenggat waktu agar GoalPocket dapat menghitung rekomendasi menabung bulananmu.'}
            </p>
          </section>

          <PrimaryButton onClick={() => navigate('/targets/new')}>
            + Tambah Target Baru
          </PrimaryButton>
        </div>
      )}
    </MobileShell>
  );
}
