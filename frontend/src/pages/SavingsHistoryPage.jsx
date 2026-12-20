import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { Wallet } from 'lucide-react';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import EmptyState from '../components/ui/EmptyState';
import { transactionApi } from '../api';
import { formatRupiah, formatShortDateID } from '../utils/format';

export default function SavingsHistoryPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    transactionApi
      .list(id)
      .then((res) => setData(res.data?.data))
      .catch((err) => setError(err.response?.data?.message || 'Gagal memuat riwayat tabungan.'))
      .finally(() => setLoading(false));
  }, [id]);

  const transactions = data?.transactions || [];

  return (
    <MobileShell>
      <PageHeader
        title="Riwayat Tabungan"
        subtitle={data?.goal_name ? `Semua setoran untuk ${data.goal_name}` : 'Semua setoran target'}
        backTo={`/targets/${id}`}
      />

      {loading ? (
        <LoadingState text="Memuat riwayat setoran..." />
      ) : error ? (
        <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
          {error}
        </div>
      ) : (
        <div className="space-y-4">
          {/* Total Terkumpul Card matching riwayat tabungan.pdf */}
          <section className="rounded-3xl bg-mint p-6">
            <p className="text-sm font-medium text-primary">Total Terkumpul</p>
            <p className="text-[32px] font-bold text-primary tracking-tight mt-1.5 leading-none">
              {formatRupiah(data?.total_collected || 0)}
            </p>
          </section>

          {transactions.length === 0 ? (
            <EmptyState
              icon={Wallet}
              title="Belum ada setoran"
              description="Catat setoran pertamamu untuk mulai melacak progres target ini."
            />
          ) : (
            <div className="space-y-3">
              {transactions.map((tx) => (
                <div
                  key={tx.id}
                  className="bg-white rounded-3xl border border-gray-200/80 px-5 py-4 flex items-center justify-between gap-3"
                >
                  <div className="min-w-0">
                    <p className="text-base font-bold text-primary truncate">
                      {tx.note || (tx.source_type === 'initial' ? 'Tabungan awal' : 'Setoran tabungan')}
                    </p>
                    <p className="text-xs text-muted mt-1">
                      {formatShortDateID(tx.transaction_date)}
                    </p>
                  </div>
                  <p className="text-base font-bold text-primary shrink-0">
                    + {formatRupiah(tx.amount)}
                  </p>
                </div>
              ))}
            </div>
          )}

          <div className="pt-2">
            <PrimaryButton onClick={() => navigate(`/targets/${id}/deposit`)}>
              + Tambah Setoran
            </PrimaryButton>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
