import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import CurrencyInput from '../components/ui/CurrencyInput';
import CategoryIcon from '../components/ui/CategoryIcon';
import PrimaryButton from '../components/ui/PrimaryButton';
import { goalApi } from '../api';
import { getApiErrorMessage } from '../api/client';
import { useToast } from '../context/ToastContext';
import { CATEGORY_OPTIONS, todayISO } from '../utils/format';

export default function AddGoalPage() {
  const navigate = useNavigate();
  const toast = useToast();
  const [name, setName] = useState('');
  const [targetAmount, setTargetAmount] = useState('');
  const [initialBalance, setInitialBalance] = useState(0);
  const [deadline, setDeadline] = useState('');
  const [category, setCategory] = useState('elektronik');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!name.trim()) {
      setError('Nama target wajib diisi.');
      return;
    }
    if (!targetAmount || Number(targetAmount) <= 0) {
      setError('Nominal target harus lebih dari Rp0.');
      return;
    }
    if (!deadline) {
      setError('Tenggat waktu wajib dipilih.');
      return;
    }

    setSubmitting(true);
    try {
      const res = await goalApi.create({
        name: name.trim(),
        target_amount: Number(targetAmount),
        initial_balance: Number(initialBalance || 0),
        deadline,
        category,
      });
      const createdId = res.data?.data?.id;
      toast.success('Target tabungan berhasil ditambahkan!');
      navigate(createdId ? `/targets/${createdId}` : '/targets', { replace: true });
    } catch (err) {
      const msg = getApiErrorMessage(err, 'Gagal menyimpan target tabungan.');
      setError(msg);
      toast.error(msg);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <MobileShell>
      <PageHeader
        title="Tambah Target"
        subtitle="Tentukan impian yang ingin dicapai"
        backTo="/targets"
      />

      <form onSubmit={handleSubmit} className="space-y-5" noValidate>
        {error && (
          <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
            {error}
          </div>
        )}

        <div>
          <label htmlFor="goal-name" className="block text-sm font-semibold text-primary mb-2">
            Nama Target
          </label>
          <input
            id="goal-name"
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Contoh: Laptop Baru"
            className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <CurrencyInput
          id="target-amount"
          label="Nominal Target"
          value={targetAmount}
          onChange={setTargetAmount}
          placeholder="6.000.000"
        />

        <CurrencyInput
          id="initial-balance"
          label="Tabungan Awal"
          value={initialBalance}
          onChange={setInitialBalance}
          placeholder="0"
        />

        <div>
          <label htmlFor="deadline" className="block text-sm font-semibold text-primary mb-2">
            Tenggat Waktu
          </label>
          <input
            id="deadline"
            type="date"
            min={todayISO()}
            value={deadline}
            onChange={(e) => setDeadline(e.target.value)}
            className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <div>
          <p className="block text-sm font-semibold text-primary mb-2.5">Kategori</p>
          <div className="grid grid-cols-3 gap-3">
            {CATEGORY_OPTIONS.map((opt) => {
              const active = category === opt.key;
              return (
                <button
                  key={opt.key}
                  type="button"
                  onClick={() => setCategory(opt.key)}
                  className={`flex flex-col items-center justify-center gap-2 py-4 px-2 rounded-2xl border transition-all cursor-pointer ${
                    active
                      ? 'bg-mint border-primary/40 text-primary font-semibold'
                      : 'bg-white border-gray-200 text-gray-600 hover:border-primary/30'
                  }`}
                >
                  <CategoryIcon category={opt.key} bare size="md" />
                  <span className="text-xs font-semibold">{opt.label}</span>
                </button>
              );
            })}
          </div>
        </div>

        <div className="pt-2">
          <PrimaryButton type="submit" disabled={submitting}>
            {submitting ? 'Menyimpan...' : 'Simpan Target'}
          </PrimaryButton>
        </div>
      </form>
    </MobileShell>
  );
}
