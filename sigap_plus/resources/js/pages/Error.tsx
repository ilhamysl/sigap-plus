import { Head, Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const title =
        error.status === 403
            ? 'Akses Ditolak'
            : error.status === 404
              ? 'Halaman Tidak Ditemukan'
              : 'Terjadi Kesalahan';

    return (
        <>
            <Head title={`${error.status} · ${title}`} />
            <div className="flex min-h-screen items-center justify-center bg-bone-50 px-6 text-slate-900">
                <main className="w-full max-w-md rounded-2xl border border-bone-300 bg-bone-100 p-8 text-center shadow-sm">
                    <div className="mx-auto inline-flex h-14 w-14 items-center justify-center rounded-2xl bg-maroon-50 text-xl font-bold text-maroon-700">
                        {error.status}
                    </div>
                    <h1 className="mt-4 text-xl font-bold text-slate-900">{title}</h1>
                    <p className="mt-2 text-sm text-slate-600">
                        {error.message || 'Anda tidak memiliki izin atau halaman tidak tersedia.'}
                    </p>
                    <div className="mt-6 flex items-center justify-center gap-3">
                        <Link
                            href="/dashboard"
                            className="inline-flex items-center rounded-xl bg-maroon-700 px-4 py-2.5 text-sm font-semibold text-white transition hover:bg-maroon-800"
                        >
                            Kembali ke Dashboard
                        </Link>
                    </div>
                </main>
            </div>
        </>
    );
}
