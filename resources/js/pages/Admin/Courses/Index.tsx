import { Link, router } from '@inertiajs/react';
import { BookOpen, Download, Pencil, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';

import { ConfirmModal } from '../../../components/ConfirmModal';
import { StatusBadge } from '../../../components/StatusBadge';
import { AppLayout } from '../../../layouts/AppLayout';

interface CourseRow {
    id: number;
    code: string | null;
    title: string;
    schedule_text: string | null;
    curriculum_track: string;
    is_published: boolean;
    classroom_id: number;
    classroom_code: string;
    study_program: string;
    curriculum_id: number;
    curriculum_title: string;
    student_count: number;
    chapter_count: number;
}

export default function CoursesIndex({ courses }: { courses: CourseRow[] }) {
    const [deleteTarget, setDeleteTarget] = useState<CourseRow | null>(null);
    const [deleting, setDeleting] = useState(false);

    function confirmDelete() {
        if (!deleteTarget) return;
        setDeleting(true);
        router.delete(`/admin/courses/${deleteTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setDeleteTarget(null);
            },
        });
    }

    return (
        <AppLayout
            heroEyebrow="Langkah 2 · Manajemen Mata Kuliah per Kelas"
            heroTitle="Daftar Mata Kuliah"
            heroActions={
                <Link
                    href="/admin/courses/create"
                    className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                >
                    <Plus className="h-3.5 w-3.5" />
                    <span>Buat Mata Kuliah</span>
                </Link>
            }
        >
            <div className="card-surface overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="min-w-full divide-y divide-[#EEF2EF] text-sm">
                        <thead className="bg-[#FAFBF9] text-left text-xs font-semibold text-slate-500">
                            <tr>
                                <th className="px-6 py-3.5">Mata Kuliah</th>
                                <th className="px-4 py-3.5">Kelas &amp; Prodi</th>
                                <th className="px-4 py-3.5">Paket Materi</th>
                                <th className="px-4 py-3.5">Jalur</th>
                                <th className="px-6 py-3.5 text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[#F0F4F2]">
                            {courses.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="px-6 py-10 text-center text-xs text-slate-500">
                                        Belum ada mata kuliah. Klik &ldquo;Buat Mata Kuliah&rdquo; untuk menautkan Paket Materi ke suatu Kelas.
                                    </td>
                                </tr>
                            ) : (
                                courses.map((co) => (
                                    <tr key={co.id} className="hover:bg-[#F5F6F1]/70">
                                        <td className="px-6 py-4">
                                            <Link
                                                href={`/admin/courses/${co.id}`}
                                                className="font-semibold text-[#112420] hover:text-[#0E4D45]"
                                            >
                                                {co.title}
                                            </Link>
                                            <p className="text-xs text-slate-500">
                                                {[co.code, co.schedule_text].filter(Boolean).join(' · ') || 'Tanpa jadwal'}
                                            </p>
                                        </td>
                                        <td className="px-4 py-4">
                                            <Link
                                                href={`/admin/classes/${co.classroom_id}`}
                                                className="inline-flex rounded-full bg-[#ECF2F0] px-3 py-1 text-xs font-semibold text-[#0E4D45]"
                                            >
                                                {co.classroom_code} · {co.student_count} mhs
                                            </Link>
                                            <p className="mt-1 text-[11px] text-slate-500">{co.study_program}</p>
                                        </td>
                                        <td className="px-4 py-4 text-xs text-slate-600">
                                            <div>{co.curriculum_title}</div>
                                            <span className="mt-1 inline-flex rounded-full bg-[#FAFBF9] px-2.5 py-0.5 text-[11px] font-medium text-slate-500 border border-[#E7ECE9]">
                                                {co.chapter_count} Pertemuan Praktik
                                            </span>
                                        </td>
                                        <td className="px-4 py-4">
                                            <StatusBadge status={co.curriculum_track} />
                                        </td>
                                        <td className="px-6 py-4 text-right whitespace-nowrap">
                                            <div className="inline-flex items-center gap-1.5">
                                                <Link
                                                    href={`/courses/${co.id}/learn`}
                                                    title="Pratinjau Course Reader"
                                                    className="inline-flex h-8 w-8 items-center justify-center rounded-full border border-[#DCE4E0] text-slate-600 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                >
                                                    <BookOpen className="h-3.5 w-3.5" />
                                                </Link>
                                                <a
                                                    href={`/admin/courses/${co.id}/export`}
                                                    title="Export CSV Progres"
                                                    className="inline-flex h-8 w-8 items-center justify-center rounded-full border border-[#DCE4E0] text-slate-600 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                >
                                                    <Download className="h-3.5 w-3.5" />
                                                </a>
                                                <Link
                                                    href={`/admin/courses/${co.id}`}
                                                    className="rounded-full bg-[#0E4D45] px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                                >
                                                    Pantau
                                                </Link>
                                                <Link
                                                    href={`/admin/courses/${co.id}/edit`}
                                                    title="Edit"
                                                    className="rounded-full p-1.5 text-slate-400 hover:text-[#0E4D45]"
                                                >
                                                    <Pencil className="h-3.5 w-3.5" />
                                                </Link>
                                                <button
                                                    type="button"
                                                    title="Hapus"
                                                    onClick={() => setDeleteTarget(co)}
                                                    className="rounded-full p-1.5 text-slate-400 hover:text-red-600"
                                                >
                                                    <Trash2 className="h-3.5 w-3.5" />
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
            <ConfirmModal
                open={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={confirmDelete}
                processing={deleting}
                title="Hapus Mata Kuliah?"
                description={
                    deleteTarget
                        ? `Mata kuliah "${deleteTarget.title}" pada kelas ${deleteTarget.classroom_code} akan dihapus beserta rekap progres dan showcase terkait. Paket materinya tetap tersimpan.`
                        : ''
                }
                confirmLabel="Ya, Hapus Mata Kuliah"
            />
        </AppLayout>
    );
}
