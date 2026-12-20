import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import GoalCard from '../components/ui/GoalCard';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import EmptyState from '../components/ui/EmptyState';
import { goalApi } from '../api';

export default function GoalsListPage() {
  const navigate = useNavigate();
  const [goals, setGoals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    goalApi
      .list()
      .then((res) => setGoals(res.data?.data || []))
      .catch((err) => setError(err.response?.data?.message || 'Gagal memuat daftar target.'))
      .finally(() => setLoading(false));
  }, []);

  return (
    <MobileShell>
      <PageHeader
        title="Semua Target"
        subtitle="Kelola impian dan target tabunganmu"
        backTo="/beranda"
      />

      {loading ? (
        <LoadingState text="Memuat daftar target..." />
      ) : error ? (
        <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
          {error}
        </div>
      ) : goals.length === 0 ? (
        <EmptyState
          title="Belum ada target"
          description="Mulai buat target tabungan pertamamu sekarang."
          actionLabel="+ Buat Target Baru"
          onAction={() => navigate('/targets/new')}
        />
      ) : (
        <div className="space-y-4">
          {goals.map((goal) => (
            <GoalCard
              key={goal.id}
              goal={goal}
              onClick={() => navigate(`/targets/${goal.id}`)}
            />
          ))}

          <div className="pt-3">
            <PrimaryButton onClick={() => navigate('/targets/new')}>
              + Buat Target Baru
            </PrimaryButton>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
