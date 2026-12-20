import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { X } from 'lucide-react';
import MobileShell from '../components/layout/MobileShell';
import PrimaryButton from '../components/ui/PrimaryButton';
import SecondaryButton from '../components/ui/SecondaryButton';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { getApiErrorMessage } from '../api/client';

export default function LoginPage() {
  const navigate = useNavigate();
  const { login } = useAuth();
  const toast = useToast();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [showForgotModal, setShowForgotModal] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!email.trim() || !password) {
      setError('Email dan password wajib diisi.');
      return;
    }

    setSubmitting(true);
    try {
      await login(email.trim(), password);
      toast.success('Berhasil masuk ke GoalPocket!');
      navigate('/beranda', { replace: true });
    } catch (err) {
      setError(getApiErrorMessage(err, 'Gagal masuk. Periksa kembali email dan password kamu.'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <MobileShell showNav={false} className="flex flex-col justify-between px-7 pt-14 pb-10">
      <div>
        {/* Brand Logo matching GoalPocket.pdf */}
        <div className="flex flex-col items-center text-center mb-10">
          <div className="w-24 h-24 rounded-3xl bg-mint flex items-center justify-center mb-5">
            <div className="w-12 h-12 rounded-full border-[4px] border-primary flex items-center justify-center">
              <div className="w-6 h-6 rounded-full border-[3.5px] border-primary" />
            </div>
          </div>
          <h1 className="text-[32px] font-bold text-primary tracking-tight">GoalPocket</h1>
          <p className="text-sm text-muted mt-1">Tabungan kecil, impian besar.</p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-5" noValidate>
          {error && (
            <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
              {error}
            </div>
          )}

          <div>
            <label htmlFor="email" className="block text-sm font-semibold text-primary mb-2">
              Email
            </label>
            <input
              id="email"
              type="email"
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="nama@email.com"
              className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>

          <div>
            <label htmlFor="password" className="block text-sm font-semibold text-primary mb-2">
              Password
            </label>
            <input
              id="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>

          <div className="flex justify-end -mt-1">
            <button
              type="button"
              onClick={() => setShowForgotModal(true)}
              className="text-sm font-semibold text-primary hover:underline cursor-pointer"
            >
              Lupa password?
            </button>
          </div>

          <div className="pt-2 space-y-3">
            <PrimaryButton type="submit" disabled={submitting}>
              {submitting ? 'Memproses...' : 'Masuk'}
            </PrimaryButton>
            <Link to="/register" className="block">
              <SecondaryButton>Daftar Akun</SecondaryButton>
            </Link>
          </div>
        </form>
      </div>

      <p className="text-center text-sm text-muted mt-10">Mulai perjalanan menabungmu 🌱</p>

      {showForgotModal && (
        <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
          <div className="w-full max-w-sm bg-white rounded-3xl p-6 shadow-xl">
            <div className="flex items-center justify-between mb-3">
              <h2 className="text-lg font-bold text-primary">Lupa Password</h2>
              <button
                type="button"
                onClick={() => setShowForgotModal(false)}
                aria-label="Tutup modal"
                className="p-1.5 rounded-xl text-gray-400 hover:bg-gray-100 cursor-pointer"
              >
                <X className="w-5 h-5" />
              </button>
            </div>
            <p className="text-sm text-muted leading-relaxed">
              Fitur reset password melalui email belum tersedia pada versi ini. Pastikan kamu mengingat password saat mendaftar atau hubungi administrator aplikasi untuk bantuan akun.
            </p>
            <div className="mt-5">
              <PrimaryButton onClick={() => setShowForgotModal(false)}>Mengerti</PrimaryButton>
            </div>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
