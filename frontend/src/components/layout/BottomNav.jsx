import { NavLink, useLocation } from 'react-router-dom';
import { Home, Target, BarChart3, CircleUserRound } from 'lucide-react';

const NAV_ITEMS = [
  { to: '/beranda', label: 'Beranda', icon: Home, match: (p) => p === '/' || p === '/beranda' },
  { to: '/targets', label: 'Target', icon: Target, match: (p) => p.startsWith('/targets') || p.startsWith('/calculator') || p.startsWith('/simulation') },
  { to: '/analysis', label: 'Analisis', icon: BarChart3, match: (p) => p.startsWith('/analysis') },
  { to: '/profile', label: 'Profil', icon: CircleUserRound, match: (p) => p.startsWith('/profile') },
];

export default function BottomNav() {
  const { pathname } = useLocation();

  return (
    <nav className="sticky bottom-0 left-0 right-0 z-20 bg-white border-t border-gray-200/80 px-2 py-2.5">
      <div className="grid grid-cols-4 gap-1">
        {NAV_ITEMS.map(({ to, label, icon: Icon, match }) => {
          const active = match(pathname);
          return (
            <NavLink
              key={to}
              to={to}
              className={`flex flex-col items-center justify-center gap-1 py-1 rounded-xl transition-colors ${
                active ? 'text-primary font-semibold' : 'text-gray-400 hover:text-gray-600'
              }`}
            >
              <Icon className="w-5 h-5" strokeWidth={active ? 2.4 : 1.8} />
              <span className="text-[11px] leading-none">{label}</span>
            </NavLink>
          );
        })}
      </div>
    </nav>
  );
}
