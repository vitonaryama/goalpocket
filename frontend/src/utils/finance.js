import { formatRupiah } from './format';

function startOfDay(date) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

export function remainingAmount(target, current) {
  const t = Number(target) || 0;
  const c = Number(current) || 0;
  if (t <= 0 || c >= t) return 0;
  return Math.round(t - c);
}

export function daysBetween(start, deadlineStr) {
  if (!deadlineStr) return 0;
  const parts = String(deadlineStr).split('T')[0].split('-');
  if (parts.length !== 3) return 0;
  const s = startOfDay(start);
  const d = new Date(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]));
  return Math.round((d.getTime() - s.getTime()) / (1000 * 60 * 60 * 24));
}

export function monthsBetween(start, deadlineStr) {
  if (!deadlineStr) return 0;
  const parts = String(deadlineStr).split('T')[0].split('-');
  if (parts.length !== 3) return 0;
  const s = startOfDay(start);
  const d = new Date(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]));
  if (d < s) return 0;
  let months = (d.getFullYear() - s.getFullYear()) * 12 + (d.getMonth() - s.getMonth());
  if (d.getDate() > s.getDate()) months += 1;
  return Math.max(1, months);
}

export function calculateRecommendationByDeadline(target, current, deadlineStr, now = new Date()) {
  const remaining = remainingAmount(target, current);
  if (remaining <= 0) {
    return {
      remaining_amount: 0,
      remaining_days: 0,
      remaining_months: 0,
      monthly_recommendation: 0,
      daily_recommendation: 0,
      is_achieved: true,
      is_overdue: false,
      status_message: 'Target sudah tercapai! Kamu tidak perlu menambah setoran lagi.',
    };
  }

  if (!deadlineStr) {
    return {
      remaining_amount: remaining,
      remaining_days: 0,
      remaining_months: 0,
      monthly_recommendation: 0,
      daily_recommendation: 0,
      is_achieved: false,
      is_overdue: false,
      status_message: 'Pilih tenggat waktu untuk menghitung kebutuhan menabung.',
    };
  }

  const rawDays = daysBetween(now, deadlineStr);
  if (rawDays < 0) {
    return {
      remaining_amount: remaining,
      remaining_days: 0,
      remaining_months: 0,
      monthly_recommendation: 0,
      daily_recommendation: 0,
      is_achieved: false,
      is_overdue: true,
      status_message: 'Tenggat waktu sudah lewat. Perbarui tenggat waktu untuk menghitung ulang rencana.',
    };
  }

  const effectiveDays = rawDays === 0 ? 1 : rawDays;
  const months = Math.max(1, monthsBetween(now, deadlineStr));
  const monthly = Math.ceil(remaining / months);
  const daily = Math.ceil(remaining / effectiveDays);

  return {
    remaining_amount: remaining,
    remaining_days: effectiveDays,
    remaining_months: months,
    monthly_recommendation: monthly,
    daily_recommendation: daily,
    is_achieved: false,
    is_overdue: false,
    status_message: `Sisihkan ${formatRupiah(monthly)} per bulan atau ${formatRupiah(daily)} per hari.`,
  };
}

export function calculateSimulation(remaining, initialMonthly, simulatedMonthly) {
  const rem = Number(remaining) || 0;
  const initM = Number(initialMonthly) || 0;
  const simM = Number(simulatedMonthly) || 0;

  if (rem <= 0) {
    return {
      initial_months: 0,
      simulated_months: 0,
      month_diff: 0,
      predicted_date: toISODate(new Date()),
      comparison_text: 'Target sudah tercapai',
    };
  }

  const initialMonths = initM > 0 ? Math.ceil(rem / initM) : 0;
  const simulatedMonths = simM > 0 ? Math.ceil(rem / simM) : 0;
  const diff = initialMonths - simulatedMonths;

  let comparisonText = 'Sama dengan rencana awal';
  if (initM <= 0) {
    comparisonText = 'Simulasi berdasarkan rencana bulanan baru';
  } else if (diff > 0) {
    comparisonText = `Lebih cepat ${diff} bulan dari rencana awal`;
  } else if (diff < 0) {
    comparisonText = `Lebih lambat ${Math.abs(diff)} bulan dari rencana awal`;
  }

  const predDate = new Date();
  predDate.setMonth(predDate.getMonth() + simulatedMonths);

  return {
    initial_months: initialMonths,
    simulated_months: simulatedMonths,
    month_diff: diff,
    predicted_date: simM > 0 ? toISODate(predDate) : '',
    comparison_text: comparisonText,
  };
}

export function evaluateFinancialAnalysis(income, expense, requiredSaving) {
  const inc = Number(income) || 0;
  const exp = Number(expense) || 0;
  const req = Number(requiredSaving) || 0;
  const disposable = Math.round(inc - exp);

  if (inc <= 0 && exp <= 0) {
    return {
      disposable_income: 0,
      status: 'no_data',
      status_label: 'Belum Ada Data',
      description: 'Masukkan pemasukan dan pengeluaran bulanan untuk mengetahui apakah target tabunganmu realistis.',
    };
  }

  if (disposable < 0) {
    return {
      disposable_income: disposable,
      status: 'unrealistic',
      status_label: 'Target Tidak Realistis',
      description: `Pengeluaran melebihi pemasukan sebesar ${formatRupiah(Math.abs(disposable))} per bulan. Evaluasi dan kurangi pengeluaran terlebih dahulu.`,
    };
  }
  if (req <= 0) {
    return {
      disposable_income: disposable,
      status: 'realistic',
      status_label: 'Target Realistis',
      description: `Belum ada kebutuhan tabungan aktif. Sisa dana ${formatRupiah(disposable)}/bulan aman untuk mulai menabung.`,
    };
  }
  if (disposable >= req && disposable > 0) {
    return {
      disposable_income: disposable,
      status: 'realistic',
      status_label: 'Target Realistis',
      description: `Sisa dana cukup untuk menabung ${formatRupiah(req)}/bulan dengan cadangan ${formatRupiah(disposable - req)}/bulan.`,
    };
  }
  if (disposable > 0 && disposable < req) {
    return {
      disposable_income: disposable,
      status: 'needs_adjustment',
      status_label: 'Perlu Penyesuaian',
      description: `Sisa dana kurang ${formatRupiah(req - disposable)}/bulan dari kebutuhan. Pertimbangkan menambah tenggat waktu atau mengurangi pengeluaran.`,
    };
  }
  return {
    disposable_income: disposable,
    status: 'unrealistic',
    status_label: 'Target Tidak Realistis',
    description: 'Sisa dana Rp0 karena pemasukan habis untuk pengeluaran. Sesuaikan pengeluaran bulanan sebelum menabung.',
  };
}

function toISODate(date) {
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, '0');
  const d = String(date.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}
