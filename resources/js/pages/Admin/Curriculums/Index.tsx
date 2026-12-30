import { Form, Link, router } from '@inertiajs/react';
import { ArrowUpRight, Layers, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';

import { ConfirmModal } from '../../../components/ConfirmModal';
import { Modal } from '../../../components/Modal';
import { AppLayout } from '../../../layouts/AppLayout';

interface CurriculumRow {
    id: number;
    slug: string;
    title: string;
    description: string | null;
    version: string;
    chapter_count: number;
    lesson_count: number;
    course_count: number;
}

export default function CurriculumsIndex({ curriculums }: { curriculums: CurriculumRow[] }) {
    const [showCreate, setShowCreate] = useState(false);
    const [deleteTarget, setDeleteTarget] = useState<CurriculumRow | null>(null);
    const [deleting, setDeleting] = useState(false);

    function confirmDelete() {
        if (!deleteTarget) return;
        setDeleting(true);
        router.delete(`/admin/curriculums/${deleteTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setDeleteTarget(null);
            },
        });
    }

    return (
        <AppLayout
            heroEyebrow="Bank Materi Bersama (Shared Curriculums)"
            heroTitle="Paket Materi & Kurikulum"
            heroActions={
                <button
                    type="button"
                    onClick={() => setShowCreate(true)}
                    className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                >
                    <Plus className="h-3.5 w-3.5" />
                    <span>Buat Paket Materi</span>
                </button>
            }
        >
            <Modal
                open={showCreate}
                onClose={() => setShowCreate(false)}
                title="Buat Paket Materi Baru"
                subtitle="Dimulai kosong (0 pertemuan) — Anda bisa menambahkan pertemuan praktik kapan saja."
                maxWidth="md"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <Layers className="h-5 w-5" />
                    </span>
                }
            >
                <Form
                    action="/admin/curriculums"
                    method="post"
                    onSuccess={() => setShowCreate(false)}
                    className="space-y-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">
                                    Judul Paket Materi
                                </label>
                                <input
                                    name="title"
                                    type="text"
                                    required
                                    placeholder="Misal: Praktikum Basis Data"
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                />
                                {errors.title && <p className="mt-1 text-xs text-red-600">{errors.title}</p>}
                            </div>
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                                <div className="sm:col-span-1">
                                    <label className="block text-xs font-semibold text-slate-700">Versi</label>
                                    <input
                                        name="version"
                                        type="text"
                                        required
                                        defaultValue="2026.1"
                                        className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 font-mono text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.version && (
                                        <p className="mt-1 text-xs text-red-600">{errors.version}</p>
                                    )}
                                </div>
                                <div className="sm:col-span-2">
                                    <label className="block text-xs font-semibold text-slate-700">
                                        Deskripsi Singkat (opsional)
                                    </label>
                                    <input
                                        name="description"
                                        type="text"
                                        placeholder="Ringkasan ruang lingkup praktik..."
                                        className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                </div>
                            </div>
                            <div className="flex items-center justify-end gap-2 pt-2">
                                <button
                                    type="button"
                                    onClick={() => setShowCreate(false)}
                                    className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                                >
                                    Batal
                                </button>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                                >
                                    {processing ? 'Menyimpan...' : 'Buat Paket Materi'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </Modal>

            <ConfirmModal
                open={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={confirmDelete}
                processing={deleting}
                title="Hapus Paket Materi?"
                description={
                    deleteTarget
                        ? deleteTarget.course_count > 0
                            ? `Paket materi "${deleteTarget.title}" masih digunakan oleh ${deleteTarget.course_count} mata kuliah. Jika dilanjutkan, sistem akan menolak penghapusan hingga mata kuliah tertaut dihapus atau dipindahkan terlebih dahulu.`
                            : `Paket materi "${deleteTarget.title}" beserta seluruh ${deleteTarget.chapter_count} pertemuan dan ${deleteTarget.lesson_count} modul di dalamnya akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Paket Materi"
            />

            <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
                {curriculums.map((cur) => (
                    <article key={cur.id} className="card-surface flex flex-col justify-between p-6">
                        <div>
                            <div className="flex items-center justify-between gap-2">
                                <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                                    <Layers className="h-5 w-5" />
                                </span>
                                <span className="rounded-full bg-[#ECF2F0] px-3 py-1 font-mono text-[11px] font-semibold text-[#0E4D45]">
                                    v{cur.version}
                                </span>
                            </div>
                            <h2 className="mt-4 text-lg font-semibold text-[#112420]">{cur.title}</h2>
                            {cur.description && (
                                <p className="mt-1.5 text-xs leading-relaxed text-slate-600">{cur.description}</p>
                            )}
                            <div className="mt-4 flex flex-wrap gap-2 text-xs text-slate-600">
                                <span className="rounded-full border border-[#E7ECE9] bg-[#FAFBF9] px-3 py-1">
                                    {cur.chapter_count} Pertemuan
                                </span>
                                <span className="rounded-full border border-[#E7ECE9] bg-[#FAFBF9] px-3 py-1">
                                    {cur.lesson_count} Modul
                                </span>
                                <span className="rounded-full bg-[#ECF2F0] px-3 py-1 font-semibold text-[#0E4D45]">
                                    Dipakai {cur.course_count} Kelas/MK
                                </span>
                            </div>
                        </div>

                        <div className="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-[#F0F4F2] pt-4">
                            <Link
                                href={`/admin/curriculums/${cur.id}`}
                                className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                            >
                                <span>Kelola Pertemuan &amp; Modul</span>
                                <ArrowUpRight className="h-3.5 w-3.5" />
                            </Link>
                            <button
                                type="button"
                                onClick={() => setDeleteTarget(cur)}
                                title={
                                    cur.course_count > 0
                                        ? `Masih dipakai oleh ${cur.course_count} mata kuliah`
                                        : `Hapus paket materi ${cur.title}`
                                }
                                className={`inline-flex items-center gap-1.5 rounded-full border px-3.5 py-2 text-xs font-semibold transition-colors ${
                                    cur.course_count > 0
                                        ? 'border-[#E7ECE9] bg-[#FAFBF9] text-slate-400 hover:border-red-200 hover:bg-red-50 hover:text-red-600'
                                        : 'border-red-200 bg-red-50/70 text-red-700 hover:bg-red-100'
                                }`}
                            >
                                <Trash2 className="h-3.5 w-3.5" />
                                <span>Hapus</span>
                            </button>
                        </div>
                    </article>
                ))}
            </div>
        </AppLayout>
    );
}
