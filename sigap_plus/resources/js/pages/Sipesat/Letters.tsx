import { router } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';
import type { ProcessedLetter } from '../../types/sigap';

interface Props {
    letters: ProcessedLetter[];
    pagination: {
        page: number;
        perPage: number;
        total: number;
        totalPages: number;
    };
    filters: {
        search: string;
        route: string;
        status: string;
        sifat: string;
    };
    dbError?: string;
}

export default function Letters({ letters, pagination, filters, dbError }: Props) {
    const [search, setSearch] = useState(filters.search || '');
    const [route, setRoute] = useState(filters.route || 'all');
    const [status, setStatus] = useState(filters.status || 'all');
    const [sifat, setSifat] = useState(filters.sifat || 'all');

    function applyFilter(page = 1, next?: Partial<typeof filters>) {
        router.get(
            '/sipesat/letters',
            {
                search: next?.search ?? search,
                route: next?.route ?? route,
                status: next?.status ?? status,
                sifat: next?.sifat ?? sifat,
                page,
            },
            { preserveState: true, replace: true },
        );
    }

    function onSubmit(e: FormEvent) {
        e.preventDefault();
        applyFilter(1);
    }

    return (
        <PortalLayout title="Riwayat Surat Masuk — SIPESAT">
            {dbError && (
                <div className="p-4 rounded-xl bg-maroon-50 border border-maroon-200 text-xs font-semibold text-maroon-800">
                    Gagal membaca tabel processed_letters: {dbError}
                </div>
            )}

            <section className="bg-bone-50 rounded-2xl border border-bone-300 p-5 shadow-xs">
                <form onSubmit={onSubmit} className="grid sm:grid-cols-12 gap-3 text-xs">
                    <div className="sm:col-span-5">
                        <label className="block font-bold text-slate-600 mb-1">Cari Nomor / Perihal / Instansi</label>
                        <input
                            type="text"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder="Ketik kata kunci..."
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                        />
                    </div>
                    <div className="sm:col-span-2">
                        <label className="block font-bold text-slate-600 mb-1">Jalur</label>
                        <select
                            value={route}
                            onChange={(e) => {
                                setRoute(e.target.value);
                                applyFilter(1, { route: e.target.value });
                            }}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        >
                            <option value="all">Semua</option>
                            <option value="group">Grup (Umum)</option>
                            <option value="personal">Privat (Rahasia)</option>
                            <option value="baseline">Baseline</option>
                        </select>
                    </div>
                    <div className="sm:col-span-2">
                        <label className="block font-bold text-slate-600 mb-1">Status</label>
                        <select
                            value={status}
                            onChange={(e) => {
                                setStatus(e.target.value);
                                applyFilter(1, { status: e.target.value });
                            }}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        >
                            <option value="all">Semua</option>
                            <option value="sent">Terkirim</option>
                            <option value="skipped">Dilewati</option>
                            <option value="failed">Gagal</option>
                            <option value="baseline">Baseline</option>
                        </select>
                    </div>
                    <div className="sm:col-span-2">
                        <label className="block font-bold text-slate-600 mb-1">Sifat</label>
                        <select
                            value={sifat}
                            onChange={(e) => {
                                setSifat(e.target.value);
                                applyFilter(1, { sifat: e.target.value });
                            }}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        >
                            <option value="all">Semua</option>
                            <option value="Biasa">Biasa</option>
                            <option value="Rahasia">Rahasia</option>
                            <option value="Terbatas">Terbatas</option>
                        </select>
                    </div>
                    <div className="sm:col-span-1 flex items-end">
                        <button
                            type="submit"
                            className="w-full py-2 bg-maroon-700 hover:bg-maroon-800 text-bone-50 font-bold rounded-lg transition cursor-pointer"
                        >
                            Cari
                        </button>
                    </div>
                </form>
            </section>

            <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                <div className="px-5 py-3.5 border-b border-bone-300 flex items-center justify-between text-xs text-slate-600">
                    <span>
                        Menampilkan <b>{letters.length}</b> dari <b>{pagination.total}</b> surat
                    </span>
                    <span>
                        Halaman <b>{pagination.page}</b> / {pagination.totalPages}
                    </span>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-xs">
                        <thead className="bg-bone-100 text-slate-500 border-b border-bone-300">
                            <tr>
                                <th className="px-4 py-3 font-bold">Nomor Surat</th>
                                <th className="px-4 py-3 font-bold">Perihal &amp; Pengirim</th>
                                <th className="px-4 py-3 font-bold">Sifat</th>
                                <th className="px-4 py-3 font-bold">Jalur &amp; Tujuan</th>
                                <th className="px-4 py-3 font-bold">Status</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-bone-200 bg-white">
                            {letters.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="px-4 py-8 text-center text-slate-400">
                                        Tidak ada surat yang cocok dengan filter.
                                    </td>
                                </tr>
                            ) : (
                                letters.map((l) => (
                                    <tr key={l.id} className="hover:bg-bone-50">
                                        <td className="px-4 py-3 font-mono font-semibold text-slate-900 whitespace-nowrap">
                                            {l.nomor_surat || l.srikandi_id}
                                        </td>
                                        <td className="px-4 py-3 max-w-md">
                                            <div className="font-semibold text-slate-800">{l.perihal || '-'}</div>
                                            <div className="text-[11px] text-slate-500">{l.instansi || l.pengirim || '-'}</div>
                                        </td>
                                        <td className="px-4 py-3 text-slate-600">{l.sifat || 'Biasa'}</td>
                                        <td className="px-4 py-3">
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
                                            {l.targets && (
                                                <div className="text-[10px] font-mono text-slate-500 mt-1 truncate max-w-[180px]">
                                                    {l.targets}
                                                </div>
                                            )}
                                        </td>
                                        <td className="px-4 py-3">
                                            <span className="font-bold uppercase text-[11px] text-slate-700">{l.status}</span>
                                            {l.error_msg && (
                                                <div className="text-[10px] text-maroon-700 mt-0.5 max-w-[200px] truncate">
                                                    {l.error_msg}
                                                </div>
                                            )}
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
                {pagination.totalPages > 1 && (
                    <div className="px-5 py-3.5 border-t border-bone-300 bg-bone-100 flex items-center justify-between text-xs">
                        <button
                            type="button"
                            disabled={pagination.page <= 1}
                            onClick={() => applyFilter(pagination.page - 1)}
                            className="px-3 py-1.5 rounded-lg bg-white border border-bone-300 font-semibold disabled:opacity-50 cursor-pointer"
                        >
                            &larr; Sebelumnya
                        </button>
                        <button
                            type="button"
                            disabled={pagination.page >= pagination.totalPages}
                            onClick={() => applyFilter(pagination.page + 1)}
                            className="px-3 py-1.5 rounded-lg bg-white border border-bone-300 font-semibold disabled:opacity-50 cursor-pointer"
                        >
                            Berikutnya &rarr;
                        </button>
                    </div>
                )}
            </section>
        </PortalLayout>
    );
}
