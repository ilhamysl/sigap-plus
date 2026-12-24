import { router, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useEffect, useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';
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
    const srkSetting = liveState?.setting;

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

    function submitPair(e: FormEvent) {
        e.preventDefault();
        pairForm.post('/sipesat/wa/pair', { preserveScroll: true });
    }

    function submitSrikandi(e: FormEvent) {
        e.preventDefault();
        srkForm.post('/sipesat/srikandi/connect', {
            preserveScroll: true,
            onSuccess: () => srkForm.reset(),
        });
    }

    function copySnippet() {
        if (!liveState?.snippet) return;
        void navigator.clipboard.writeText(liveState.snippet).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 2500);
        });
    }

    return (
        <PortalLayout title="Koneksi WhatsApp & SRIKANDI">
            {sipesatError && (
                <div className="p-4 rounded-xl bg-maroon-50 border border-maroon-200 text-xs font-semibold text-maroon-800">
                    Gagal menghubungi engine SIPESAT: {sipesatError}
                </div>
            )}

            <div className="grid md:grid-cols-2 gap-6">
                {/* Panel WhatsApp Gateway */}
                <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                    <div className="px-5 py-4 border-b border-bone-300 flex items-center justify-between">
                        <div>
                            <h2 className="text-sm font-extrabold text-slate-900">WhatsApp Gateway</h2>
                            <p className="text-xs text-slate-500">Scan QR atau kode pairing perangkat pengirim</p>
                        </div>
                        <span className="px-2.5 py-0.5 rounded-full text-xs font-bold uppercase bg-bone-200 text-slate-700 border border-bone-300">
                            {waState}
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
                                onClick={() => router.post('/sipesat/wa/connect', {}, { preserveScroll: true })}
                                className="px-3.5 py-2 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 text-xs font-bold cursor-pointer"
                            >
                                Tautkan QR
                            </button>
                            {isAdminOrAbove && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        if (confirm('Putuskan sesi WhatsApp Gateway?')) {
                                            router.post('/sipesat/wa/logout', {}, { preserveScroll: true });
                                        }
                                    }}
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
                                <div className="p-2.5 rounded-lg bg-amber-50 border border-amber-200 font-mono text-sm font-bold text-amber-900">
                                    Kode Pairing: {flash.pairCode}
                                </div>
                            )}
                        </form>
                    </div>
                </section>

                {/* Panel Koneksi SRIKANDI */}
                <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                    <div className="px-5 py-4 border-b border-bone-300 flex items-center justify-between">
                        <div>
                            <h2 className="text-sm font-extrabold text-slate-900">Koneksi SRIKANDI</h2>
                            <p className="text-xs text-slate-500">Sambungkan sesi akun lewat Bookmarklet</p>
                        </div>
                        <span className="px-2.5 py-0.5 rounded-full text-xs font-bold uppercase bg-bone-200 text-slate-700 border border-bone-300">
                            {srkSetting?.srikandi_status || 'mati'}
                            {srkSetting?.baseline_done ? ' · baseline ✓' : ''}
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
                                    onClick={() => router.post('/sipesat/srikandi/check', {}, { preserveScroll: true })}
                                    className="px-3.5 py-2 rounded-lg bg-slate-800 hover:bg-slate-900 text-white text-xs font-bold cursor-pointer"
                                >
                                    Cek Sekarang
                                </button>
                                {isAdminOrAbove && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            if (confirm('Putuskan koneksi SRIKANDI? Polling otomatis akan dimatikan.')) {
                                                router.post('/sipesat/srikandi/disconnect', {}, { preserveScroll: true });
                                            }
                                        }}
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
