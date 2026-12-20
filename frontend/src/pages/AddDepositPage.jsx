import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import CategoryIcon from '../components/ui/CategoryIcon';
import CurrencyInput from '../components/ui/CurrencyInput';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import { goalApi, transactionApi } from '../api';
import { getApiErrorMessage } from '../api/client';
import { useToast } from '../context/ToastContext';
import { formatRupiah, todayISO } from '../utils/format';

export default function AddDepositPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [goal, setGoal] = useState(null);
  const [amount, setAmount] = useState('');
  const [txDate, setTxDate] = useState(todayISO());
  const [note, setNote] = useState('');
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    goalApi
      .get(id)
      .then((res) => setGoal(res.data?.data))
      .catch((err) => setError(err.response?.data?.message || 'Gagal memuat target.'))
      .finally(() => setLoading(false));
  }, [id]);

  const previewBalance = Number(goal?.current_balance || 0) + Number(amount || 0);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!amount || Number(amount) <= 0) {
      setError('Nominal setoran harus lebih dari Rp0.');
      return;
    }

    setSubmitting(true);
    try {
      await transactionApi.create(id, {
        amount: Number(amount),
        transaction_date: txDate,
        note: note.trim() || null,
      });
      toast.success('Setoran tabungan berhasil dicatat!');
      navigate(`/targets/${id}`, { replace: true });
    } catch (err) {
      const msg = getApiErrorMessage(err, 'Gagal menyimpan setoran.');
      setError(msg);
      toast.error(msg);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <MobileShell>
      <PageHeader
        title="Catat Tabungan"
        subtitle="Tambahkan uang ke target pilihanmu"
        backTo={`/targets/${id}`}
      />

      {loading ? (
        <LoadingState text="Memuat data target..." />
      ) : (
        <form onSubmit={handleSubmit} className="space-y-5" noValidate>
          {error && (
            <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
              {error}
            </div>
          )}

          {/* Target Dipilih Card matching catat tabungan.pdf */}
          {goal && (
            <section className="rounded-3xl bg-mint p-5">
              <p className="text-xs font-medium text-primary/80">Target Dipilih</p>
              <div className="flex items-center gap-2 mt-1.5">
                <CategoryIcon category={goal.category} bare size="sm" />
                <span className="text-lg font-bold text-primary">{goal.name}</span>
              </div>
            </section>
          )}

          <CurrencyInput
            id="deposit-amount"
            label="Nominal Setoran"
            value={amount}
            onChange={setAmount}
            placeholder="250.000"
          />

          <div>
            <label htmlFor="deposit-date" className="block text-sm font-semibold text-primary mb-2">
              Tanggal Setoran
            </label>
            <input
              id="deposit-date"
              type="date"
              value={txDate}
              onChange={(e) => setTxDate(e.target.value)}
              className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>

          <div>
            <label htmlFor="deposit-note" className="block text-sm font-semibold text-primary mb-2">
              Catatan (Opsional)
            </label>
            <input
              id="deposit-note"
              type="text"
              maxLength={255}
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Contoh: Sisa uang jajan"
              className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>

          {/* Preview Saldo Card */}
          <section className="rounded-3xl bg-white border border-gray-200/80 p-5">
            <p className="text-xs font-medium text-muted">Saldo setelah ditambah</p>
            <p className="text-2xl font-bold text-primary mt-1">
              {formatRupiah(previewBalance)}
            </p>
          </section>

          <div className="pt-1">
            <PrimaryButton type="submit" disabled={submitting}>
              {submitting ? 'Menyimpan...' : 'Simpan Tabungan'}
            </PrimaryButton>
          </div>
        </form>
      )}
    </MobileShell>
  );
}
