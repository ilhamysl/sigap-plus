import { useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import PortalLayout from '../../layouts/PortalLayout';
import type { SipesatState, WAGroup } from '../../types/sigap';

interface Props {
    sipesatState?: SipesatState | null;
    groups: WAGroup[];
    sipesatError?: string;
}

const TIME_OPTIONS: string[] = [];
for (let h = 0; h < 24; h++) {
    for (let m = 0; m < 60; m += 15) {
        TIME_OPTIONS.push(`${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`);
    }
}

export default function Settings({ sipesatState, groups: initialGroups, sipesatError }: Props) {
    const s = sipesatState?.setting;
    const [groups, setGroups] = useState<WAGroup[]>(initialGroups || []);
    const [groupQuery, setGroupQuery] = useState('');
    const [showPicker, setShowPicker] = useState(!s?.group_jid);
    const [loadingGroups, setLoadingGroups] = useState(false);

    const { data, setData, post, processing } = useForm({
        enabled: !!s?.enabled,
        poll_interval_min: s?.poll_interval_min || 5,
        quiet_hours_enabled: s?.quiet_hours_enabled ?? true,
        quiet_start: s?.quiet_start || '21:00',
        quiet_end: s?.quiet_end || '06:00',
        group_jid: s?.group_jid || '',
        personal_phone: s?.personal_phone || '',
        private_send_to_personal_enabled: s?.private_send_to_personal_enabled ?? true,
        private_send_to_employee_enabled: !!s?.private_send_to_employee_enabled,
        admin_phone: s?.admin_phone || '',
        sensitive_keywords: s?.sensitive_keywords || 'cuti,rahasia,pribadi,mutasi,teguran,pensiun',
        send_pdf_attachment: s?.send_pdf_attachment ?? true,
        kop_pesan: s?.kop_pesan || 'SURAT MASUK SRIKANDI',
    });

    async function refreshGroups() {
        setLoadingGroups(true);
        try {
            const res = await fetch('/sipesat/wa/groups?refresh=1');
            const j = (await res.json()) as { ok?: boolean; data?: WAGroup[] };
            if (j.ok && Array.isArray(j.data)) {
                setGroups(j.data);
                setShowPicker(true);
            }
        } finally {
            setLoadingGroups(false);
        }
    }

    function submit(e: FormEvent) {
        e.preventDefault();
        post('/sipesat/settings', { preserveScroll: true });
    }

    const selectedGroup = groups.find((g) => g.id === data.group_jid);
    const filteredGroups = groups.filter(
        (g) =>
            !groupQuery.trim() ||
            g.name.toLowerCase().includes(groupQuery.toLowerCase()) ||
            g.id.toLowerCase().includes(groupQuery.toLowerCase()),
    );

    return (
        <PortalLayout title="Pengaturan SIPESAT">
            {sipesatError && (
                <div className="p-4 rounded-xl bg-maroon-50 border border-maroon-200 text-xs font-semibold text-maroon-800">
                    Gagal memuat pengaturan dari engine SIPESAT: {sipesatError}
                </div>
            )}

            <form onSubmit={submit} className="bg-bone-50 rounded-2xl border border-bone-300 shadow-xs overflow-hidden">
                <div className="px-6 py-4 border-b border-bone-300 flex flex-wrap items-center justify-between gap-3">
                    <div>
                        <h2 className="text-sm font-extrabold text-slate-900">Pengaturan Routing, Filter &amp; Jadwal</h2>
                        <p className="text-xs text-slate-500">
                            Semua perubahan disimpan langsung ke engine gosrikandi_app melalui jaringan internal.
                        </p>
                    </div>
                    <button
                        type="submit"
                        disabled={processing}
                        className="px-4 py-2 rounded-lg bg-maroon-700 hover:bg-maroon-800 disabled:opacity-60 text-bone-50 text-xs font-bold cursor-pointer"
                    >
                        {processing ? 'Menyimpan...' : 'Simpan Pengaturan'}
                    </button>
                </div>

                <div className="p-6 grid md:grid-cols-2 gap-5 text-xs">
                    <div className="md:col-span-2 grid sm:grid-cols-2 gap-3">
                        <label className="flex items-center gap-2.5 bg-bone-100 border border-bone-300 rounded-xl p-3.5 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={data.enabled}
                                onChange={(e) => setData('enabled', e.target.checked)}
                                className="w-4 h-4 accent-maroon-700"
                            />
                            <div>
                                <div className="font-bold text-slate-900">Aktifkan Polling Otomatis</div>
                                <div className="text-[11px] text-slate-500">Periksa surat masuk SRIKANDI secara berkala</div>
                            </div>
                        </label>
                        <label className="flex items-center gap-2.5 bg-bone-100 border border-bone-300 rounded-xl p-3.5 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={data.send_pdf_attachment}
                                onChange={(e) => setData('send_pdf_attachment', e.target.checked)}
                                className="w-4 h-4 accent-maroon-700"
                            />
                            <div>
                                <div className="font-bold text-slate-900">Lampirkan File PDF</div>
                                <div className="text-[11px] text-slate-500">Kirim 1 bubble chat (PDF + caption lengkap)</div>
                            </div>
                        </label>
                    </div>

                    {/* Grup WA Searchable */}
                    <div className="space-y-2">
                        <div className="flex items-center justify-between">
                            <label className="font-bold text-slate-700">Grup WA Tujuan (Jalur Umum)</label>
                            <button
                                type="button"
                                onClick={refreshGroups}
                                disabled={loadingGroups}
                                className="text-[11px] font-bold text-maroon-700 hover:underline cursor-pointer"
                            >
                                {loadingGroups ? 'Memuat...' : 'Refresh Grup'}
                            </button>
                        </div>

                        {data.group_jid && !showPicker ? (
                            <div className="flex items-center justify-between gap-2 bg-maroon-50 border border-maroon-200 rounded-lg px-3 py-2">
                                <div className="min-w-0">
                                    <div className="font-bold text-maroon-900 truncate">
                                        {selectedGroup?.name || 'Grup WhatsApp Terpilih'}
                                    </div>
                                    <div className="text-[11px] font-mono text-maroon-700 truncate">{data.group_jid}</div>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => setShowPicker(true)}
                                    className="px-2.5 py-1 bg-white border border-maroon-200 text-maroon-700 rounded-md font-bold cursor-pointer"
                                >
                                    Ganti
                                </button>
                            </div>
                        ) : (
                            <div className="space-y-2">
                                <div className="flex gap-2">
                                    <input
                                        type="text"
                                        value={groupQuery}
                                        onChange={(e) => setGroupQuery(e.target.value)}
                                        placeholder="Cari nama grup WA..."
                                        className="flex-1 px-3 py-2 bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                                    />
                                    <button
                                        type="button"
                                        onClick={() => setShowPicker(true)}
                                        className="px-3 py-2 bg-maroon-700 text-bone-50 font-bold rounded-lg cursor-pointer"
                                    >
                                        Cari
                                    </button>
                                </div>
                                {groups.length > 0 && (
                                    <div className="max-h-40 overflow-y-auto bg-white border border-bone-300 rounded-lg divide-y divide-bone-200">
                                        {filteredGroups.map((g) => (
                                            <button
                                                key={g.id}
                                                type="button"
                                                onClick={() => {
                                                    setData('group_jid', g.id);
                                                    setShowPicker(false);
                                                }}
                                                className="w-full text-left px-3 py-2 hover:bg-bone-100 flex items-center justify-between gap-2 cursor-pointer"
                                            >
                                                <span className="truncate font-medium text-slate-800">{g.name}</span>
                                                <span className="text-[10px] text-slate-400 shrink-0">
                                                    {g.members} anggota
                                                </span>
                                            </button>
                                        ))}
                                    </div>
                                )}
                            </div>
                        )}
                        <input
                            type="text"
                            value={data.group_jid}
                            onChange={(e) => setData('group_jid', e.target.value)}
                            placeholder="Atau isi JID manual (120363...@g.us)"
                            className="w-full px-3 py-2 font-mono bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                        />
                    </div>

                    {/* Opsi Surat Privat Independen */}
                    <div className="space-y-3">
                        <div className="bg-bone-100 border border-bone-300 rounded-xl p-3.5 space-y-2.5">
                            <label className="flex items-start gap-2 cursor-pointer">
                                <input
                                    type="checkbox"
                                    checked={data.private_send_to_personal_enabled}
                                    onChange={(e) => setData('private_send_to_personal_enabled', e.target.checked)}
                                    className="w-4 h-4 mt-0.5 accent-maroon-700 shrink-0"
                                />
                                <span className="font-bold text-slate-800">
                                    Aktifkan pengiriman surat privat ke Nomor WA Personal tetap
                                </span>
                            </label>
                            <input
                                type="text"
                                value={data.personal_phone}
                                onChange={(e) => setData('personal_phone', e.target.value)}
                                placeholder="6281234567890"
                                className="w-full px-3 py-2 font-mono bg-white border border-bone-300 rounded-lg focus:outline-none focus:border-maroon-700"
                            />
                            <label className="flex items-start gap-2 pt-2 border-t border-bone-300 cursor-pointer">
                                <input
                                    type="checkbox"
                                    checked={data.private_send_to_employee_enabled}
                                    onChange={(e) => setData('private_send_to_employee_enabled', e.target.checked)}
                                    className="w-4 h-4 mt-0.5 accent-maroon-700 shrink-0"
                                />
                                <span className="font-bold text-slate-800">
                                    Aktifkan pengiriman surat privat ke Karyawan yang bersangkutan (DB Karyawan)
                                </span>
                            </label>
                        </div>

                        <div className="space-y-1">
                            <label className="block font-bold text-slate-700">Nomor WA Admin (Alert Sesi Habis)</label>
                            <input
                                type="text"
                                value={data.admin_phone}
                                onChange={(e) => setData('admin_phone', e.target.value)}
                                placeholder="6281234567890"
                                className="w-full px-3 py-2 font-mono bg-white border border-bone-300 rounded-lg"
                            />
                        </div>
                    </div>

                    <div className="space-y-1">
                        <label className="block font-bold text-slate-700">Keyword Sensitif / Rahasia (pisah koma)</label>
                        <input
                            type="text"
                            value={data.sensitive_keywords}
                            onChange={(e) => setData('sensitive_keywords', e.target.value)}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        />
                    </div>

                    <div className="space-y-1">
                        <label className="block font-bold text-slate-700">Kop Pesan WhatsApp</label>
                        <input
                            type="text"
                            value={data.kop_pesan}
                            onChange={(e) => setData('kop_pesan', e.target.value)}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        />
                    </div>

                    <div className="space-y-1">
                        <label className="block font-bold text-slate-700">Interval Polling (menit)</label>
                        <input
                            type="number"
                            min={1}
                            max={120}
                            value={data.poll_interval_min}
                            onChange={(e) => setData('poll_interval_min', parseInt(e.target.value, 10) || 5)}
                            className="w-full px-3 py-2 bg-white border border-bone-300 rounded-lg"
                        />
                    </div>

                    <div className="space-y-1">
                        <label className="block font-bold text-slate-700">Jam Tenang (Format 24 Jam)</label>
                        <div className="flex items-center gap-2 bg-white border border-bone-300 rounded-lg px-3 py-1.5">
                            <input
                                type="checkbox"
                                checked={data.quiet_hours_enabled}
                                onChange={(e) => setData('quiet_hours_enabled', e.target.checked)}
                                className="w-4 h-4 accent-maroon-700"
                            />
                            <select
                                value={data.quiet_start}
                                onChange={(e) => setData('quiet_start', e.target.value)}
                                className="flex-1 px-2 py-1 font-mono bg-bone-50 border border-bone-300 rounded"
                            >
                                {TIME_OPTIONS.map((t) => (
                                    <option key={t} value={t}>
                                        {t}
                                    </option>
                                ))}
                            </select>
                            <span className="text-slate-400">s.d.</span>
                            <select
                                value={data.quiet_end}
                                onChange={(e) => setData('quiet_end', e.target.value)}
                                className="flex-1 px-2 py-1 font-mono bg-bone-50 border border-bone-300 rounded"
                            >
                                {TIME_OPTIONS.map((t) => (
                                    <option key={t} value={t}>
                                        {t}
                                    </option>
                                ))}
                            </select>
                        </div>
                    </div>
                </div>
            </form>
        </PortalLayout>
    );
}
