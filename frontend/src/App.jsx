import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './context/AuthContext';
import { ToastProvider } from './context/ToastContext';
import ProtectedRoute from './components/layout/ProtectedRoute';

import LoginPage from './pages/LoginPage';
import RegisterPage from './pages/RegisterPage';
import DashboardPage from './pages/DashboardPage';
import GoalsListPage from './pages/GoalsListPage';
import AddGoalPage from './pages/AddGoalPage';
import GoalDetailPage from './pages/GoalDetailPage';
import AddDepositPage from './pages/AddDepositPage';
import SavingsHistoryPage from './pages/SavingsHistoryPage';
import CalculatorPage from './pages/CalculatorPage';
import SimulationPage from './pages/SimulationPage';
import FinancialAnalysisPage from './pages/FinancialAnalysisPage';
import ProfilePage from './pages/ProfilePage';

export default function App() {
  return (
    <ToastProvider>
      <AuthProvider>
        <BrowserRouter>
        <Routes>
          {/* Public Routes */}
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />

          {/* Protected Routes */}
          <Route
            path="/beranda"
            element={
              <ProtectedRoute>
                <DashboardPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets"
            element={
              <ProtectedRoute>
                <GoalsListPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets/new"
            element={
              <ProtectedRoute>
                <AddGoalPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets/:id"
            element={
              <ProtectedRoute>
                <GoalDetailPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets/:id/deposit"
            element={
              <ProtectedRoute>
                <AddDepositPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets/:id/history"
            element={
              <ProtectedRoute>
                <SavingsHistoryPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets/:id/calculator"
            element={
              <ProtectedRoute>
                <CalculatorPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/calculator"
            element={
              <ProtectedRoute>
                <CalculatorPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/targets/:id/simulation"
            element={
              <ProtectedRoute>
                <SimulationPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/simulation"
            element={
              <ProtectedRoute>
                <SimulationPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/analysis"
            element={
              <ProtectedRoute>
                <FinancialAnalysisPage />
              </ProtectedRoute>
            }
          />
          <Route
            path="/profile"
            element={
              <ProtectedRoute>
                <ProfilePage />
              </ProtectedRoute>
            }
          />

          {/* Default Redirect */}
          <Route path="/" element={<Navigate to="/beranda" replace />} />
          <Route path="*" element={<Navigate to="/beranda" replace />} />
        </Routes>
      </BrowserRouter>
      </AuthProvider>
    </ToastProvider>
  );
}
