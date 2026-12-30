import { Form, Link, router } from '@inertiajs/react';
import {
    ArrowLeft,
    BookOpen,
    KeyRound,
    Plus,
    Trash2,
    Upload,
    UserPlus,
} from 'lucide-react';
import { useState } from 'react';

import { ConfirmModal } from '../../../components/ConfirmModal';
import { Modal } from '../../../components/Modal';
import { StatusBadge } from '../../../components/StatusBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import { type Classroom, formatDateTimeID } from '../../../types/app';

interface CourseRow {
    id: number;
    code: string | null;
    title: string;
    schedule_text: string | null;
    curriculum_track: string;
    curriculum_title: string;
    is_published: boolean;
}

interface StudentRow {
    id: number;
    nim: string | null;
    username: string;
    name: string;
    must_change_password: boolean;
    is_active: boolean;
    last_login_at: string | null;
}

interface Props {
    classroom: Classroom;
    courses: CourseRow[];
    students: StudentRow[];
}

export default function ClassesShow({ classroom, courses, students }: Props) {
    const [showAddStudent, setShowAddStudent] = useState(false);
    const [resetTarget, setResetTarget] = useState<StudentRow | null>(null);
    const [deleteTarget, setDeleteTarget] = useState<StudentRow | null>(null);
    const [processingAction, setProcessingAction] = useState(false);

    function confirmResetPassword() {
        if (!resetTarget) return;
        setProcessingAction(true);
        router.post(
            `/admin/students/${resetTarget.id}/reset-password`,
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    setProcessingAction(false);
                    setResetTarget(null);
                },
            },
        );
    }

    function confirmDeleteStudent() {
        if (!deleteTarget) return;
        setProcessingAction(true);
        router.delete(`/admin/students/${deleteTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setProcessingAction(false);
                setDeleteTarget(null);
            },
        });
    }

    return (
        <AppLayout
            heroEyebrow={`${classroom.study_program} · Angkatan ${classroom.cohort_year} · ${classroom.academic_term}`}
            heroTitle={`Kelas ${classroom.code}`}
            heroActions={
                <>
                    <Link
                        href="/admin/classes"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white"
                    >
                        <ArrowLeft className="h-3.5 w-3.5" />
                        <span>Semua Kelas</span>
                    </Link>
                    <Link
                        href={`/admin/courses/create?classroom_id=${classroom.id}`}
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <BookOpen className="h-3.5 w-3.5" />
                        <span>Buat Mata Kuliah</span>
                    </Link>
                    <Link
                        href={`/admin/classes/${classroom.id}/import`}
                        className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                    >
                        <Upload className="h-3.5 w-3.5" />
                        <span>Import Mahasiswa (CSV)</span>
                    </Link>
                </>
            }
        >
            <div className="space-y-6">
                <section className="card-surface overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#EEF2EF] px-6 py-4">
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">
                                Mata Kuliah di Kelas {classroom.code}
                            </h2>
                            <p className="text-xs text-slate-500">
                                Setiap mata kuliah menautkan ke Paket Materi dan memiliki kontrol buka/tutup pertemuan independen.
                            </p>
                        </div>
                        <Link
                            href={`/admin/courses/create?classroom_id=${classroom.id}`}
                            className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            <span>Tambah Mata Kuliah</span>
                        </Link>
                    </div>
                    {courses.length === 0 ? (
                        <div className="p-8 text-center text-xs text-slate-500">
                            Belum ada mata kuliah pada kelas {classroom.code}. Klik tombol &ldquo;Tambah Mata Kuliah&rdquo; untuk memulai.
                        </div>
                    ) : (
                        <div className="divide-y divide-[#F0F4F2]">
                            {courses.map((co) => (
                                <div
                                    key={co.id}
                                    className="flex flex-wrap items-center justify-between gap-4 px-6 py-4 hover:bg-[#F5F6F1]/70"
                                >
                                    <div>
                                        <div className="flex flex-wrap items-center gap-2">
                                            <Link
                                                href={`/admin/courses/${co.id}`}
                                                className="font-semibold text-[#112420] hover:text-[#0E4D45]"
                                            >
                                                {co.title}
                                            </Link>
                                            <StatusBadge status={co.curriculum_track} />
                                        </div>
                                        <p className="mt-1 text-xs text-slate-500">
                                            Paket Materi: <strong>{co.curriculum_title}</strong>
                                            {co.schedule_text && ` · ${co.schedule_text}`}
                                        </p>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <Link
                                            href={`/courses/${co.id}/learn`}
                                            className="rounded-full border border-[#DCE4E0] px-3.5 py-1.5 text-xs font-semibold text-[#112420] hover:bg-[#FAFBF9]"
                                        >
                                            Pratinjau Modul
                                        </Link>
                                        <Link
                                            href={`/admin/courses/${co.id}`}
                                            className="rounded-full bg-[#ECF2F0] px-3.5 py-1.5 text-xs font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                        >
                                            Pantau Progres
                                        </Link>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </section>

                <section className="card-surface overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#EEF2EF] px-6 py-4">
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">
                                Daftar Mahasiswa Kelas {classroom.code} ({students.length})
                            </h2>
                            <p className="text-xs text-slate-500">
                                Mahasiswa login menggunakan NIM; password awal = NIM masing-masing.
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <button
                                type="button"
                                onClick={() => setShowAddStudent(true)}
                                className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] bg-white px-4 py-2 text-xs font-semibold text-[#112420] hover:bg-[#FAFBF9]"
                            >
                                <UserPlus className="h-3.5 w-3.5 text-[#0E4D45]" />
                                <span>Tambah Satuan</span>
                            </button>
                            <Link
                                href={`/admin/classes/${classroom.id}/import`}
                                className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                            >
                                <Upload className="h-3.5 w-3.5" />
                                <span>Import CSV</span>
                            </Link>
                        </div>
                    </div>

                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-[#EEF2EF] text-sm">
                            <thead className="bg-[#FAFBF9] text-left text-xs font-semibold text-slate-500">
                                <tr>
                                    <th className="px-6 py-3">NIM</th>
                                    <th className="px-4 py-3">Nama Lengkap</th>
                                    <th className="px-4 py-3">Password</th>
                                    <th className="px-4 py-3">Login Terakhir</th>
                                    <th className="px-6 py-3 text-right">Aksi</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#F0F4F2]">
                                {students.length === 0 ? (
                                    <tr>
                                        <td colSpan={5} className="px-6 py-10 text-center text-xs text-slate-500">
                                            Belum ada mahasiswa di kelas {classroom.code}. Gunakan tombol Import CSV di atas.
                                        </td>
                                    </tr>
                                ) : (
                                    students.map((st) => (
                                        <tr key={st.id} className="hover:bg-[#F5F6F1]/70">
                                            <td className="px-6 py-3.5 font-mono text-xs font-semibold text-[#0E4D45]">
                                                {st.nim ?? st.username}
                                            </td>
                                            <td className="px-4 py-3.5 font-medium text-[#112420]">{st.name}</td>
                                            <td className="px-4 py-3.5">
                                                {st.must_change_password ? (
                                                    <span className="rounded-full bg-[#F6D87A] px-2.5 py-0.5 text-[11px] font-semibold text-[#3B2E06]">
                                                        Default NIM
                                                    </span>
                                                ) : (
                                                    <span className="rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[11px] font-semibold text-[#0E4D45]">
                                                        Sudah Diubah
                                                    </span>
                                                )}
                                            </td>
                                            <td className="px-4 py-3.5 text-xs text-slate-500 tabular-nums">
                                                {formatDateTimeID(st.last_login_at)}
                                            </td>
                                            <td className="px-6 py-3.5 text-right whitespace-nowrap">
                                                <div className="inline-flex items-center gap-1.5">
                                                    <button
                                                        type="button"
                                                        title="Reset Password ke NIM"
                                                        onClick={() => setResetTarget(st)}
                                                        className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] px-3 py-1 text-[11px] font-semibold text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                    >
                                                        <KeyRound className="h-3 w-3" /> Reset
                                                    </button>
                                                    <button
                                                        type="button"
                                                        title="Hapus Mahasiswa"
                                                        onClick={() => setDeleteTarget(st)}
                                                        className="rounded-full p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600"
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
                </section>
            </div>

            <Modal
                open={showAddStudent}
                onClose={() => setShowAddStudent(false)}
                title={`Tambah Mahasiswa — Kelas ${classroom.code}`}
                subtitle="Password awal otomatis diset sama dengan NIM mahasiswa."
                maxWidth="sm"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <UserPlus className="h-5 w-5" />
                    </span>
                }
            >
                <Form
                    action={`/admin/classes/${classroom.id}/students`}
                    method="post"
                    onSuccess={() => setShowAddStudent(false)}
                    className="space-y-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">NIM</label>
                                <input
                                    name="nim"
                                    type="text"
                                    required
                                    placeholder="Contoh: AK240099"
                                    onInput={(e) => {
                                        e.currentTarget.value = e.currentTarget.value.toUpperCase();
                                    }}
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 font-mono text-sm uppercase focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                />
                                {errors.nim && <p className="mt-1 text-xs text-red-600">{errors.nim}</p>}
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-slate-700">Nama Lengkap</label>
                                <input
                                    name="name"
                                    type="text"
                                    required
                                    placeholder="Nama lengkap mahasiswa..."
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>
                            <div className="flex items-center justify-end gap-2 pt-2">
                                <button
                                    type="button"
                                    onClick={() => setShowAddStudent(false)}
                                    className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                                >
                                    Batal
                                </button>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                                >
                                    {processing ? 'Menyimpan...' : 'Simpan Mahasiswa'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </Modal>

            <ConfirmModal
                open={resetTarget !== null}
                onClose={() => setResetTarget(null)}
                onConfirm={confirmResetPassword}
                processing={processingAction}
                variant="warning"
                title="Reset Password Mahasiswa?"
                description={
                    resetTarget
                        ? `Password akun ${resetTarget.name} akan dikembalikan ke NIM (${resetTarget.nim ?? resetTarget.username}) dan mahasiswa diminta mengganti password saat login berikutnya.`
                        : ''
                }
                confirmLabel="Ya, Reset Password"
            />

            <ConfirmModal
                open={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={confirmDeleteStudent}
                processing={processingAction}
                title="Hapus Akun Mahasiswa?"
                description={
                    deleteTarget
                        ? `Akun ${deleteTarget.name} (${deleteTarget.nim ?? deleteTarget.username}) beserta seluruh riwayat progres dan kuisnya akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Akun"
            />
        </AppLayout>
    );
}
