import BottomNav from './BottomNav';

export default function MobileShell({ children, showNav = true, className = '' }) {
  return (
    <div className="min-h-screen bg-[#E9F0EC] flex justify-center">
      <div className="w-full max-w-[430px] min-h-screen bg-bg flex flex-col shadow-xl shadow-emerald-950/5 relative">
        <main className={`flex-1 px-6 pt-7 pb-8 ${className}`}>{children}</main>
        {showNav && <BottomNav />}
      </div>
    </div>
  );
}
