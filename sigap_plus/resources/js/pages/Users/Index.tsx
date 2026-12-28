import { router, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';
import { swalClose, swalConfirm, swalLoading } from '../../lib/swal';
import type { AuthUser, SharedProps, UserRole } from '../../types/sigap';

interface Props {
    users: AuthUser[];
}

export default function UsersIndex({ users }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const actor = auth.user;
    const isSuperAdmin = actor?.role === 'super_admin';

    const [editingId, setEditingId] = useState<number | null>(null);
    const { data, setData, post, put, processing, errors, reset } = useForm({
        name: '',
        email: '',
        password: '',
        role: 'operator' as UserRole,
        is_active: true,
    });

    function startEdit(u: AuthUser) {
        setEditingId(u.id);
        setData({
            name: u.name,
            email: u.email,
            password: '',
            role: u.role,
            is_active: u.is_active,
        });
    }

    function cancelEdit() {
        setEditingId(null);
        reset();
        setData({ name: '', email: '', password: '', role: 'operator', is_active: true });
    }

    async function submit(e: FormEvent) {
        e.preventDefault();
        const ok = await swalConfirm({
            title: editingId ? 'Simpan Perubahan Akun?' : 'Buat Akun Pengguna Baru?',
            text: editingId
                ? `Perubahan pada akun "${data.name}" (${data.email}) dengan role ${data.role} akan disimpan.`
                : `Akun baru "${data.name}" (${data.email}) akan dibuat dengan role ${data.role}.`,
            confirmText: editingId ? 'Ya, Simpan' : 'Ya, Buat Akun',
        });
        if (!ok) return;

        swalLoading(editingId ? 'Menyimpan akun...' : 'Membuat akun baru...');
        if (editingId) {
            put(`/users/${editingId}`, {
                preserveScroll: true,
                onSuccess: () => cancelEdit(),
                onFinish: () => swalClose(),
            });
        } else {
            post('/users', {
                preserveScroll: true,
                onSuccess: () => cancelEdit(),
                onFinish: () => swalClose(),
            });
        }
    }

    async function remove(u: AuthUser) {
        const ok = await swalConfirm({
            title: 'Hapus Akun Pengguna?',
            text: `Akun "${u.name}" (${u.email}) akan dihapus permanen dan tidak bisa lagi login ke SIGAP+.`,
            confirmText: 'Ya, Hapus Akun',
            danger: true,
        });
        if (!ok) return;
        swalLoading('Menghapus akun...');
        router.delete(`/users/${u.id}`, {
            preserveScroll: true,
            onFinish: () => swalClose(),
        });
    }

    return (
        <PortalLayout title="Manajemen Akun & Role">
            <section className="bg-bone-50 rounded-2xl border border-bone-300 p-5 sm:p-6 shadow-xs space-y-4">
                <div>
                    <h2 className="text-sm font-extrabold text-slate-900">
                        {editingId ? 'Ubah Akun Pengguna' : 'Tambah Akun SIGAP+'}
                    </h2>
                    <p className="text-xs text-slate-500">
                        {isSuperAdmin
                            ? 'Super Admin dapat mengelola seluruh akun (super_admin, admin, operator).'
                            : 'Admin dapat membuat dan mengelola akun Operator.'}
                    </p>
                </div>

                <form onSubmit={submit} className="grid sm:grid-cols-12 gap-3 text-xs">
                    <div className="sm:col-span-3 space-y-1">
                        <label className="block font-bold text-slate-700">Nama Lengkap *</label>
                        <input
                            type="text"
                            required
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        />
                        {errors.name && <p className="text-maroon-700 font-semibold">{errors.name}</p>}
                    </div>
                    <div className="sm:col-span-3 space-y-1">
                        <label className="block font-bold text-slate-700">Email *</label>
                        <input
                            type="email"
                            required
                            disabled={!!editingId}
                            value={data.email}
                            onChange={(e) => setData('email', e.target.value)}
                            className="w-full px-3 py-2 bg-white disabled:bg-bone-200 border border-bone-300 rounded-lg"
                        />
                        {errors.email && <p className="text-maroon-700 font-semibold">{errors.email}</p>}
                    </div>
                    <div className="sm:col-span-3 space-y-1">
                        <label className="block font-bold text-slate-700">
                            {editingId ? 'Password Baru (kosong = tetap)' : 'Password (min. 8) *'}
                        </label>
                        <input
                            type="password"
                            required={!editingId}
                            value={data.password}
                            onChange={(e) => setData('password', e.target.value)}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        />
                        {errors.password && <p className="text-maroon-700 font-semibold">{errors.password}</p>}
                    </div>
                    <div className="sm:col-span-3 space-y-1">
                        <label className="block font-bold text-slate-700">Role</label>
                        <select
                            value={data.role}
                            onChange={(e) => setData('role', e.target.value as UserRole)}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        >
                            <option value="operator">Operator</option>
                            {isSuperAdmin && <option value="admin">Admin</option>}
                            {isSuperAdmin && <option value="super_admin">Super Admin</option>}
                        </select>
                    </div>
                    <div className="sm:col-span-12 flex items-center justify-between pt-1">
                        <label className="flex items-center gap-2 font-bold text-slate-700 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={data.is_active}
                                onChange={(e) => setData('is_active', e.target.checked)}
                                className="w-4 h-4 accent-maroon-700"
                            />
                            <span>Akun Aktif</span>
                        </label>
                        <div className="flex gap-2">
                            {editingId && (
                                <button
                                    type="button"
                                    onClick={cancelEdit}
                                    className="px-3.5 py-2 rounded-lg bg-white border border-bone-300 font-bold cursor-pointer"
                                >
                                    Batal
                                </button>
                            )}
                            <button
                                type="submit"
                                disabled={processing}
                                className="px-4 py-2 rounded-lg bg-maroon-700 hover:bg-maroon-800 text-bone-50 font-bold cursor-pointer"
                            >
                                {editingId ? 'Simpan Perubahan' : 'Buat Akun'}
                            </button>
                        </div>
                    </div>
                </form>
            </section>

            <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-xs">
                        <thead className="bg-bone-100 text-slate-500 border-b border-bone-300">
                            <tr>
                                <th className="px-4 py-3 font-bold">Nama</th>
                                <th className="px-4 py-3 font-bold">Email</th>
                                <th className="px-4 py-3 font-bold">Role</th>
                                <th className="px-4 py-3 font-bold">Status</th>
                                <th className="px-4 py-3 font-bold text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-bone-200 bg-white">
                            {users.map((u) => {
                                const canEdit = isSuperAdmin || u.role === 'operator';
                                const canDelete = u.id !== actor?.id && u.role !== 'super_admin' && canEdit;
                                return (
                                    <tr key={u.id} className="hover:bg-bone-50">
                                        <td className="px-4 py-3 font-bold text-slate-900">{u.name}</td>
                                        <td className="px-4 py-3 text-slate-600">{u.email}</td>
                                        <td className="px-4 py-3">
                                            <span className="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-maroon-50 text-maroon-700 border border-maroon-200">
                                                {u.role}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3">{u.is_active ? 'Aktif' : 'Nonaktif'}</td>
                                        <td className="px-4 py-3 text-right space-x-1.5">
                                            {canEdit && (
                                                <button
                                                    type="button"
                                                    onClick={() => startEdit(u)}
                                                    className="px-2.5 py-1 rounded-md bg-bone-100 hover:bg-bone-200 border border-bone-300 font-bold cursor-pointer"
                                                >
                                                    Edit
                                                </button>
                                            )}
                                            {canDelete && (
                                                <button
                                                    type="button"
                                                    onClick={() => remove(u)}
                                                    className="px-2.5 py-1 rounded-md bg-maroon-50 hover:bg-maroon-100 text-maroon-700 border border-maroon-200 font-bold cursor-pointer"
                                                >
                                                    Hapus
                                                </button>
                                            )}
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            </section>
        </PortalLayout>
    );
}
