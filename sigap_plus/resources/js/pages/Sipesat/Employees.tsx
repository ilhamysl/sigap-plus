import { router, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';
import { swalClose, swalConfirm, swalLoading } from '../../lib/swal';
import type { SipesatEmployee } from '../../types/sigap';

interface Props {
    employees: SipesatEmployee[];
    sipesatError?: string;
}

export default function Employees({ employees, sipesatError }: Props) {
    const [editingId, setEditingId] = useState<number | null>(null);
    const { data, setData, post, put, processing, errors, reset } = useForm({
        name: '',
        aliases: '',
        wa_number: '',
        is_active: true,
    });

    function startEdit(emp: SipesatEmployee) {
        setEditingId(emp.id);
        setData({
            name: emp.name,
            aliases: emp.aliases || '',
            wa_number: emp.wa_number,
            is_active: emp.is_active,
        });
    }

    function cancelEdit() {
        setEditingId(null);
        reset();
        setData('is_active', true);
    }

    async function submit(e: FormEvent) {
        e.preventDefault();
        const ok = await swalConfirm({
            title: editingId ? 'Simpan Perubahan Data Pegawai?' : 'Tambahkan Pegawai Baru?',
            text: editingId
                ? `Data pegawai "${data.name}" (${data.wa_number}) akan diperbarui pada engine SIPESAT.`
                : `Pegawai "${data.name}" (${data.wa_number}) akan ditambahkan ke direktori pengiriman pesan privat.`,
            confirmText: editingId ? 'Ya, Simpan' : 'Ya, Tambahkan',
        });
        if (!ok) return;

        swalLoading(editingId ? 'Menyimpan perubahan...' : 'Menambahkan pegawai...');
        if (editingId) {
            put(`/sipesat/employees/${editingId}`, {
                preserveScroll: true,
                onSuccess: () => cancelEdit(),
                onFinish: () => swalClose(),
            });
        } else {
            post('/sipesat/employees', {
                preserveScroll: true,
                onSuccess: () => cancelEdit(),
                onFinish: () => swalClose(),
            });
        }
    }

    async function remove(emp: SipesatEmployee) {
        const ok = await swalConfirm({
            title: 'Hapus Pegawai dari Direktori?',
            text: `Pegawai "${emp.name}" (${emp.wa_number}) tidak lagi menerima notifikasi surat privat otomatis.`,
            confirmText: 'Ya, Hapus',
            danger: true,
        });
        if (!ok) return;
        swalLoading('Menghapus data pegawai...');
        router.delete(`/sipesat/employees/${emp.id}`, {
            preserveScroll: true,
            onFinish: () => swalClose(),
        });
    }

    return (
        <PortalLayout title="Direktori Pegawai (Pesan Privat) — SIPESAT">
            {sipesatError && (
                <div className="p-4 rounded-xl bg-maroon-50 border border-maroon-200 text-xs font-semibold text-maroon-800">
                    Gagal memuat direktori dari engine SIPESAT: {sipesatError}
                </div>
            )}

            <div className="p-4 rounded-xl bg-bone-50 border border-bone-300 text-xs text-slate-700 leading-relaxed">
                <b className="text-maroon-700">Cara Kerja Direktori Pegawai:</b> Saat surat masuk terdeteksi bersifat{' '}
                <b>Rahasia/Privat</b> (sesuai keyword sensitif), engine SIPESAT mencocokkan <b>Nama</b> atau{' '}
                <b>Alias/NIP</b> pegawai aktif pada perihal &amp; isi PDF, lalu mengirim surat langsung ke WA pegawai
                bersangkutan. Pastikan opsi <i>"Kirim surat privat ke Karyawan (DB Karyawan)"</i> sudah diaktifkan di
                menu Pengaturan SIPESAT.
            </div>

            <section className="bg-bone-50 rounded-2xl border border-bone-300 p-5 sm:p-6 shadow-xs space-y-4">
                <div>
                    <h2 className="text-sm font-extrabold text-slate-900">
                        {editingId ? 'Ubah Data Pegawai' : 'Tambah Pegawai Baru'}
                    </h2>
                    <p className="text-xs text-slate-500">
                        Nomor WA otomatis dinormalisasi (contoh: 0812-3456-7890 &rarr; 6281234567890).
                    </p>
                </div>

                <form onSubmit={submit} className="grid sm:grid-cols-12 gap-3 text-xs">
                    <div className="sm:col-span-4 space-y-1">
                        <label className="block font-bold text-slate-700">Nama Pegawai *</label>
                        <input
                            type="text"
                            required
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                            placeholder="Contoh: Aswar"
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                        />
                        {errors.name && <p className="text-maroon-700 font-semibold">{errors.name}</p>}
                    </div>
                    <div className="sm:col-span-4 space-y-1">
                        <label className="block font-bold text-slate-700">Alias / NIP (opsional, pisah koma)</label>
                        <input
                            type="text"
                            value={data.aliases}
                            onChange={(e) => setData('aliases', e.target.value)}
                            placeholder="ASWAR ST, 198008232011011006"
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                        />
                    </div>
                    <div className="sm:col-span-4 space-y-1">
                        <label className="block font-bold text-slate-700">Nomor WhatsApp *</label>
                        <input
                            type="text"
                            required
                            value={data.wa_number}
                            onChange={(e) => setData('wa_number', e.target.value)}
                            placeholder="081234567890 / 62812..."
                            className="w-full px-3 py-2 font-mono bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                        />
                        {errors.wa_number && <p className="text-maroon-700 font-semibold">{errors.wa_number}</p>}
                    </div>

                    <div className="sm:col-span-12 flex flex-wrap items-center justify-between gap-3 pt-1">
                        <label className="flex items-center gap-2 font-bold text-slate-700 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={data.is_active}
                                onChange={(e) => setData('is_active', e.target.checked)}
                                className="w-4 h-4 accent-maroon-700"
                            />
                            <span>Status Aktif</span>
                        </label>
                        <div className="flex gap-2">
                            {editingId && (
                                <button
                                    type="button"
                                    onClick={cancelEdit}
                                    className="px-3.5 py-2 rounded-lg bg-white border border-bone-300 text-slate-700 font-bold cursor-pointer"
                                >
                                    Batal
                                </button>
                            )}
                            <button
                                type="submit"
                                disabled={processing}
                                className="px-4 py-2 rounded-lg bg-maroon-700 hover:bg-maroon-800 disabled:opacity-60 text-bone-50 font-bold cursor-pointer"
                            >
                                {editingId ? 'Simpan Perubahan' : 'Tambah Pegawai'}
                            </button>
                        </div>
                    </div>
                </form>
            </section>

            <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                <div className="px-5 py-3.5 border-b border-bone-300 flex items-center justify-between">
                    <h3 className="text-sm font-extrabold text-slate-900">Daftar Pegawai Terdaftar</h3>
                    <span className="text-xs font-bold px-2.5 py-0.5 rounded-full bg-bone-200 text-slate-700 border border-bone-300">
                        {employees.length} pegawai
                    </span>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-xs">
                        <thead className="bg-bone-100 text-slate-500 border-b border-bone-300">
                            <tr>
                                <th className="px-4 py-3 font-bold">Nama</th>
                                <th className="px-4 py-3 font-bold">Alias / NIP</th>
                                <th className="px-4 py-3 font-bold">Nomor WA</th>
                                <th className="px-4 py-3 font-bold">Status</th>
                                <th className="px-4 py-3 font-bold text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-bone-200 bg-white">
                            {employees.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="px-4 py-8 text-center text-slate-400">
                                        Belum ada data pegawai di direktori SIPESAT.
                                    </td>
                                </tr>
                            ) : (
                                employees.map((emp) => (
                                    <tr key={emp.id} className="hover:bg-bone-50">
                                        <td className="px-4 py-3 font-bold text-slate-900">{emp.name}</td>
                                        <td className="px-4 py-3 text-slate-600">{emp.aliases || '-'}</td>
                                        <td className="px-4 py-3 font-mono text-slate-800">{emp.wa_number}</td>
                                        <td className="px-4 py-3">
                                            <span
                                                className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                                                    emp.is_active
                                                        ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                                                        : 'bg-bone-200 text-slate-600 border-bone-300'
                                                }`}
                                            >
                                                {emp.is_active ? 'Aktif' : 'Nonaktif'}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap space-x-1.5">
                                            <button
                                                type="button"
                                                onClick={() => startEdit(emp)}
                                                className="px-2.5 py-1 rounded-md bg-bone-100 hover:bg-bone-200 border border-bone-300 font-bold text-slate-700 cursor-pointer"
                                            >
                                                Edit
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => remove(emp)}
                                                className="px-2.5 py-1 rounded-md bg-maroon-50 hover:bg-maroon-100 border border-maroon-200 font-bold text-maroon-700 cursor-pointer"
                                            >
                                                Hapus
                                            </button>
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
