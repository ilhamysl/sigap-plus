import { Head, Link, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import type { FlashProps, SharedProps } from '../types/sigap';

interface Props {
    title: string;
    children: ReactNode;
}

function roleLabel(role?: string): string {
    switch (role) {
        case 'super_admin':
            return 'Super Admin';
        case 'admin':
            return 'Admin';
        default:
            return 'Operator';
    }
}

export default function PortalLayout({ title, children }: Props) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const currentPath = page.props.currentPath || '';
    const sipesatPublicUrl = page.props.sipesatPublicUrl || 'https://sipesat.jagoanlupa.xyz';
    const flash = (page.flash || {}) as FlashProps;

    const [sidebarOpen, setSidebarOpen] = useState(false);
    const [banner, setBanner] = useState<{ msg: string; ok: boolean } | null>(null);

    useEffect(() => {
        if (typeof flash.toastError === 'string' && flash.toastError) {
            setBanner({ msg: flash.toastError, ok: false });
        } else if (typeof flash.toast === 'string' && flash.toast) {
            setBanner({ msg: flash.toast, ok: true });
        }
    }, [flash.toast, flash.toastError]);

    useEffect(() => {
        if (!banner) return;
        const t = setTimeout(() => setBanner(null), 5000);
        return () => clearTimeout(t);
    }, [banner]);

    const isSuperAdmin = user?.role === 'super_admin';
    const isAdminOrAbove = user?.role === 'super_admin' || user?.role === 'admin';

    const navItemClass = (href: string) => {
        const active = currentPath === href || (href !== '/dashboard' && currentPath.startsWith(href));
        return (
            'flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-xs font-bold transition ' +
            (active
                ? 'bg-maroon-700 text-white shadow-sm'
                : 'text-slate-600 hover:bg-bone-200 hover:text-maroon-800')
        );
    };

    return (
        <>
            <Head title={`${title} — SIGAP+`} />
            <div className="min-h-screen flex bg-bone-100 text-slate-800">
                {sidebarOpen && (
                    <div
                        onClick={() => setSidebarOpen(false)}
                        className="fixed inset-0 z-40 bg-slate-900/50 backdrop-blur-xs lg:hidden"
                    />
                )}

                {/* Collapsible Sidebar (Bone White, adaptasi brida-portal) */}
                <aside
                    className={`fixed inset-y-0 left-0 z-50 w-72 bg-bone-50 border-r border-bone-300 flex flex-col transition-transform duration-200 lg:static lg:translate-x-0 ${
                        sidebarOpen ? 'translate-x-0' : '-translate-x-full'
                    }`}
                >
                    <div className="h-16 px-5 border-b border-bone-300 bg-maroon-700 text-bone-50 flex items-center justify-between">
                        <Link href="/dashboard" className="min-w-0">
                            <div className="flex items-center gap-2">
                                <span className="text-lg font-extrabold tracking-tight">SIGAP+</span>
                                <span className="text-[10px] font-bold px-2 py-0.5 rounded bg-white/15 border border-white/25">
                                    BRIDA
                                </span>
                            </div>
                            <p className="text-[11px] text-maroon-100 truncate">Portal Induk Layanan Internal</p>
                        </Link>
                        <button
                            type="button"
                            onClick={() => setSidebarOpen(false)}
                            className="lg:hidden text-bone-50/80 hover:text-white p-1"
                            aria-label="Tutup menu"
                        >
                            ✕
                        </button>
                    </div>

                    <div className="flex-1 overflow-y-auto py-5 px-4 space-y-6">
                        {/* Grup 1: Menu Utama */}
                        <div>
                            <div className="px-3 mb-2 text-[11px] font-extrabold uppercase tracking-widest text-slate-400">
                                Menu Utama
                            </div>
                            <nav className="space-y-1">
                                <Link href="/dashboard" className={navItemClass('/dashboard')}>
                                    <span>Dashboard Ikhtisar</span>
                                </Link>
                            </nav>
                        </div>

                        {/* Grup 2: Modul SIPESAT */}
                        <div>
                            <div className="px-3 mb-2 text-[11px] font-extrabold uppercase tracking-widest text-slate-400">
                                Modul SIPESAT
                            </div>
                            <nav className="space-y-1">
                                <Link href="/sipesat/letters" className={navItemClass('/sipesat/letters')}>
                                    <span>Riwayat Surat Masuk</span>
                                </Link>
                                <Link href="/sipesat/employees" className={navItemClass('/sipesat/employees')}>
                                    <span>Direktori Pegawai</span>
                                </Link>
                                <Link href="/sipesat/connections" className={navItemClass('/sipesat/connections')}>
                                    <span>Koneksi WA &amp; SRIKANDI</span>
                                </Link>
                                {isAdminOrAbove && (
                                    <Link href="/sipesat/settings" className={navItemClass('/sipesat/settings')}>
                                        <span>Pengaturan SIPESAT</span>
                                    </Link>
                                )}
                            </nav>
                        </div>

                        {/* Grup 3: Administrasi Sistem */}
                        {isAdminOrAbove && (
                            <div>
                                <div className="px-3 mb-2 text-[11px] font-extrabold uppercase tracking-widest text-slate-400">
                                    Administrasi Sistem
                                </div>
                                <nav className="space-y-1">
                                    <Link href="/users" className={navItemClass('/users')}>
                                        <span>Manajemen Akun &amp; Role</span>
                                    </Link>
                                    {isSuperAdmin && (
                                        <Link href="/audit-logs" className={navItemClass('/audit-logs')}>
                                            <span>Log Audit SIGAP+</span>
                                        </Link>
                                    )}
                                    {isSuperAdmin && (
                                        <a
                                            href={sipesatPublicUrl}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-semibold text-slate-600 hover:bg-bone-200 hover:text-maroon-800 transition"
                                        >
                                            <span>Console Darurat SIPESAT</span>
                                            <span className="text-[10px] text-slate-400">↗</span>
                                        </a>
                                    )}
                                </nav>
                            </div>
                        )}
                    </div>

                    {/* Footer User Info */}
                    <div className="p-4 border-t border-bone-300 bg-bone-100/80 space-y-2">
                        <div className="min-w-0">
                            <div className="text-xs font-bold text-slate-900 truncate">{user?.name}</div>
                            <div className="text-[11px] text-slate-500 truncate">{user?.email}</div>
                            <span className="inline-block mt-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded bg-maroon-50 text-maroon-700 border border-maroon-200">
                                {roleLabel(user?.role)}
                            </span>
                        </div>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="w-full py-1.5 px-3 rounded-lg text-xs font-semibold bg-white hover:bg-maroon-50 text-maroon-700 border border-bone-300 transition cursor-pointer"
                        >
                            Keluar (Logout)
                        </Link>
                    </div>
                </aside>

                {/* Main Content Area */}
                <div className="flex-1 flex flex-col min-w-0">
                    <header className="h-16 bg-bone-50/95 backdrop-blur-md border-b border-bone-300 sticky top-0 z-30 px-4 sm:px-6 flex items-center justify-between gap-4">
                        <div className="flex items-center gap-3 min-w-0">
                            <button
                                type="button"
                                onClick={() => setSidebarOpen(true)}
                                className="lg:hidden px-2.5 py-1.5 rounded-lg border border-bone-300 bg-white text-slate-700 text-xs font-bold"
                            >
                                Menu
                            </button>
                            <h1 className="text-base sm:text-lg font-extrabold text-slate-900 truncate">{title}</h1>
                        </div>
                        <div className="flex items-center gap-2 text-xs text-slate-500 shrink-0">
                            <span className="hidden sm:inline font-semibold text-slate-700">{user?.name}</span>
                            <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-maroon-50 text-maroon-700 border border-maroon-200">
                                {roleLabel(user?.role)}
                            </span>
                        </div>
                    </header>

                    <main className="flex-1 p-4 sm:p-6 lg:p-8 max-w-6xl w-full mx-auto space-y-6">
                        {children}
                    </main>
                </div>
            </div>

            {banner && (
                <div
                    className={`fixed bottom-5 right-5 z-50 max-w-sm px-4 py-3 rounded-xl shadow-lg text-xs font-semibold border ${
                        banner.ok
                            ? 'bg-bone-50 text-slate-900 border-maroon-700'
                            : 'bg-maroon-700 text-bone-50 border-maroon-900'
                    }`}
                >
                    {banner.msg}
                </div>
            )}
        </>
    );
}
