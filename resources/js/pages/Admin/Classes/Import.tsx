import { Link, router, usePage } from '@inertiajs/react';
import { ArrowLeft, Download, FileSpreadsheet, Upload } from 'lucide-react';
import { type FormEvent, useMemo, useState } from 'react';

import { AppLayout } from '../../../layouts/AppLayout';
import { type Classroom, formatDateTimeID, type SharedPageProps } from '../../../types/app';

interface ImportLogRow {
    id: number;
    filename: string;
    total_rows: number;
    created_count: number;
    updated_count: number;
    failed_count: number;
    created_at: string;
}

interface PreviewRow {
    line: number;
    nim: string;
    name: string;
    error?: string;
}

function parsePreviewCSV(text: string): PreviewRow[] {
    const lines = text
        .replace(/^\uFEFF/, '')
        .split(/\r?\n/)
        .map((l) => l.trim())
        .filter(Boolean);
    if (lines.length === 0) return [];
    const sep = (lines[0].match(/;/g)?.length ?? 0) > (lines[0].match(/,/g)?.length ?? 0) ? ';' : ',';
    const out: PreviewRow[] = [];
    let nimIdx = 0;
    let nameIdx = 1;
    let start = 0;

    const firstCols = lines[0].split(sep).map((c) => c.trim().toLowerCase());
    if (firstCols.includes('nim') || firstCols.includes('nama') || firstCols.includes('name')) {
        const ni = firstCols.findIndex((c) => ['nim', 'npm', 'username'].includes(c));
        const na = firstCols.findIndex((c) => ['nama', 'name', 'nama_lengkap'].includes(c));
        if (ni >= 0 && na >= 0) {
            nimIdx = ni;
            nameIdx = na;
            start = 1;
        }
    }

    for (let i = start; i < lines.length; i++) {
        const cols = lines[i].split(sep).map((c) => c.trim().replace(/^"|"$/g, ''));
        const nim = (cols[nimIdx] ?? '').toUpperCase();
        const name = cols[nameIdx] ?? '';
        let error: string | undefined;
        if (!nim) error = 'NIM kosong';
        else if (!/^[A-Z0-9][A-Z0-9._-]{0,29}$/.test(nim)) error = 'NIM hanya boleh huruf & angka tanpa spasi';
        else if (!name) error = 'Nama kosong';
        out.push({ line: i + 1, nim, name, error });
    }
    return out;
}

export default function ClassesImport({
    classroom,
    importLogs,
}: {
    classroom: Classroom;
    importLogs: ImportLogRow[];
}) {
    const errors = (usePage<SharedPageProps>().props.errors ?? {}) as Record<string, string>;
    const [file, setFile] = useState<File | null>(null);
    const [csvText, setCsvText] = useState('');
    const [processing, setProcessing] = useState(false);

    const previewRows = useMemo(() => parsePreviewCSV(csvText), [csvText]);
    const validCount = previewRows.filter((r) => !r.error).length;
    const errorCount = previewRows.filter((r) => !!r.error).length;

    function handleFileChange(selected: File | null) {
        setFile(selected);
        if (!selected) return;
        const reader = new FileReader();
        reader.onload = () => {
            if (typeof reader.result === 'string') {
                setCsvText(reader.result);
            }
        };
        reader.readAsText(selected);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        setProcessing(true);
        router.post(
            `/admin/classes/${classroom.id}/import`,
            { file, csv_text: csvText },
            {
                forceFormData: true,
                onFinish: () => setProcessing(false),
            },
        );
    }

    return (
        <AppLayout
            heroEyebrow={`Langkah 3 · Import Mahasiswa ke Kelas ${classroom.code}`}
            heroTitle={`Import Akun Mahasiswa (${classroom.code})`}
            heroActions={
                <>
                    <a
                        href="/admin/students/template"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <Download className="h-3.5 w-3.5" />
                        <span>Unduh Template CSV</span>
                    </a>
                    <Link
                        href={`/admin/classes/${classroom.id}`}
                        className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45]"
                    >
                        <ArrowLeft className="h-3.5 w-3.5" />
                        <span>Kembali ke Kelas</span>
                    </Link>
                </>
            }
        >
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
                <form onSubmit={handleSubmit} className="card-surface p-6 lg:col-span-7">
                    <div className="flex items-center gap-3">
                        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                            <FileSpreadsheet className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">
                                Unggah CSV atau Tempel Daftar Nama &amp; NIM
                            </h2>
                            <p className="text-xs text-slate-500">
                                Format kolom: <code className="font-mono">nim,nama</code> (koma atau titik koma). Password
                                default mahasiswa otomatis = NIM.
                            </p>
                        </div>
                    </div>

                    <div className="mt-5">
                        <label className="block cursor-pointer rounded-2xl border-2 border-dashed border-[#DCE4E0] bg-[#FAFBF9] p-6 text-center transition-colors hover:border-[#0E4D45]">
                            <Upload className="mx-auto h-6 w-6 text-[#0E4D45]" />
                            <p className="mt-2 text-xs font-semibold text-[#112420]">
                                {file ? file.name : 'Pilih berkas CSV dari komputer Anda'}
                            </p>
                            <p className="mt-0.5 text-[11px] text-slate-500">
                                Maksimal 5 MB · Mendukung mode Upsert (NIM lama tidak duplikat)
                            </p>
                            <input
                                type="file"
                                accept=".csv,text/csv,text/plain"
                                className="hidden"
                                onChange={(e) => handleFileChange(e.target.files?.[0] ?? null)}
                            />
                        </label>
                    </div>

                    <div className="mt-4">
                        <label htmlFor="csv_text" className="block text-xs font-semibold text-slate-700">
                            Atau Tempel Langsung Data CSV di Sini
                        </label>
                        <textarea
                            id="csv_text"
                            rows={6}
                            value={csvText}
                            onChange={(e) => setCsvText(e.target.value)}
                            placeholder={"nim,nama\nAK240010,Budi Santoso\nAK240011,Citra Lestari"}
                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 font-mono text-xs focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                        {errors.file && <p className="mt-1 text-xs font-medium text-red-600">{errors.file}</p>}
                    </div>

                    {previewRows.length > 0 && (
                        <div className="mt-5">
                            <div className="mb-2 flex flex-wrap items-center gap-2 text-xs">
                                <span className="rounded-full bg-[#ECF2F0] px-3 py-1 font-semibold text-[#0E4D45] tabular-nums">
                                    Siap Diproses: {validCount}
                                </span>
                                {errorCount > 0 && (
                                    <span className="rounded-full bg-[#F6D87A] px-3 py-1 font-semibold text-[#3B2E06] tabular-nums">
                                        Bermasalah: {errorCount}
                                    </span>
                                )}
                            </div>
                            <div className="max-h-56 overflow-y-auto rounded-2xl border border-[#E7ECE9]">
                                <table className="min-w-full divide-y divide-[#EEF2EF] text-xs">
                                    <thead className="bg-[#FAFBF9] text-left font-semibold text-slate-500">
                                        <tr>
                                            <th className="px-3 py-2">Baris</th>
                                            <th className="px-3 py-2">NIM</th>
                                            <th className="px-3 py-2">Nama</th>
                                            <th className="px-3 py-2">Status</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-[#F0F4F2]">
                                        {previewRows.slice(0, 50).map((r) => (
                                            <tr key={r.line} className={r.error ? 'bg-red-50/70' : ''}>
                                                <td className="px-3 py-2 font-mono text-slate-400">{r.line}</td>
                                                <td className="px-3 py-2 font-mono font-semibold text-[#0E4D45]">
                                                    {r.nim || '-'}
                                                </td>
                                                <td className="px-3 py-2 text-[#112420]">{r.name || '-'}</td>
                                                <td className="px-3 py-2">
                                                    {r.error ? (
                                                        <span className="font-semibold text-red-600">{r.error}</span>
                                                    ) : (
                                                        <span className="font-semibold text-[#0E4D45]">Valid</span>
                                                    )}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    )}

                    <button
                        type="submit"
                        disabled={processing || (!file && !csvText.trim())}
                        className="mt-5 w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                    >
                        {processing
                            ? 'Memproses Import...'
                            : `Konfirmasi Import ke Kelas ${classroom.code}`}
                    </button>
                </form>

                <aside className="card-surface p-6 lg:col-span-5">
                    <h2 className="text-base font-semibold text-[#112420]">Riwayat Import Kelas {classroom.code}</h2>
                    <p className="mt-0.5 text-xs text-slate-500">Log 10 proses import terakhir pada kelas ini.</p>
                    <div className="mt-4 space-y-3">
                        {importLogs.length === 0 ? (
                            <p className="rounded-2xl bg-[#FAFBF9] p-5 text-center text-xs text-slate-500">
                                Belum ada riwayat import CSV.
                            </p>
                        ) : (
                            importLogs.map((log) => (
                                <div
                                    key={log.id}
                                    className="rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] p-3.5 text-xs"
                                >
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="truncate font-semibold text-[#112420]">{log.filename}</span>
                                        <span className="text-[11px] text-slate-400">
                                            {formatDateTimeID(log.created_at)}
                                        </span>
                                    </div>
                                    <div className="mt-2 flex flex-wrap gap-2 font-mono text-[11px]">
                                        <span className="rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[#0E4D45]">
                                            +{log.created_count} baru
                                        </span>
                                        <span className="rounded-full bg-white px-2.5 py-0.5 text-slate-600">
                                            ~{log.updated_count} update
                                        </span>
                                        {log.failed_count > 0 && (
                                            <span className="rounded-full bg-red-100 px-2.5 py-0.5 text-red-700">
                                                !{log.failed_count} gagal
                                            </span>
                                        )}
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </aside>
            </div>
        </AppLayout>
    );
}
