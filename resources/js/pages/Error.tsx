import { Head, Link } from '@inertiajs/react';

export default function ErrorPage({ status }: { status?: number }) {
    const code = status ?? 404;
    const title =
        code === 403
            ? 'Akses Ditolak'
            : code === 404
              ? 'Halaman Tidak Ditemukan'
              : 'Terjadi Kendala Sistem';

    return (
        <div className="flex min-h-screen items-center justify-center bg-[#F5F6F1] px-5">
            <Head title={`${code} ${title}`} />
            <div className="card-surface max-w-md p-8 text-center">
                <p className="font-mono text-4xl font-bold text-[#0E4D45]">{code}</p>
                <h1 className="mt-2 text-lg font-semibold text-[#112420]">{title}</h1>
                <p className="mt-2 text-xs text-slate-500">
                    Pastikan Anda mengakses mata kuliah atau halaman sesuai hak akses kelas Anda.
                </p>
                <Link
                    href="/dashboard"
                    className="mt-6 inline-flex rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                >
                    Kembali ke Dashboard
                </Link>
            </div>
        </div>
    );
}
