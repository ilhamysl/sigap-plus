import { Link } from '@inertiajs/react';
import type { SipesatState } from '../types/sigap';

interface Props {
    sipesatState?: SipesatState | null;
    isAdminOrAbove: boolean;
    compact?: boolean;
}

interface StepItem {
    num: number;
    title: string;
    done: boolean;
    statusText: string;
    hint: string;
    nextInstruction: string;
    href: string;
    ctaLabel: string;
    adminOnly?: boolean;
}

export default function SetupWorkflowStepper({ sipesatState, isAdminOrAbove, compact = false }: Props) {
    const setting = sipesatState?.setting;
    const waState = sipesatState?.wa?.session?.state || (sipesatState?.wa_error ? 'error' : 'off');
    const waConnected = waState === 'connected';
    const srkAktif = setting?.srikandi_status === 'aktif';
    const groupSet = Boolean(setting?.group_jid && setting.group_jid.trim() !== '');
    const baselineDone = Boolean(setting?.baseline_done);
    const pollingOn = Boolean(setting?.enabled);

    const steps: StepItem[] = [
        {
            num: 1,
            title: 'WhatsApp Gateway',
            done: waConnected,
            statusText: waConnected ? 'Terhubung' : waState === 'qr' ? 'Menunggu Scan QR' : 'Belum Tertaut',
            hint: waConnected
                ? sipesatState?.wa?.session?.phone
                    ? `Tertaut ke +${sipesatState.wa.session.phone}`
                    : 'Sesi WhatsApp aktif'
                : 'Tautkan perangkat WA via QR atau kode pairing',
            nextInstruction:
                'Tahap 1: Buka halaman Koneksi WA & SRIKANDI, lalu tautkan perangkat WhatsApp menggunakan QR Code atau Kode Pairing.',
            href: '/sipesat/connections',
            ctaLabel: 'Tautkan WA',
        },
        {
            num: 2,
            title: 'Koneksi SRIKANDI',
            done: srkAktif,
            statusText: srkAktif
                ? 'Aktif'
                : setting?.srikandi_status === 'perlu_sambung'
                  ? 'Perlu Sambung Ulang'
                  : 'Belum Disetup',
            hint: srkAktif
                ? 'Token sesi SRIKANDI aktif & valid'
                : 'Login SRIKANDI lalu tempel kode SLTSK1 dari Bookmarklet',
            nextInstruction:
                'Tahap 2: Login ke srikandi.arsip.go.id, jalankan Bookmarklet/Snippet untuk menyalin kode SLTSK1, lalu simpan di halaman Koneksi.',
            href: '/sipesat/connections',
            ctaLabel: 'Sambung SRIKANDI',
        },
        {
            num: 3,
            title: 'Grup WA & Routing',
            done: groupSet,
            statusText: groupSet ? 'Sudah Disetup' : 'Belum Dipilih',
            hint: groupSet ? 'Grup tujuan jalur umum sudah diatur' : 'Pilih Grup WA tujuan & opsi routing surat privat',
            nextInstruction:
                'Tahap 3: Pilih Grup WhatsApp tujuan untuk surat umum serta atur opsi pengiriman surat privat di halaman Pengaturan SIPESAT.',
            href: '/sipesat/settings',
            ctaLabel: 'Atur Grup WA',
            adminOnly: true,
        },
        {
            num: 4,
            title: 'Baseline Anti-Banjir',
            done: baselineDone,
            statusText: baselineDone ? 'Selesai' : 'Belum Dijalankan',
            hint: baselineDone
                ? 'Surat lama sudah ditandai agar tidak spam ke grup'
                : 'Klik Cek Sekarang untuk menandai surat lama sebagai baseline',
            nextInstruction:
                'Tahap 4: Jalankan tombol "Cek Sekarang" di halaman Koneksi agar surat lama tercatat sebagai baseline (mencegah grup WA kebanjiran pesan lama).',
            href: '/sipesat/connections',
            ctaLabel: 'Jalankan Baseline',
        },
        {
            num: 5,
            title: 'Polling Otomatis',
            done: pollingOn,
            statusText: pollingOn ? `Aktif (${setting?.poll_interval_min || 5} mnt)` : 'Nonaktif',
            hint: pollingOn
                ? 'Sistem otomatis memantau & meneruskan surat masuk baru'
                : 'Centang Aktifkan Polling Otomatis di Pengaturan SIPESAT',
            nextInstruction:
                'Tahap 5 (Terakhir): Aktifkan "Polling Otomatis" pada halaman Pengaturan SIPESAT agar setiap surat masuk baru otomatis dikirim ke WhatsApp.',
            href: '/sipesat/settings',
            ctaLabel: 'Aktifkan Polling',
            adminOnly: true,
        },
    ];

    const doneCount = steps.filter((s) => s.done).length;
    const pct = Math.round((doneCount / steps.length) * 100);
    const nextStep = steps.find((s) => !s.done);
    const allDone = doneCount === steps.length;

    return (
        <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
            {/* Header & Progress Bar */}
            <div className="px-5 py-4 border-b border-bone-300 flex flex-wrap items-center justify-between gap-3">
                <div>
                    <div className="flex items-center gap-2">
                        <h3 className="text-sm font-extrabold text-slate-900">
                            Alur Pengerjaan &amp; Kesiapan SIPESAT
                        </h3>
                        <span
                            className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                                allDone
                                    ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                    : 'bg-amber-50 text-amber-800 border-amber-200'
                            }`}
                        >
                            {doneCount}/{steps.length} Tahap Selesai ({pct}%)
                        </span>
                    </div>
                    <p className="text-xs text-slate-500 mt-0.5">
                        Ikuti 5 tahap berurutan agar distribusi surat masuk SRIKANDI ke WhatsApp berjalan aman.
                    </p>
                </div>

                {!allDone && nextStep && (!nextStep.adminOnly || isAdminOrAbove) && (
                    <Link
                        href={nextStep.href}
                        className="px-3.5 py-1.5 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 text-xs font-bold transition"
                    >
                        Lanjut Tahap {nextStep.num}: {nextStep.ctaLabel} &rarr;
                    </Link>
                )}
            </div>

            {/* Progress Bar Strip */}
            <div className="h-1.5 bg-bone-200 w-full">
                <div
                    className={`h-full transition-all duration-300 ${allDone ? 'bg-emerald-600' : 'bg-maroon-700'}`}
                    style={{ width: `${pct}%` }}
                />
            </div>

            {/* Next-Step Guidance Banner */}
            <div className="px-5 pt-4">
                {allDone ? (
                    <div className="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-xs font-semibold text-emerald-900 flex items-center justify-between gap-2">
                        <span>
                            ✓ Semua 5 tahap telah selesai! Sistem SIPESAT siap dan aktif memantau surat masuk SRIKANDI
                            secara otomatis.
                        </span>
                    </div>
                ) : (
                    nextStep && (
                        <div className="p-3 rounded-xl bg-amber-50 border border-amber-200 text-xs text-amber-950 flex flex-wrap items-center justify-between gap-2">
                            <span>
                                <b className="font-bold">Langkah Berikutnya:</b> {nextStep.nextInstruction}
                                {nextStep.adminOnly && !isAdminOrAbove && (
                                    <span className="ml-1 text-amber-800 font-semibold">
                                        (Memerlukan akun Admin/Super Admin)
                                    </span>
                                )}
                            </span>
                        </div>
                    )
                )}
            </div>

            {/* 5 Step Cards */}
            <div className={`p-5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 ${compact ? 'pt-3' : ''}`}>
                {steps.map((step) => {
                    const isNext = nextStep?.num === step.num;
                    const cardStyle = step.done
                        ? 'bg-white border-emerald-200'
                        : isNext
                          ? 'bg-white border-maroon-300 ring-1 ring-maroon-200'
                          : 'bg-bone-100/70 border-bone-300';

                    return (
                        <div
                            key={step.num}
                            className={`rounded-xl border p-3.5 flex flex-col justify-between gap-2.5 ${cardStyle}`}
                        >
                            <div className="space-y-1.5">
                                <div className="flex items-center justify-between gap-1.5">
                                    <span
                                        className={`inline-flex items-center justify-center w-6 h-6 rounded-full text-[11px] font-extrabold ${
                                            step.done
                                                ? 'bg-emerald-600 text-white'
                                                : isNext
                                                  ? 'bg-maroon-700 text-white'
                                                  : 'bg-bone-300 text-slate-700'
                                        }`}
                                    >
                                        {step.done ? '✓' : step.num}
                                    </span>
                                    <span
                                        className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                                            step.done
                                                ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                                : isNext
                                                  ? 'bg-amber-50 text-amber-800 border-amber-200'
                                                  : 'bg-bone-200 text-slate-600 border-bone-300'
                                        }`}
                                    >
                                        {step.done ? 'Sudah Disetup' : isNext ? 'Tahap Aktif' : 'Menunggu'}
                                    </span>
                                </div>

                                <div className="text-xs font-extrabold text-slate-900">{step.title}</div>
                                <div className="text-[11px] font-semibold text-slate-600">{step.statusText}</div>
                                {!compact && (
                                    <p className="text-[11px] text-slate-500 leading-relaxed">{step.hint}</p>
                                )}
                            </div>

                            <div className="pt-1">
                                {step.adminOnly && !isAdminOrAbove ? (
                                    <span className="text-[11px] font-semibold text-slate-400">
                                        Diatur oleh Admin
                                    </span>
                                ) : (
                                    <Link
                                        href={step.href}
                                        className={`text-[11px] font-bold hover:underline ${
                                            step.done ? 'text-emerald-700' : 'text-maroon-700'
                                        }`}
                                    >
                                        {step.done ? 'Lihat / Kelola →' : `${step.ctaLabel} →`}
                                    </Link>
                                )}
                            </div>
                        </div>
                    );
                })}
            </div>
        </section>
    );
}
