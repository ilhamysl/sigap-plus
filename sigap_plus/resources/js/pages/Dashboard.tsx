import { Link, usePage } from '@inertiajs/react';
import SetupWorkflowStepper from '../components/SetupWorkflowStepper';
import PortalLayout from '../layouts/PortalLayout';
import type { ProcessedLetter, SharedProps, SipesatState } from '../types/sigap';

interface Props {
    stats: {
        today_count: number;
        month_count: number;
        total_letters: number;
        private_count: number;
        active_emp_count: number;
        total_users: number;
    };
    recentLetters: ProcessedLetter[];
    sipesatState?: SipesatState | null;
    sipesatError?: string;
}

export default function Dashboard({ stats, recentLetters, sipesatState, sipesatError }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;
    const isAdminOrAbove = user?.role === 'super_admin' || user?.role === 'admin';

    const srkStatus = sipesatState?.setting?.srikandi_status || 'tidak diketahui';
    const waState = sipesatState?.wa?.session?.state || (sipesatState?.wa_error ? 'error' : 'offline');
    const pollingEnabled = Boolean(sipesatState?.setting?.enabled);
    const baselineDone = Boolean(sipesatState?.setting?.baseline_done);

    return (
        <PortalLayout title="Dashboard Ikhtisar">
            {/* Hero Welcome Banner (adaptasi brida-portal) */}
            <section className="bg-linear-to-r from-maroon-900 via-maroon-800 to-slate-900 rounded-2xl p-6 sm:p-7 text-bone-50 shadow-md">
                <div className="flex flex-wrap items-center gap-2 mb-2">
                    <span className="text-[11px] font-bold uppercase px-2.5 py-0.5 rounded-full bg-white/15 border border-white/25">
                        Role: {user?.role}
                    </span>
                    <span className="text-[11px] font-bold px-2.5 py-0.5 rounded-full bg-emerald-500/20 text-emerald-200 border border-emerald-400/30">
                        Modul Aktif: SIPESAT
                    </span>
                </div>
                <h2 className="text-xl sm:text-2xl font-extrabold tracking-tight">
                    Selamat datang kembali, {user?.name}
                </h2>
                <p className="text-xs sm:text-sm text-maroon-100 mt-1 max-w-2xl leading-relaxed">
                    Pantau status integrasi SRIKANDI &amp; WhatsApp Gateway, riwayat distribusi surat masuk, serta kelola direktori pegawai secara terpusat dari portal SIGAP+.
                </p>
            </section>

            {sipesatError && (
                <div className="p-4 rounded-xl bg-maroon-50 border border-maroon-200 text-xs font-semibold text-maroon-800">
                    Koneksi ke engine internal SIPESAT terkendala: {sipesatError}
                </div>
            )}

            {/* Panduan Alur Pengerjaan 5 Tahap */}
            <SetupWorkflowStepper sipesatState={sipesatState} isAdminOrAbove={isAdminOrAbove} />

            {/* 4 Kartu KPI */}
            <section className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                <div className="bg-bone-50 p-5 rounded-2xl border border-bone-300 shadow-xs">
                    <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400">Surat Hari Ini</div>
                    <div className="text-2xl font-extrabold text-slate-900 mt-1">{stats.today_count}</div>
                    <div className="text-xs text-slate-500 mt-1">Bulan ini: <b>{stats.month_count}</b> surat</div>
                </div>

                <div className="bg-bone-50 p-5 rounded-2xl border border-bone-300 shadow-xs">
                    <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400">Total Tercatat</div>
                    <div className="text-2xl font-extrabold text-maroon-700 mt-1">{stats.total_letters}</div>
                    <div className="text-xs text-slate-500 mt-1">Surat privat: <b>{stats.private_count}</b> · Pegawai aktif: <b>{stats.active_emp_count}</b></div>
                </div>

                <div className="bg-bone-50 p-5 rounded-2xl border border-bone-300 shadow-xs">
                    <div className="flex items-center justify-between gap-2">
                        <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400">Mesin SRIKANDI</div>
                        <span
                            className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                                srkStatus === 'aktif'
                                    ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                    : 'bg-amber-50 text-amber-800 border-amber-200'
                            }`}
                        >
                            {srkStatus === 'aktif' ? 'Siap' : 'Perlu Setup'}
                        </span>
                    </div>
                    <div className="text-lg font-extrabold text-slate-900 mt-1 uppercase">{srkStatus}</div>
                    <div className="text-[11px] text-slate-500 mt-0.5">
                        Baseline: <b>{baselineDone ? 'Sudah ✓' : 'Belum'}</b> · Polling: <b>{pollingEnabled ? 'Aktif' : 'Nonaktif'}</b>
                    </div>
                    <Link href="/sipesat/connections" className="text-xs font-semibold text-maroon-700 hover:underline mt-1 inline-block">
                        Kelola koneksi &rarr;
                    </Link>
                </div>

                <div className="bg-bone-50 p-5 rounded-2xl border border-bone-300 shadow-xs">
                    <div className="flex items-center justify-between gap-2">
                        <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400">WhatsApp Gateway</div>
                        <span
                            className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                                waState === 'connected'
                                    ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                    : waState === 'error'
                                      ? 'bg-maroon-50 text-maroon-700 border-maroon-200'
                                      : 'bg-amber-50 text-amber-800 border-amber-200'
                            }`}
                        >
                            {waState === 'connected' ? 'Terhubung' : 'Belum Tertaut'}
                        </span>
                    </div>
                    <div className="text-lg font-extrabold text-slate-900 mt-1 uppercase">{waState}</div>
                    <Link href="/sipesat/connections" className="text-xs font-semibold text-maroon-700 hover:underline mt-1 inline-block">
                        Scan QR / Pairing &rarr;
                    </Link>
                </div>
            </section>

            {/* Tabel Surat Masuk Terbaru */}
            <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                <div className="px-6 py-4 border-b border-bone-300 flex items-center justify-between gap-4">
                    <div>
                        <h3 className="text-sm font-extrabold text-slate-900">Riwayat Surat Masuk Terbaru</h3>
                        <p className="text-xs text-slate-500">8 naskah terakhir yang tercatat pada engine SIPESAT</p>
                    </div>
                    <Link
                        href="/sipesat/letters"
                        className="px-3.5 py-1.5 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 text-xs font-bold transition"
                    >
                        Lihat Semua
                    </Link>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-xs">
                        <thead className="bg-bone-100 text-slate-500 border-b border-bone-300">
                            <tr>
                                <th className="px-5 py-3 font-bold">Nomor Surat</th>
                                <th className="px-5 py-3 font-bold">Perihal</th>
                                <th className="px-5 py-3 font-bold">Jalur</th>
                                <th className="px-5 py-3 font-bold">Status</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-bone-200 bg-white">
                            {recentLetters.length === 0 ? (
                                <tr>
                                    <td colSpan={4} className="px-5 py-8 text-center text-slate-400">
                                        Belum ada surat yang tercatat.
                                    </td>
                                </tr>
                            ) : (
                                recentLetters.map((l) => (
                                    <tr key={l.id} className="hover:bg-bone-50">
                                        <td className="px-5 py-3 font-mono font-semibold text-slate-900 whitespace-nowrap">
                                            {l.nomor_surat || l.srikandi_id}
                                        </td>
                                        <td className="px-5 py-3 text-slate-700 max-w-md truncate">{l.perihal || '-'}</td>
                                        <td className="px-5 py-3">
                                            <span
                                                className={`px-2 py-0.5 rounded-full text-[10px] font-bold uppercase border ${
                                                    l.route === 'personal'
                                                        ? 'bg-maroon-50 text-maroon-700 border-maroon-200'
                                                        : l.route === 'baseline'
                                                          ? 'bg-bone-200 text-slate-600 border-bone-300'
                                                          : 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                                }`}
                                            >
                                                {l.route}
                                            </span>
                                        </td>
                                        <td className="px-5 py-3 font-semibold text-slate-600 uppercase text-[11px]">
                                            {l.status}
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </PortalLayout>
    );
}
