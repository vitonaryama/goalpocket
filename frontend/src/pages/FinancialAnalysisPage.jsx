import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import CurrencyInput from '../components/ui/CurrencyInput';
import PrimaryButton from '../components/ui/PrimaryButton';
import LoadingState from '../components/ui/LoadingState';
import { financialApi } from '../api';
import { getApiErrorMessage } from '../api/client';
import { useToast } from '../context/ToastContext';
import { formatRupiah } from '../utils/format';
import { evaluateFinancialAnalysis } from '../utils/finance';

export default function FinancialAnalysisPage() {
  const navigate = useNavigate();
  const toast = useToast();
  const [income, setIncome] = useState(0);
  const [expense, setExpense] = useState(0);
  const [requiredSaving, setRequiredSaving] = useState(0);
  const [selectedGoalId, setSelectedGoalId] = useState(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [saveMessage, setSaveMessage] = useState('');

  useEffect(() => {
    financialApi
      .getAnalysis()
      .then((res) => {
        const d = res.data?.data;
        if (d) {
          setIncome(Number(d.monthly_income) || 0);
          setExpense(Number(d.monthly_expense) || 0);
          setRequiredSaving(Number(d.required_monthly_saving) || 0);
          setSelectedGoalId(d.selected_goal_id || null);
        }
      })
      .finally(() => setLoading(false));
  }, []);

  const evaluation = evaluateFinancialAnalysis(income, expense, requiredSaving);
  const disposable = evaluation.disposable_income;
  const statusLabel = evaluation.status_label;
  const description = evaluation.description;
  const badgeClass =
    evaluation.status === 'no_data'
      ? 'bg-gray-100 text-gray-600'
      : evaluation.status === 'realistic'
      ? 'bg-mint text-primary'
      : evaluation.status === 'needs_adjustment'
      ? 'bg-amber-100 text-amber-800'
      : 'bg-red-100 text-red-700';

  const handleSaveAndView = async () => {
    setSaving(true);
    setSaveMessage('');
    try {
      await financialApi.saveAnalysis({
        monthly_income: Number(income || 0),
        monthly_expense: Number(expense || 0),
        selected_goal_id: selectedGoalId,
      });
      toast.success('Analisis keuangan berhasil disimpan!');
      setSaveMessage('Analisis tersimpan.');
      navigate('/targets');
    } catch (err) {
      toast.error(getApiErrorMessage(err, 'Gagal menyimpan analisis keuangan.'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <MobileShell>
      <PageHeader
        title="Analisis Keuangan"
        subtitle="Apakah target tabunganmu realistis?"
        showBack={false}
      />

      {loading ? (
        <LoadingState text="Memuat analisis keuangan..." />
      ) : (
        <div className="space-y-5">
          <CurrencyInput
            id="fin-income"
            label="Pemasukan per Bulan"
            value={income}
            onChange={setIncome}
            placeholder="2.000.000"
          />

          <CurrencyInput
            id="fin-expense"
            label="Pengeluaran per Bulan"
            value={expense}
            onChange={setExpense}
            placeholder="1.400.000"
          />

          {/* Sisa Dana per Bulan Card matching analisis_keuangan.pdf */}
          <section className="rounded-3xl bg-mint p-6">
            <p className="text-sm font-medium text-primary">Sisa Dana per Bulan</p>
            <p className="text-[34px] font-bold text-primary tracking-tight mt-2 leading-none">
              {formatRupiah(disposable)}
            </p>
          </section>

          {/* Status Evaluation Card */}
          <section className="rounded-3xl bg-white border border-gray-200/80 p-6">
            <span
              className={`inline-block px-5 py-2 rounded-full text-sm font-bold ${badgeClass}`}
            >
              {statusLabel}
            </span>
            <p className="text-base font-bold text-primary mt-4">
              Kebutuhan: {formatRupiah(requiredSaving)}/bulan
            </p>
            <p className="text-sm text-muted mt-2 leading-relaxed">{description}</p>
            {saveMessage && (
              <p className="text-xs font-semibold text-primary mt-3">{saveMessage}</p>
            )}
          </section>

          <div className="pt-1">
            <PrimaryButton onClick={handleSaveAndView} disabled={saving}>
              {saving ? 'Menyimpan...' : 'Lihat Target Tabungan'}
            </PrimaryButton>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
