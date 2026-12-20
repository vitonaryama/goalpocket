import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  CircleUserRound,
  Bell,
  HelpCircle,
  LogOut,
  ChevronRight,
  X,
} from 'lucide-react';
import MobileShell from '../components/layout/MobileShell';
import PageHeader from '../components/ui/PageHeader';
import PrimaryButton from '../components/ui/PrimaryButton';
import SecondaryButton from '../components/ui/SecondaryButton';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { profileApi } from '../api';
import { getApiErrorMessage } from '../api/client';

export default function ProfilePage() {
  const navigate = useNavigate();
  const toast = useToast();
  const { user, logout, setUser } = useAuth();

  const [activeModal, setActiveModal] = useState(null); // 'edit' | 'reminder' | 'help' | null
  const [editName, setEditName] = useState(user?.name || '');
  const [editEmail, setEditEmail] = useState(user?.email || '');
  const [reminder, setReminder] = useState({
    is_enabled: false,
    frequency: 'monthly',
    reminder_time: '09:00',
  });
  const [modalError, setModalError] = useState('');
  const [modalSuccess, setModalSuccess] = useState('');
  const [saving, setSaving] = useState(false);

  const openEditModal = () => {
    setEditName(user?.name || '');
    setEditEmail(user?.email || '');
    setModalError('');
    setModalSuccess('');
    setActiveModal('edit');
  };

  const openReminderModal = async () => {
    setModalError('');
    setModalSuccess('');
    setActiveModal('reminder');
    try {
      const res = await profileApi.getReminder();
      const d = res.data?.data;
      if (d) {
        setReminder({
          is_enabled: Boolean(d.is_enabled),
          frequency: d.frequency || 'monthly',
          reminder_time: d.reminder_time ? String(d.reminder_time).slice(0, 5) : '09:00',
        });
      }
    } catch {
      // Gunakan nilai default jika belum ada pengaturan
    }
  };

  const handleSaveProfile = async (e) => {
    e.preventDefault();
    setModalError('');
    setModalSuccess('');

    if (editName.trim().length < 2) {
      setModalError('Nama lengkap minimal 2 karakter.');
      return;
    }

    setSaving(true);
    try {
      const res = await profileApi.update({
        name: editName.trim(),
        email: editEmail.trim(),
      });
      setUser(res.data?.data);
      setModalSuccess('Profil berhasil diperbarui.');
      toast.success('Profil berhasil diperbarui!');
    } catch (err) {
      setModalError(getApiErrorMessage(err, 'Gagal memperbarui profil.'));
    } finally {
      setSaving(false);
    }
  };

  const handleSaveReminder = async (e) => {
    e.preventDefault();
    setModalError('');
    setModalSuccess('');
    setSaving(true);
    try {
      await profileApi.updateReminder({
        is_enabled: reminder.is_enabled,
        frequency: reminder.frequency,
        reminder_time: reminder.reminder_time ? `${reminder.reminder_time}:00` : null,
      });
      setModalSuccess('Pengaturan pengingat berhasil disimpan.');
      toast.success('Pengaturan pengingat berhasil disimpan!');
    } catch (err) {
      setModalError(getApiErrorMessage(err, 'Gagal menyimpan pengingat.'));
    } finally {
      setSaving(false);
    }
  };

  const handleLogout = async () => {
    await logout();
    toast.info('Kamu telah keluar dari akun.');
    navigate('/login', { replace: true });
  };

  const menuItems = [
    { label: 'Edit Profil', icon: CircleUserRound, onClick: openEditModal },
    { label: 'Pengingat Menabung', icon: Bell, onClick: openReminderModal },
    { label: 'Bantuan', icon: HelpCircle, onClick: () => setActiveModal('help') },
    { label: 'Keluar Akun', icon: LogOut, onClick: handleLogout },
  ];

  return (
    <MobileShell className="flex flex-col justify-between">
      <div>
        <PageHeader
          title="Profil Saya"
          subtitle="Pengaturan akun dan preferensi"
          showBack={false}
        />

        {/* Identity Card matching profil.pdf */}
        <section className="bg-white rounded-3xl border border-gray-200/80 p-5 flex items-center gap-4 mb-5">
          <div className="w-16 h-16 rounded-full bg-mint flex items-center justify-center shrink-0">
            <CircleUserRound className="w-9 h-9 text-primary" strokeWidth={2} />
          </div>
          <div className="min-w-0">
            <h2 className="text-lg font-bold text-primary truncate">
              {user?.name || 'Pengguna GoalPocket'}
            </h2>
            <p className="text-sm text-muted truncate">{user?.email || '-'}</p>
          </div>
        </section>

        {/* Menu List */}
        <div className="space-y-3">
          {menuItems.map(({ label, icon: Icon, onClick }) => (
            <button
              key={label}
              type="button"
              onClick={onClick}
              className="w-full bg-white rounded-3xl border border-gray-200/80 px-5 py-4 flex items-center justify-between hover:border-primary/40 transition-all cursor-pointer"
            >
              <div className="flex items-center gap-3.5">
                <Icon className="w-5 h-5 text-primary" strokeWidth={2.2} />
                <span className="text-base font-bold text-primary">{label}</span>
              </div>
              <ChevronRight className="w-5 h-5 text-gray-400" />
            </button>
          ))}
        </div>
      </div>

      <p className="text-center text-xs text-muted mt-12">GoalPocket v1.0</p>

      {/* Modals for Profil sub-items */}
      {activeModal === 'edit' && (
        <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
          <form
            onSubmit={handleSaveProfile}
            className="w-full max-w-sm bg-white rounded-3xl p-6 shadow-xl space-y-4"
          >
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold text-primary">Edit Profil</h2>
              <button
                type="button"
                onClick={() => setActiveModal(null)}
                aria-label="Tutup modal"
                className="p-1.5 rounded-xl text-gray-400 hover:bg-gray-100 cursor-pointer"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            {modalError && <p className="text-xs text-red-600 bg-red-50 p-3 rounded-xl">{modalError}</p>}
            {modalSuccess && <p className="text-xs text-primary bg-mint p-3 rounded-xl font-medium">{modalSuccess}</p>}

            <div>
              <label className="block text-sm font-semibold text-primary mb-1.5">Nama Lengkap</label>
              <input
                type="text"
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
                className="w-full rounded-2xl border border-gray-200 px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            <div>
              <label className="block text-sm font-semibold text-primary mb-1.5">Email</label>
              <input
                type="email"
                value={editEmail}
                onChange={(e) => setEditEmail(e.target.value)}
                className="w-full rounded-2xl border border-gray-200 px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            <div className="flex gap-2.5 pt-2">
              <SecondaryButton onClick={() => setActiveModal(null)}>Tutup</SecondaryButton>
              <PrimaryButton type="submit" disabled={saving}>
                {saving ? 'Menyimpan...' : 'Simpan'}
              </PrimaryButton>
            </div>
          </form>
        </div>
      )}

      {activeModal === 'reminder' && (
        <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
          <form
            onSubmit={handleSaveReminder}
            className="w-full max-w-sm bg-white rounded-3xl p-6 shadow-xl space-y-4"
          >
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold text-primary">Pengingat Menabung</h2>
              <button
                type="button"
                onClick={() => setActiveModal(null)}
                aria-label="Tutup modal"
                className="p-1.5 rounded-xl text-gray-400 hover:bg-gray-100 cursor-pointer"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            {modalError && <p className="text-xs text-red-600 bg-red-50 p-3 rounded-xl">{modalError}</p>}
            {modalSuccess && <p className="text-xs text-primary bg-mint p-3 rounded-xl font-medium">{modalSuccess}</p>}

            <label className="flex items-center justify-between rounded-2xl bg-mint/60 p-4 cursor-pointer">
              <span className="text-sm font-semibold text-primary">Aktifkan Pengingat</span>
              <input
                type="checkbox"
                checked={reminder.is_enabled}
                onChange={(e) => setReminder((p) => ({ ...p, is_enabled: e.target.checked }))}
                className="w-5 h-5 accent-primary"
              />
            </label>

            <div>
              <label className="block text-sm font-semibold text-primary mb-1.5">Frekuensi</label>
              <select
                value={reminder.frequency}
                onChange={(e) => setReminder((p) => ({ ...p, frequency: e.target.value }))}
                className="w-full rounded-2xl border border-gray-200 px-4 py-3 text-sm bg-white outline-none focus:border-primary"
              >
                <option value="daily">Harian</option>
                <option value="weekly">Mingguan</option>
                <option value="monthly">Bulanan</option>
              </select>
            </div>

            <div>
              <label className="block text-sm font-semibold text-primary mb-1.5">Jam Pengingat</label>
              <input
                type="time"
                value={reminder.reminder_time}
                onChange={(e) => setReminder((p) => ({ ...p, reminder_time: e.target.value }))}
                className="w-full rounded-2xl border border-gray-200 px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            <div className="flex gap-2.5 pt-2">
              <SecondaryButton onClick={() => setActiveModal(null)}>Tutup</SecondaryButton>
              <PrimaryButton type="submit" disabled={saving}>
                {saving ? 'Menyimpan...' : 'Simpan'}
              </PrimaryButton>
            </div>
          </form>
        </div>
      )}

      {activeModal === 'help' && (
        <div className="fixed inset-0 z-50 bg-black/40 flex items-center justify-center p-4">
          <div className="w-full max-w-sm bg-white rounded-3xl p-6 shadow-xl space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold text-primary">Bantuan</h2>
              <button
                type="button"
                onClick={() => setActiveModal(null)}
                aria-label="Tutup modal"
                className="p-1.5 rounded-xl text-gray-400 hover:bg-gray-100 cursor-pointer"
              >
                <X className="w-5 h-5" />
              </button>
            </div>
            <div className="text-sm text-muted space-y-2.5 leading-relaxed">
              <p>1. Tambahkan impianmu lewat menu <strong>+ Tambah Target Baru</strong>.</p>
              <p>2. Catat setiap setoran dari halaman <strong>Detail Target</strong> agar progres dan prediksi otomatis terhitung.</p>
              <p>3. Gunakan <strong>Kalkulator</strong> &amp; <strong>Simulasi Tabungan</strong> untuk menyesuaikan rencana bulanan.</p>
              <p>4. Periksa kelayakan tabunganmu di tab <strong>Analisis</strong>.</p>
            </div>
            <PrimaryButton onClick={() => setActiveModal(null)}>Tutup</PrimaryButton>
          </div>
        </div>
      )}
    </MobileShell>
  );
}
