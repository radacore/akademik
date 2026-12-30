import { Link, router } from '@inertiajs/react';
import { ArrowUpRight, BookOpen, GraduationCap, Pencil, Plus, Trash2, Upload, Users } from 'lucide-react';
import { useState } from 'react';

import { ConfirmModal } from '../../../components/ConfirmModal';
import { StatusBadge } from '../../../components/StatusBadge';
import { AppLayout } from '../../../layouts/AppLayout';

interface ClassRow {
    id: number;
    code: string;
    name: string;
    study_program: string;
    cohort_year: number;
    academic_term: string;
    is_active: boolean;
    student_count: number;
    course_count: number;
}

export default function ClassesIndex({ classes }: { classes: ClassRow[] }) {
    const [deleteTarget, setDeleteTarget] = useState<ClassRow | null>(null);
    const [deleting, setDeleting] = useState(false);

    function confirmDelete() {
        if (!deleteTarget) return;
        setDeleting(true);
        router.delete(`/admin/classes/${deleteTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setDeleteTarget(null);
            },
        });
    }

    return (
        <AppLayout
            heroEyebrow="Langkah 1 · Manajemen Kelas Terpisah"
            heroTitle="Daftar Kelas"
            heroActions={
                <Link
                    href="/admin/classes/create"
                    className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                >
                    <Plus className="h-3.5 w-3.5" />
                    <span>Buat Kelas Baru</span>
                </Link>
            }
        >
            {classes.length === 0 ? (
                <div className="card-surface p-12 text-center">
                    <GraduationCap className="mx-auto h-10 w-10 text-[#0E4D45]/40" />
                    <h2 className="mt-3 text-base font-semibold text-[#112420]">Belum Ada Kelas</h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Mulai dengan membuat kelas terlebih dahulu (contoh: AK 24 dan AS 25).
                    </p>
                    <Link
                        href="/admin/classes/create"
                        className="mt-5 inline-flex items-center gap-2 rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        <span>Buat Kelas Pertama</span>
                    </Link>
                </div>
            ) : (
                <div className="grid grid-cols-1 gap-5 md:grid-cols-2 lg:grid-cols-3">
                    {classes.map((cl, idx) => (
                        <article
                            key={cl.id}
                            className={`card-surface animate-card stagger-${(idx % 6) + 1} flex flex-col justify-between p-6`}
                        >
                            <div>
                                <div className="flex items-start justify-between gap-2">
                                    <div className="flex items-center gap-2.5">
                                        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] font-mono text-xs font-bold text-[#0E4D45]">
                                            {cl.code}
                                        </span>
                                        <div>
                                            <h2 className="text-base font-semibold text-[#112420]">{cl.name}</h2>
                                            <p className="text-xs text-slate-500">{cl.study_program}</p>
                                        </div>
                                    </div>
                                    <StatusBadge status={cl.is_active ? 'Aktif' : 'Arsip'} />
                                </div>

                                <div className="mt-5 grid grid-cols-2 gap-3 rounded-2xl bg-[#FAFBF9] p-3.5 text-xs">
                                    <div>
                                        <span className="flex items-center gap-1.5 text-slate-500">
                                            <Users className="h-3.5 w-3.5 text-[#0E4D45]" /> Mahasiswa
                                        </span>
                                        <p className="mt-1 font-mono text-lg font-bold text-[#112420] tabular-nums">
                                            {cl.student_count}
                                        </p>
                                    </div>
                                    <div>
                                        <span className="flex items-center gap-1.5 text-slate-500">
                                            <BookOpen className="h-3.5 w-3.5 text-[#0E4D45]" /> Mata Kuliah
                                        </span>
                                        <p className="mt-1 font-mono text-lg font-bold text-[#112420] tabular-nums">
                                            {cl.course_count}
                                        </p>
                                    </div>
                                </div>

                                <p className="mt-3 text-[11px] text-slate-400">
                                    Angkatan {cl.cohort_year} · {cl.academic_term}
                                </p>
                            </div>

                            <div className="mt-5 flex flex-wrap items-center gap-2 border-t border-[#F0F4F2] pt-4">
                                <Link
                                    href={`/admin/classes/${cl.id}`}
                                    className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                >
                                    <span>Buka Kelas</span>
                                    <ArrowUpRight className="h-3.5 w-3.5" />
                                </Link>
                                <Link
                                    href={`/admin/classes/${cl.id}/import`}
                                    className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-3.5 py-2 text-xs font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                >
                                    <Upload className="h-3.5 w-3.5" />
                                    <span>Import NIM</span>
                                </Link>
                                <div className="ml-auto flex items-center gap-1">
                                    <Link
                                        href={`/admin/classes/${cl.id}/edit`}
                                        title="Edit Kelas"
                                        className="rounded-full p-2 text-slate-400 hover:bg-[#F5F6F1] hover:text-[#0E4D45]"
                                    >
                                        <Pencil className="h-3.5 w-3.5" />
                                    </Link>
                                    <button
                                        type="button"
                                        title="Hapus Kelas"
                                        onClick={() => setDeleteTarget(cl)}
                                        className="rounded-full p-2 text-slate-400 hover:bg-red-50 hover:text-red-600"
                                    >
                                        <Trash2 className="h-3.5 w-3.5" />
                                    </button>
                                </div>
                            </div>
                        </article>
                    ))}
                </div>
            )}
            <ConfirmModal
                open={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={confirmDelete}
                processing={deleting}
                title="Hapus Kelas?"
                description={
                    deleteTarget
                        ? `Kelas "${deleteTarget.code}" (${deleteTarget.study_program}) beserta ${deleteTarget.course_count} mata kuliah tertaut akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Kelas"
            />
        </AppLayout>
    );
}
