package utils

import (
	"testing"
	"time"
)

func TestRemainingAndProgress(t *testing.T) {
	if got := RemainingAmount(6000000, 1500000); got != 4500000 {
		t.Fatalf("expected 4500000, got %v", got)
	}
	if got := RemainingAmount(6000000, 7000000); got != 0 {
		t.Fatalf("expected 0 when achieved/exceeded, got %v", got)
	}
	if got := ProgressPercent(6000000, 1500000); got != 25 {
		t.Fatalf("expected 25, got %v", got)
	}
	if got := ProgressPercent(0, 100000); got != 0 {
		t.Fatalf("expected 0 for zero target (no div by zero), got %v", got)
	}
	if got := ProgressPercent(4000000, 5000000); got != 100 {
		t.Fatalf("expected 100 capped, got %v", got)
	}
}

func TestCalculateRecommendationByDeadline(t *testing.T) {
	now := time.Date(2026, 11, 15, 0, 0, 0, 0, time.Local)
	deadline := time.Date(2027, 11, 15, 0, 0, 0, 0, time.Local)

	// Normal case
	res := CalculateRecommendationByDeadline(6000000, 1500000, now, deadline)
	if res.RemainingAmount != 4500000 || res.RemainingMonths != 12 {
		t.Fatalf("unexpected remaining/months: %+v", res)
	}
	if res.MonthlyRecommendation != 375000 {
		t.Fatalf("expected monthly 375000, got %v", res.MonthlyRecommendation)
	}
	if res.DailyRecommendation <= 0 || res.IsAchieved || res.IsOverdue {
		t.Fatalf("unexpected flags/daily: %+v", res)
	}

	// Already achieved
	achieved := CalculateRecommendationByDeadline(6000000, 6000000, now, deadline)
	if !achieved.IsAchieved || achieved.RemainingAmount != 0 || achieved.MonthlyRecommendation != 0 || achieved.DailyRecommendation != 0 {
		t.Fatalf("expected achieved state, got %+v", achieved)
	}

	// Overdue deadline
	past := time.Date(2026, 10, 1, 0, 0, 0, 0, time.Local)
	overdue := CalculateRecommendationByDeadline(6000000, 1500000, now, past)
	if !overdue.IsOverdue || overdue.MonthlyRecommendation != 0 || overdue.DailyRecommendation != 0 {
		t.Fatalf("expected overdue state without div-by-zero, got %+v", overdue)
	}

	// Deadline is today (avoid division by zero)
	todayRes := CalculateRecommendationByDeadline(1000000, 400000, now, now)
	if todayRes.RemainingDays != 1 || todayRes.DailyRecommendation != 600000 || todayRes.MonthlyRecommendation != 600000 {
		t.Fatalf("expected safe 1-day calculation, got %+v", todayRes)
	}
}

func TestCalculateSimulation(t *testing.T) {
	initM, simM, diff, text := CalculateSimulation(4500000, 375000, 500000)
	if initM != 12 || simM != 9 || diff != 3 || text != "Lebih cepat 3 bulan dari rencana awal" {
		t.Fatalf("unexpected simulation: %d %d %d %q", initM, simM, diff, text)
	}

	_, simSlow, diffSlow, textSlow := CalculateSimulation(4500000, 375000, 250000)
	if simSlow != 18 || diffSlow != -6 || textSlow != "Lebih lambat 6 bulan dari rencana awal" {
		t.Fatalf("unexpected slower simulation: %d %d %q", simSlow, diffSlow, textSlow)
	}

	// Achieved target
	i0, s0, d0, _ := CalculateSimulation(0, 375000, 500000)
	if i0 != 0 || s0 != 0 || d0 != 0 {
		t.Fatalf("expected zeros for achieved target")
	}
}

func TestPredictAchievementDate(t *testing.T) {
	base := time.Date(2026, 11, 15, 0, 0, 0, 0, time.Local)
	months, dateStr := PredictAchievementDate(base, 4500000, 375000)
	if months != 12 || dateStr != "2027-11-15" {
		t.Fatalf("expected 12 months / 2027-11-15, got %d / %s", months, dateStr)
	}

	m0, d0 := PredictAchievementDate(base, 0, 375000)
	if m0 != 0 || d0 != "2026-11-15" {
		t.Fatalf("expected achieved prediction today, got %d / %s", m0, d0)
	}

	mZero, dZero := PredictAchievementDate(base, 4500000, 0)
	if mZero != 0 || dZero != "" {
		t.Fatalf("expected empty prediction when monthly plan is 0, got %d / %s", mZero, dZero)
	}
}

func TestEvaluateFinancialAnalysis(t *testing.T) {
	// No data (income & expense both 0) -> Belum Ada Data
	disp0, status0, label0, _ := EvaluateFinancialAnalysis(0, 0, 375000)
	if disp0 != 0 || status0 != "no_data" || label0 != "Belum Ada Data" {
		t.Fatalf("unexpected no_data eval: %v %s %s", disp0, status0, label0)
	}

	// Realistic
	disp, status, label, _ := EvaluateFinancialAnalysis(2000000, 1400000, 375000)
	if disp != 600000 || status != "realistic" || label != "Target Realistis" {
		t.Fatalf("unexpected realistic eval: %v %s %s", disp, status, label)
	}

	// Needs adjustment
	disp2, status2, label2, _ := EvaluateFinancialAnalysis(2000000, 1750000, 375000)
	if disp2 != 250000 || status2 != "needs_adjustment" || label2 != "Perlu Penyesuaian" {
		t.Fatalf("unexpected needs_adjustment eval: %v %s %s", disp2, status2, label2)
	}

	// Deficit (expense > income)
	disp3, status3, label3, _ := EvaluateFinancialAnalysis(1500000, 2000000, 375000)
	if disp3 != -500000 || status3 != "unrealistic" || label3 != "Target Tidak Realistis" {
		t.Fatalf("unexpected deficit eval: %v %s %s", disp3, status3, label3)
	}

	// Zero disposable with active saving needed
	disp4, status4, label4, _ := EvaluateFinancialAnalysis(1500000, 1500000, 200000)
	if disp4 != 0 || status4 != "unrealistic" || label4 != "Target Tidak Realistis" {
		t.Fatalf("unexpected zero disposable eval: %v %s %s", disp4, status4, label4)
	}
}
