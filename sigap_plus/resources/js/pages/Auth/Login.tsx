import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

export default function Login() {
    const { data, setData, post, processing, errors } = useForm({
        email: '',
        password: '',
        remember: true,
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        post('/login');
    }

    return (
        <>
            <Head title="Masuk — SIGAP+" />
            <div className="min-h-screen bg-bone-100 flex items-center justify-center p-4">
                <div className="w-full max-w-md bg-bone-50 rounded-2xl border border-bone-300 shadow-lg overflow-hidden">
                    <div className="bg-linear-to-r from-maroon-900 via-maroon-800 to-slate-900 px-6 py-7 text-bone-50">
                        <div className="flex items-center gap-2">
                            <span className="text-2xl font-extrabold tracking-tight">SIGAP+</span>
                            <span className="text-[11px] font-bold px-2 py-0.5 rounded bg-white/15 border border-white/25">
                                BRIDA Makassar
                            </span>
                        </div>
                        <p className="text-xs text-maroon-100 mt-1.5 leading-relaxed">
                            Portal Induk Layanan &amp; Integrasi Internal Instansi. Masuk dengan akun resmi Anda untuk mengelola modul SIPESAT dan layanan terkait.
                        </p>
                    </div>

                    <form onSubmit={submit} className="p-6 space-y-4">
                        <div className="space-y-1.5">
                            <label htmlFor="email" className="block text-xs font-bold text-slate-700">
                                Alamat Email
                            </label>
                            <input
                                id="email"
                                type="email"
                                required
                                autoFocus
                                value={data.email}
                                onChange={(e) => setData('email', e.target.value)}
                                placeholder="admin@jagoanlupa.xyz"
                                className="w-full px-3.5 py-2.5 text-sm bg-white border border-bone-300 rounded-xl focus:outline-none focus:border-maroon-700"
                            />
                            {errors.email && <p className="text-xs font-semibold text-maroon-700">{errors.email}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <label htmlFor="password" className="block text-xs font-bold text-slate-700">
                                Kata Sandi
                            </label>
                            <input
                                id="password"
                                type="password"
                                required
                                value={data.password}
                                onChange={(e) => setData('password', e.target.value)}
                                placeholder="••••••••"
                                className="w-full px-3.5 py-2.5 text-sm bg-white border border-bone-300 rounded-xl focus:outline-none focus:border-maroon-700"
                            />
                            {errors.password && <p className="text-xs font-semibold text-maroon-700">{errors.password}</p>}
                        </div>

                        <label className="flex items-center gap-2 text-xs text-slate-600 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={data.remember}
                                onChange={(e) => setData('remember', e.target.checked)}
                                className="w-4 h-4 accent-maroon-700"
                            />
                            <span>Tetap masuk di perangkat ini</span>
                        </label>

                        <button
                            type="submit"
                            disabled={processing}
                            className="w-full py-2.5 px-4 bg-maroon-700 hover:bg-maroon-800 disabled:opacity-60 text-bone-50 font-bold text-sm rounded-xl transition shadow-sm cursor-pointer"
                        >
                            {processing ? 'Memproses...' : 'Masuk ke Dashboard SIGAP+'}
                        </button>
                    </form>
                </div>
            </div>
        </>
    );
}
