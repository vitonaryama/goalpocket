import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import PrimaryButton from '../components/ui/PrimaryButton';
import SecondaryButton from '../components/ui/SecondaryButton';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { getApiErrorMessage } from '../api/client';

export default function RegisterPage() {
  const navigate = useNavigate();
  const { register } = useAuth();
  const toast = useToast();
  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
    password_confirmation: '',
  });
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleChange = (field) => (e) => {
    setForm((prev) => ({ ...prev, [field]: e.target.value }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (form.name.trim().length < 2) {
      setError('Nama lengkap minimal 2 karakter.');
      return;
    }
    if (!form.email.trim() || !form.email.includes('@')) {
      setError('Format email tidak valid.');
      return;
    }
    if (form.password.length < 8) {
      setError('Password minimal 8 karakter.');
      return;
    }
    if (form.password !== form.password_confirmation) {
      setError('Konfirmasi password tidak cocok.');
      return;
    }

    setSubmitting(true);
    try {
      await register(form.name.trim(), form.email.trim(), form.password, form.password_confirmation);
      toast.success('Akun berhasil dibuat!');
      navigate('/beranda', { replace: true });
    } catch (err) {
      setError(getApiErrorMessage(err, 'Gagal membuat akun. Silakan coba lagi.'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <MobileShell showNav={false} className="px-7 pt-10 pb-10">
      <PageHeader
        title="Daftar Akun"
        subtitle="Buat akun untuk mulai menabung"
        backTo="/login"
      />

      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        {error && (
          <div className="rounded-2xl bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-600">
            {error}
          </div>
        )}

        <div>
          <label htmlFor="name" className="block text-sm font-semibold text-primary mb-2">
            Nama Lengkap
          </label>
          <input
            id="name"
            type="text"
            autoComplete="name"
            value={form.name}
            onChange={handleChange('name')}
            placeholder="Nama kamu"
            className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <div>
          <label htmlFor="email" className="block text-sm font-semibold text-primary mb-2">
            Email
          </label>
          <input
            id="email"
            type="email"
            autoComplete="email"
            value={form.email}
            onChange={handleChange('email')}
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
            autoComplete="new-password"
            value={form.password}
            onChange={handleChange('password')}
            placeholder="Minimal 8 karakter"
            className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <div>
          <label htmlFor="password_confirmation" className="block text-sm font-semibold text-primary mb-2">
            Konfirmasi Password
          </label>
          <input
            id="password_confirmation"
            type="password"
            autoComplete="new-password"
            value={form.password_confirmation}
            onChange={handleChange('password_confirmation')}
            placeholder="Ulangi password"
            className="w-full rounded-2xl bg-white border border-gray-200 px-4 py-3.5 text-base text-gray-800 placeholder-gray-400 outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <div className="pt-4 space-y-3">
          <PrimaryButton type="submit" disabled={submitting}>
            {submitting ? 'Membuat akun...' : 'Buat Akun'}
          </PrimaryButton>
          <Link to="/login" className="block">
            <SecondaryButton>Sudah punya akun? Masuk</SecondaryButton>
          </Link>
        </div>
      </form>
    </MobileShell>
  );
}
