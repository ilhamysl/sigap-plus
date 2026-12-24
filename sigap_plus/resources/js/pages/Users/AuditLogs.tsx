import PortalLayout from '../../layouts/PortalLayout';
import type { AuditLogRow } from '../../types/sigap';

interface Props {
    logs: AuditLogRow[];
}

export default function AuditLogs({ logs }: Props) {
    return (
        <PortalLayout title="Log Audit SIGAP+">
            <section className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                <div className="px-5 py-4 border-b border-bone-300">
                    <h2 className="text-sm font-extrabold text-slate-900">100 Aktivitas Audit Terakhir</h2>
                    <p className="text-xs text-slate-500">Rekaman login, perubahan pengaturan, koneksi, dan manajemen akun.</p>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-xs">
                        <thead className="bg-bone-100 text-slate-500 border-b border-bone-300">
                            <tr>
                                <th className="px-4 py-3 font-bold">Waktu</th>
                                <th className="px-4 py-3 font-bold">Pengguna</th>
                                <th className="px-4 py-3 font-bold">Modul / Aksi</th>
                                <th className="px-4 py-3 font-bold">Detail</th>
                                <th className="px-4 py-3 font-bold">IP</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-bone-200 bg-white">
                            {logs.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="px-4 py-8 text-center text-slate-400">
                                        Belum ada log audit.
                                    </td>
                                </tr>
                            ) : (
                                logs.map((l) => (
                                    <tr key={l.id} className="hover:bg-bone-50">
                                        <td className="px-4 py-2.5 font-mono text-slate-500 whitespace-nowrap">
                                            {new Date(l.created_at).toLocaleString('id-ID')}
                                        </td>
                                        <td className="px-4 py-2.5 font-bold text-slate-800">{l.user_name}</td>
                                        <td className="px-4 py-2.5 font-mono text-maroon-700">
                                            {l.module}.{l.action}
                                        </td>
                                        <td className="px-4 py-2.5 text-slate-700">{l.detail}</td>
                                        <td className="px-4 py-2.5 font-mono text-slate-500">{l.ip_address || '-'}</td>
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
