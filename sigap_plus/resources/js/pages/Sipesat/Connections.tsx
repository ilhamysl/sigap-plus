import { router, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useEffect, useState } from 'react';
import SetupWorkflowStepper from '../../components/SetupWorkflowStepper';
import PortalLayout from '../../layouts/PortalLayout';
import { swalClose, swalConfirm, swalInfo, swalLoading, swalToast, swalWarning } from '../../lib/swal';
import type { FlashProps, SharedProps, SipesatState } from '../../types/sigap';

interface Props {
    sipesatState?: SipesatState | null;
    sipesatError?: string;
}

export default function Connections({ sipesatState, sipesatError }: Props) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const isAdminOrAbove = user?.role === 'super_admin' || user?.role === 'admin';
    const sipesatPublicUrl = page.props.sipesatPublicUrl || 'https://sipesat.jagoanlupa.xyz';
    const flash = (page.flash || {}) as FlashProps;

    const [liveState, setLiveState] = useState<SipesatState | null | undefined>(sipesatState);
    const [copied, setCopied] = useState(false);

    useEffect(() => {
        setLiveState(sipesatState);
    }, [sipesatState]);

    const waSession = liveState?.wa?.session;
    const waState = waSession?.state || (liveState?.wa_error ? 'error' : 'off');
    const waConnected = waState === 'connected';
    const srkSetting = liveState?.setting;
    const srkAktif = srkSetting?.srikandi_status === 'aktif';

    // Auto-polling QR setiap 3 detik saat status starting/qr/connecting
    useEffect(() => {
        if (waState !== 'starting' && waState !== 'qr' && waState !== 'connecting') return;
        const t = setInterval(async () => {
            try {
                const res = await fetch('/sipesat/connections/status');
                const j = (await res.json()) as { ok?: boolean; data?: SipesatState };
                if (j.ok && j.data) setLiveState(j.data);
            } catch {
                // abaikan gangguan sementara
            }
        }, 3000);
        return () => clearInterval(t);
    }, [waState]);

    const pairForm = useForm({ phone: '' });
    const srkForm = useForm({ kode: '' });

    async function handleWAConnect() {
        const ok = await swalConfirm({
            title: 'Mulai Tautkan WhatsApp via QR?',
            text: 'QR Code akan muncul di panel ini dan otomatis diperbarui tiap 3 detik. Siapkan menu Perangkat Tertaut di aplikasi WhatsApp HP Anda.',
            confirmText: 'Ya, Tampilkan QR',
        });
        if (!ok) return;
        swalLoading('Menyiapkan QR WhatsApp...', 'Menghubungi WhatsApp Gateway...');
        router.post(
            '/sipesat/wa/connect',
            {},
            {
                preserveScroll: true,
                onFinish: () => swalClose(),
            },
        );
    }

    async function handleWALogout() {
        const ok = await swalConfirm({
            title: 'Putuskan Sesi WhatsApp Gateway?',
            text: 'Pengiriman notifikasi surat ke WhatsApp akan berhenti sampai perangkat ditautkan ulang.',
            confirmText: 'Ya, Putuskan Sesi',
            danger: true,
        });
        if (!ok) return;
        swalLoading('Memutuskan sesi WhatsApp...');
        router.post(
            '/sipesat/wa/logout',
            {},
            {
                preserveScroll: true,
                onFinish: () => swalClose(),
            },
        );
    }

    async function submitPair(e: FormEvent) {
        e.preventDefault();
        const cleaned = pairForm.data.phone.replace(/\D/g, '');
        if (cleaned.length < 10) {
            void swalWarning('Nomor WhatsApp Belum Valid', 'Masukkan nomor WhatsApp lengkap (contoh: 6281234567890).');
            return;
        }
        const ok = await swalConfirm({
            title: 'Minta Kode Pairing 8 Digit?',
            text: `Kode pairing akan dibuat untuk nomor ${cleaned}. Masukkan kode tersebut di WhatsApp HP → Perangkat Tertaut → Tautkan dengan nomor telepon.`,
            confirmText: 'Minta Kode Pairing',
        });
        if (!ok) return;
        swalLoading('Meminta Kode Pairing...', 'Menghubungi WhatsApp Gateway...');
        pairForm.post('/sipesat/wa/pair', {
            preserveScroll: true,
            onFinish: () => swalClose(),
        });
    }

    async function submitSrikandi(e: FormEvent) {
        e.preventDefault();
        const kode = srkForm.data.kode.trim();
        if (!kode.startsWith('SLTSK1.')) {
            void swalWarning(
                'Format Kode Sambung Tidak Sesuai',
                'Kode sambung SRIKANDI harus diawali dengan "SLTSK1.". Silakan salin ulang dari Bookmarklet atau Console Snippet di srikandi.arsip.go.id.',
            );
            return;
        }
        const ok = await swalConfirm({
            title: 'Simpan & Uji Koneksi SRIKANDI?',
            text: 'Token akan dienkripsi (AES-256-GCM) dan langsung diuji ke server api.arsip.go.id.',
            confirmText: 'Ya, Simpan & Uji',
        });
        if (!ok) return;
        swalLoading('Menguji Koneksi SRIKANDI...', 'Memvalidasi sesi ke api.arsip.go.id...');
        srkForm.post('/sipesat/srikandi/connect', {
            preserveScroll: true,
            onSuccess: () => srkForm.reset(),
            onFinish: () => swalClose(),
        });
    }

    async function handleSrikandiCheck() {
        const isBaseline = !srkSetting?.baseline_done;
        const ok = await swalConfirm({
            title: isBaseline ? 'Jalankan Baseline Surat Lama?' : 'Cek Surat Masuk SRIKANDI Sekarang?',
            text: isBaseline
                ? 'Tahap Baseline akan mencatat seluruh surat yang sudah ada di SRIKANDI ke database TANPA mengirim pesan ke WhatsApp agar grup tidak kebanjiran surat lama.'
                : 'Sistem akan langsung memeriksa naskah masuk baru di SRIKANDI dan meneruskannya ke WhatsApp sesuai aturan routing.',
            confirmText: isBaseline ? 'Ya, Jalankan Baseline' : 'Ya, Cek Sekarang',
        });
        if (!ok) return;
        swalLoading(
            isBaseline ? 'Menjalankan Baseline...' : 'Memeriksa Surat Masuk...',
            'Menghubungi server SRIKANDI...',
        );
        router.post(
            '/sipesat/srikandi/check',
            {},
            {
                preserveScroll: true,
                onFinish: () => swalClose(),
            },
        );
    }

    async function handleSrikandiDisconnect() {
        const ok = await swalConfirm({
            title: 'Putuskan Koneksi SRIKANDI?',
            text: 'Token sesi SRIKANDI akan dihapus dan Polling Otomatis akan dimatikan sampai Anda menyambung ulang.',
            confirmText: 'Ya, Putuskan',
            danger: true,
        });
        if (!ok) return;
        swalLoading('Memutuskan koneksi SRIKANDI...');
        router.post(
            '/sipesat/srikandi/disconnect',
            {},
            {
                preserveScroll: true,
                onFinish: () => swalClose(),
            },
        );
    }

    function copySnippet() {
        if (!liveState?.snippet) {
            void swalWarning('Snippet Tidak Tersedia', 'Engine SIPESAT belum mengirimkan console snippet.');
            return;
        }
        void navigator.clipboard.writeText(liveState.snippet).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 2500);
            void swalToast(
                'success',
                'Console Snippet Tersalin',
                'Buka F12 → Console di tab srikandi.arsip.go.id lalu tempel & Enter.',
            );
        });
    }

    return (
        <PortalLayout title="Koneksi WhatsApp & SRIKANDI">
            {sipesatError && (
                <div className="p-4 rounded-xl bg-maroon-50 border border-maroon-200 text-xs font-semibold text-maroon-800">
                    Gagal menghubungi engine SIPESAT: {sipesatError}
                </div>
            )}

            <SetupWorkflowStepper sipesatState={liveState} isAdminOrAbove={isAdminOrAbove} compact />

            <div className="grid md:grid-cols-2 gap-6">
                {/* Panel WhatsApp Gateway */}
                <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                    <div className="px-5 py-4 border-b border-bone-300 flex items-center justify-between gap-2">
                        <div>
                            <div className="flex items-center gap-2">
                                <span className="text-[10px] font-extrabold uppercase px-2 py-0.5 rounded bg-maroon-50 text-maroon-700 border border-maroon-200">
                                    Tahap 1
                                </span>
                                <h2 className="text-sm font-extrabold text-slate-900">WhatsApp Gateway</h2>
                            </div>
                            <p className="text-xs text-slate-500 mt-0.5">
                                Scan QR atau kode pairing perangkat pengirim
                            </p>
                        </div>
                        <span
                            className={`px-2.5 py-0.5 rounded-full text-xs font-bold border ${
                                waConnected
                                    ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                    : 'bg-amber-50 text-amber-800 border-amber-200'
                            }`}
                        >
                            {waConnected ? 'Sudah Disetup ✓' : waState.toUpperCase()}
                        </span>
                    </div>

                    <div className="p-5 space-y-4">
                        <div className="text-xs bg-bone-100 border border-bone-300 rounded-xl px-3.5 py-3 text-slate-700">
                            {liveState?.wa_error
                                ? liveState.wa_error
                                : waSession?.phone
                                  ? `Tertaut ke +${waSession.phone} (${waSession.name || 'Perangkat Bot'})`
                                  : waSession?.lastError || 'Belum ditautkan. Klik Tautkan QR atau Minta Kode Pairing.'}
                        </div>

                        {waSession?.qr && (
                            <div className="flex flex-col items-center p-4 bg-white border border-bone-300 rounded-xl">
                                <img src={waSession.qr} alt="QR WhatsApp" className="w-52 h-52 rounded-lg" />
                                <p className="text-[11px] text-slate-500 mt-2 text-center">
                                    Scan dari WhatsApp HP &rarr; Perangkat Tertaut (otomatis refresh tiap 3 detik)
                                </p>
                            </div>
                        )}

                        <div className="flex flex-wrap gap-2">
                            <button
                                type="button"
                                onClick={handleWAConnect}
                                className="px-3.5 py-2 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 text-xs font-bold cursor-pointer"
                            >
                                Tautkan QR
                            </button>
                            {isAdminOrAbove && (
                                <button
                                    type="button"
                                    onClick={handleWALogout}
                                    className="px-3.5 py-2 rounded-lg bg-bone-100 hover:bg-maroon-50 text-maroon-700 border border-bone-300 text-xs font-bold cursor-pointer"
                                >
                                    Putuskan Sesi
                                </button>
                            )}
                        </div>

                        <form onSubmit={submitPair} className="pt-3 border-t border-bone-300 space-y-2">
                            <label className="block text-xs font-semibold text-slate-600">
                                Atau tautkan lewat Kode Pairing 8 digit
                            </label>
                            <div className="flex gap-2">
                                <input
                                    type="text"
                                    value={pairForm.data.phone}
                                    onChange={(e) => pairForm.setData('phone', e.target.value)}
                                    placeholder="6281234567890"
                                    className="flex-1 px-3 py-2 text-xs font-mono bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                                />
                                <button
                                    type="submit"
                                    disabled={pairForm.processing}
                                    className="px-3.5 py-2 rounded-lg bg-slate-800 hover:bg-slate-900 text-white text-xs font-bold cursor-pointer"
                                >
                                    Minta Kode
                                </button>
                            </div>
                            {typeof flash.pairCode === 'string' && flash.pairCode && (
                                <div className="p-2.5 rounded-lg bg-amber-50 border border-amber-200 font-mono text-sm font-bold text-amber-900 flex items-center justify-between gap-2">
                                    <span>Kode Pairing: {flash.pairCode}</span>
                                    <button
                                        type="button"
                                        onClick={() =>
                                            void swalInfo(
                                                `Kode Pairing: ${flash.pairCode}`,
                                                'Buka WhatsApp HP → Perangkat Tertaut → Tautkan Perangkat → Tautkan dengan nomor telepon, lalu masukkan kode ini.',
                                            )
                                        }
                                        className="text-[11px] font-sans font-bold text-maroon-700 hover:underline cursor-pointer"
                                    >
                                        Panduan
                                    </button>
                                </div>
                            )}
                        </form>
                    </div>
                </section>

                {/* Panel Koneksi SRIKANDI */}
                <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                    <div className="px-5 py-4 border-b border-bone-300 flex items-center justify-between gap-2">
                        <div>
                            <div className="flex items-center gap-2">
                                <span className="text-[10px] font-extrabold uppercase px-2 py-0.5 rounded bg-maroon-50 text-maroon-700 border border-maroon-200">
                                    Tahap 2 &amp; 4
                                </span>
                                <h2 className="text-sm font-extrabold text-slate-900">Koneksi SRIKANDI</h2>
                            </div>
                            <p className="text-xs text-slate-500 mt-0.5">
                                Sambungkan sesi akun lewat Bookmarklet &amp; jalankan Baseline
                            </p>
                        </div>
                        <span
                            className={`px-2.5 py-0.5 rounded-full text-xs font-bold border ${
                                srkAktif
                                    ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                    : 'bg-amber-50 text-amber-800 border-amber-200'
                            }`}
                        >
                            {srkAktif ? 'Sudah Disetup ✓' : srkSetting?.srikandi_status || 'Belum Disetup'}
                            {srkSetting?.baseline_done ? ' · Baseline ✓' : ''}
                        </span>
                    </div>

                    <div className="p-5 space-y-4">
                        <ol className="text-xs text-slate-600 bg-bone-100 border border-bone-300 rounded-xl p-3.5 space-y-1 list-decimal list-inside">
                            <li>
                                Login ke <b>srikandi.arsip.go.id</b> (Captcha + MFA), lalu buka menu <b>Naskah Masuk</b>.
                            </li>
                            <li>Jalankan Bookmarklet atau Console Snippet (referensi SIPESAT: {sipesatPublicUrl}).</li>
                            <li>
                                Salin <b>Kode Sambung</b> (<code className="font-mono text-maroon-700">SLTSK1...</code>)
                                dan tempel di bawah.
                            </li>
                        </ol>

                        <div className="flex flex-wrap gap-2">
                            <a
                                href={liveState?.bookmarklet || '#'}
                                className="px-3 py-1.5 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 text-xs font-bold cursor-move"
                            >
                                Sambungkan SRIKANDI (Tarik ke Bookmark)
                            </a>
                            <button
                                type="button"
                                onClick={copySnippet}
                                className="px-3 py-1.5 rounded-lg bg-bone-100 hover:bg-bone-200 border border-bone-300 text-slate-700 text-xs font-bold cursor-pointer"
                            >
                                {copied ? 'Tersalin ✓' : 'Salin Snippet Console'}
                            </button>
                        </div>

                        <form onSubmit={submitSrikandi} className="space-y-3">
                            <textarea
                                rows={2}
                                required
                                value={srkForm.data.kode}
                                onChange={(e) => srkForm.setData('kode', e.target.value)}
                                placeholder="Tempel kode SLTSK1...."
                                className="w-full p-2.5 text-xs font-mono bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                            />
                            <div className="flex flex-wrap gap-2">
                                <button
                                    type="submit"
                                    disabled={srkForm.processing}
                                    className="px-3.5 py-2 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 text-xs font-bold cursor-pointer"
                                >
                                    Simpan &amp; Uji Koneksi
                                </button>
                                <button
                                    type="button"
                                    onClick={handleSrikandiCheck}
                                    className="px-3.5 py-2 rounded-lg bg-slate-800 hover:bg-slate-900 text-white text-xs font-bold cursor-pointer"
                                >
                                    {srkSetting?.baseline_done ? 'Cek Sekarang' : 'Jalankan Baseline (Cek Sekarang)'}
                                </button>
                                {isAdminOrAbove && (
                                    <button
                                        type="button"
                                        onClick={handleSrikandiDisconnect}
                                        className="px-3.5 py-2 rounded-lg bg-bone-100 hover:bg-maroon-50 text-maroon-700 border border-bone-300 text-xs font-bold cursor-pointer"
                                    >
                                        Putuskan Koneksi
                                    </button>
                                )}
                            </div>
                        </form>

                        {srkSetting?.srikandi_last_err && (
                            <p className="text-xs font-semibold text-maroon-700">Error: {srkSetting.srikandi_last_err}</p>
                        )}
                    </div>
                </section>
            </div>
        </PortalLayout>
    );
}
