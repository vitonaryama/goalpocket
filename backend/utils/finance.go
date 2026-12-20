package utils

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// RoundRupiah membulatkan nominal ke bilangan bulat terdekat.
func RoundRupiah(val float64) float64 {
	return math.Round(val)
}

// RemainingAmount menghitung sisa target tabungan (>= 0).
func RemainingAmount(target, current float64) float64 {
	if target <= 0 || current >= target {
		return 0
	}
	return RoundRupiah(target - current)
}

// ProgressPercent menghitung persentase progres (0 - 100).
func ProgressPercent(target, current float64) int {
	if target <= 0 {
		return 0
	}
	if current >= target {
		return 100
	}
	pct := int(math.Round((current / target) * 100))
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// StartOfDay menormalkan waktu ke jam 00:00:00 lokal.
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// DaysBetween menghitung selisih hari kalender dari start ke deadline (negatif jika sudah lewat).
func DaysBetween(start, deadline time.Time) int {
	s := StartOfDay(start)
	d := StartOfDay(deadline)
	return int(math.Round(d.Sub(s).Hours() / 24.0))
}

// MonthsBetween menghitung jumlah bulan dari start ke deadline (minimal 1 jika deadline >= start, 0 jika sudah lewat).
func MonthsBetween(start, deadline time.Time) int {
	s := StartOfDay(start)
	d := StartOfDay(deadline)
	if d.Before(s) {
		return 0
	}
	y1, m1, day1 := s.Date()
	y2, m2, day2 := d.Date()
	months := (y2-y1)*12 + int(m2-m1)
	if day2 > day1 {
		months++
	}
	if months < 1 {
		return 1
	}
	return months
}

// RecommendationResult menampung hasil lengkap kalkulator tabungan.
type RecommendationResult struct {
	RemainingAmount       float64 `json:"remaining_amount"`
	RemainingDays         int     `json:"remaining_days"`
	RemainingMonths       int     `json:"remaining_months"`
	MonthlyRecommendation float64 `json:"monthly_recommendation"`
	DailyRecommendation   float64 `json:"daily_recommendation"`
	IsAchieved            bool    `json:"is_achieved"`
	IsOverdue             bool    `json:"is_overdue"`
	StatusMessage         string  `json:"status_message"`
}

// CalculateRecommendationByDeadline menghitung kebutuhan tabungan berdasarkan tenggat waktu aktual.
// Rumus:
// - Sisa target = max(0, target - saldo saat ini)
// - Kebutuhan bulanan = ceil(sisa target / jumlah bulan tersisa)
// - Kebutuhan harian = ceil(sisa target / jumlah hari tersisa)
func CalculateRecommendationByDeadline(target, current float64, now, deadline time.Time) RecommendationResult {
	remaining := RemainingAmount(target, current)
	if remaining <= 0 {
		return RecommendationResult{
			RemainingAmount: 0,
			IsAchieved:      true,
			StatusMessage:   "Target sudah tercapai! Kamu tidak perlu menambah setoran lagi.",
		}
	}

	days := DaysBetween(now, deadline)
	if days < 0 {
		return RecommendationResult{
			RemainingAmount: remaining,
			RemainingDays:   0,
			RemainingMonths: 0,
			IsOverdue:       true,
			StatusMessage:   "Tenggat waktu sudah lewat. Perbarui tenggat waktu untuk menghitung ulang rencana.",
		}
	}

	// Jika tenggat tepat hari ini, anggap 1 hari tersisa untuk menghindari pembagian dengan nol.
	effectiveDays := days
	if effectiveDays == 0 {
		effectiveDays = 1
	}
	months := MonthsBetween(now, deadline)
	if months < 1 {
		months = 1
	}

	monthly := math.Ceil(remaining / float64(months))
	daily := math.Ceil(remaining / float64(effectiveDays))

	return RecommendationResult{
		RemainingAmount:       remaining,
		RemainingDays:         effectiveDays,
		RemainingMonths:       months,
		MonthlyRecommendation: monthly,
		DailyRecommendation:   daily,
		StatusMessage:         fmt.Sprintf("Sisihkan %s per bulan atau %s per hari.", FormatRupiah(monthly), FormatRupiah(daily)),
	}
}

// CalculateMonthlyRecommendation mempertahankan kompatibilitas input jumlah bulan langsung.
func CalculateMonthlyRecommendation(target, current float64, remainingMonths int) (remaining, monthly, daily float64) {
	remaining = RemainingAmount(target, current)
	if remaining <= 0 || remainingMonths <= 0 {
		return remaining, 0, 0
	}
	monthly = math.Ceil(remaining / float64(remainingMonths))
	daily = math.Ceil(remaining / float64(remainingMonths*30))
	return remaining, monthly, daily
}

// CalculateSimulation membandingkan estimasi waktu rencana awal dengan nominal simulasi
// tanpa mengubah saldo aktual pengguna.
func CalculateSimulation(remaining, initialMonthly, simulatedMonthly float64) (initialMonths, simulatedMonths, monthDiff int, comparisonText string) {
	if remaining <= 0 {
		return 0, 0, 0, "Target sudah tercapai"
	}
	if initialMonthly > 0 {
		initialMonths = int(math.Ceil(remaining / initialMonthly))
	}
	if simulatedMonthly > 0 {
		simulatedMonths = int(math.Ceil(remaining / simulatedMonthly))
	}
	monthDiff = initialMonths - simulatedMonths

	switch {
	case initialMonthly <= 0:
		comparisonText = "Simulasi berdasarkan rencana bulanan baru"
	case monthDiff > 0:
		comparisonText = fmt.Sprintf("Lebih cepat %d bulan dari rencana awal", monthDiff)
	case monthDiff < 0:
		comparisonText = fmt.Sprintf("Lebih lambat %d bulan dari rencana awal", -monthDiff)
	default:
		comparisonText = "Sama dengan rencana awal"
	}
	return initialMonths, simulatedMonths, monthDiff, comparisonText
}

// PredictAchievementDate menghitung estimasi tanggal pencapaian berdasarkan saldo aktual,
// rencana tabungan bulanan, dan tanggal saat ini.
func PredictAchievementDate(baseDate time.Time, remaining, monthlyPlan float64) (estimatedMonths int, predictedDate string) {
	if remaining <= 0 {
		return 0, StartOfDay(baseDate).Format("2006-01-02")
	}
	if monthlyPlan <= 0 {
		return 0, ""
	}
	estimatedMonths = int(math.Ceil(remaining / monthlyPlan))
	predicted := StartOfDay(baseDate).AddDate(0, estimatedMonths, 0)
	return estimatedMonths, predicted.Format("2006-01-02")
}

// EvaluateFinancialAnalysis mengevaluasi kelayakan finansial bulanan terhadap kebutuhan menabung.
// Klasifikasi:
// - no_data         -> "Belum Ada Data" (ketika pemasukan & pengeluaran belum diisi)
// - realistic       -> "Target Realistis"
// - needs_adjustment-> "Perlu Penyesuaian"
// - unrealistic     -> "Target Tidak Realistis"
func EvaluateFinancialAnalysis(income, expense, requiredSaving float64) (disposable float64, status, statusLabel, description string) {
	disposable = RoundRupiah(income - expense)

	if income <= 0 && expense <= 0 {
		return 0, "no_data", "Belum Ada Data",
			"Masukkan pemasukan dan pengeluaran bulanan untuk mengetahui apakah target tabunganmu realistis."
	}

	switch {
	case disposable < 0:
		deficit := math.Abs(disposable)
		status = "unrealistic"
		statusLabel = "Target Tidak Realistis"
		description = fmt.Sprintf(
			"Pengeluaran melebihi pemasukan sebesar %s per bulan. Evaluasi dan kurangi pengeluaran terlebih dahulu.",
			FormatRupiah(deficit),
		)
	case requiredSaving <= 0:
		status = "realistic"
		statusLabel = "Target Realistis"
		description = fmt.Sprintf(
			"Belum ada kebutuhan tabungan aktif. Sisa dana %s/bulan aman untuk mulai menabung.",
			FormatRupiah(disposable),
		)
	case disposable >= requiredSaving && disposable > 0:
		surplus := disposable - requiredSaving
		status = "realistic"
		statusLabel = "Target Realistis"
		description = fmt.Sprintf(
			"Sisa dana cukup untuk menabung %s/bulan dengan cadangan %s/bulan.",
			FormatRupiah(requiredSaving),
			FormatRupiah(surplus),
		)
	case disposable > 0 && disposable < requiredSaving:
		shortfall := requiredSaving - disposable
		status = "needs_adjustment"
		statusLabel = "Perlu Penyesuaian"
		description = fmt.Sprintf(
			"Sisa dana kurang %s/bulan dari kebutuhan. Pertimbangkan menambah tenggat waktu atau mengurangi pengeluaran.",
			FormatRupiah(shortfall),
		)
	default:
		status = "unrealistic"
		statusLabel = "Target Tidak Realistis"
		description = "Sisa dana Rp0 karena pemasukan habis untuk pengeluaran. Sesuaikan pengeluaran bulanan sebelum menabung."
	}

	return disposable, status, statusLabel, description
}

// FormatRupiah memformat angka bulat ke format Rp1.500.000.
func FormatRupiah(amount float64) string {
	n := int64(math.Round(amount))
	negative := n < 0
	if negative {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	length := len(s)
	for i, ch := range s {
		if i > 0 && (length-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	if negative {
		return "-Rp" + b.String()
	}
	return "Rp" + b.String()
}

// FirstDayOfMonth mengembalikan tanggal 1 dari bulan yang diberikan.
func FirstDayOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

// ParseDate parses YYYY-MM-DD strictly.
func ParseDate(dateStr string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), time.Local)
}
