import { Link, router, usePage } from '@inertiajs/react';
import {
    AlertTriangle,
    ArrowRightLeft,
    ChevronLeft,
    ChevronRight,
    KeyRound,
    Pencil,
    Search,
    Trash2,
    UserPlus,
    Users,
} from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import { ConfirmModal } from '../../../components/ConfirmModal';
import { Modal } from '../../../components/Modal';
import { AppLayout } from '../../../layouts/AppLayout';
import { type Classroom, formatDateTimeID, type SharedPageProps } from '../../../types/app';

interface StudentRow {
    id: number;
    nim: string | null;
    username: string;
    name: string;
    classroom_id: number | null;
    classroom_code: string | null;
    study_program: string | null;
    must_change_password: boolean;
    is_active: boolean;
    last_login_at: string | null;
}

interface PaginationMeta {
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number;
    to: number;
}

interface Props {
    students: StudentRow[];
    classes: Classroom[];
    filters: {
        q: string;
        classroom_id: string;
        per_page: number;
    };
    pagination: PaginationMeta;
    unassignedCount: number;
}

export default function StudentsIndex({
    students,
    classes,
    filters,
    pagination,
    unassignedCount,
}: Props) {
    const errors = (usePage<SharedPageProps>().props.errors ?? {}) as Record<string, string>;

    const [q, setQ] = useState(filters.q ?? '');
    const [classroomFilter, setClassroomFilter] = useState(filters.classroom_id ?? '');
    const [perPage, setPerPage] = useState(String(filters.per_page ?? 15));

    const [showCreate, setShowCreate] = useState(false);
    const [createNIM, setCreateNIM] = useState('');
    const [createName, setCreateName] = useState('');
    const [createClassId, setCreateClassId] = useState<string>(() =>
        classes[0] ? String(classes[0].id) : '0',
    );
    const [creating, setCreating] = useState(false);

    const [editTarget, setEditTarget] = useState<StudentRow | null>(null);
    const [editNIM, setEditNIM] = useState('');
    const [editName, setEditName] = useState('');
    const [editClassId, setEditClassId] = useState('0');
    const [savingEdit, setSavingEdit] = useState(false);

    const [resetTarget, setResetTarget] = useState<StudentRow | null>(null);
    const [deleteTarget, setDeleteTarget] = useState<StudentRow | null>(null);
    const [processingAction, setProcessingAction] = useState(false);

    const [selectedIds, setSelectedIds] = useState<number[]>([]);
    const [showBulkModal, setShowBulkModal] = useState(false);
    const [bulkClassId, setBulkClassId] = useState<string>(() =>
        classes[0] ? String(classes[0].id) : '0',
    );
    const [bulkSubmitting, setBulkSubmitting] = useState(false);

    useEffect(() => {
        // Keep only selected IDs that are still visible on the current page
        const currentIds = new Set(students.map((s) => s.id));
        setSelectedIds((prev) => prev.filter((id) => currentIds.has(id)));
    }, [students]);

    const allOnPageSelected =
        students.length > 0 && students.every((s) => selectedIds.includes(s.id));

    function toggleSelectAll() {
        if (allOnPageSelected) {
            setSelectedIds([]);
        } else {
            setSelectedIds(students.map((s) => s.id));
        }
    }

    function toggleSelectOne(id: number) {
        setSelectedIds((prev) =>
            prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id],
        );
    }

    function handleBulkAssignSubmit(e: FormEvent) {
        e.preventDefault();
        if (selectedIds.length === 0) return;
        setBulkSubmitting(true);
        router.post(
            '/admin/students/bulk-assign',
            {
                student_ids: selectedIds,
                classroom_id: Number(bulkClassId) || 0,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSelectedIds([]);
                    setShowBulkModal(false);
                },
                onFinish: () => setBulkSubmitting(false),
            },
        );
    }

    function visitWithFilters(overrides?: {
        q?: string;
        classroom_id?: string;
        per_page?: string;
        page?: number;
    }) {
        const nextQ = overrides?.q !== undefined ? overrides.q : q;
        const nextClass =
            overrides?.classroom_id !== undefined ? overrides.classroom_id : classroomFilter;
        const nextPerPage = overrides?.per_page !== undefined ? overrides.per_page : perPage;
        const nextPage = overrides?.page ?? 1;

        router.get(
            '/admin/students',
            {
                q: nextQ || undefined,
                classroom_id: nextClass || undefined,
                per_page: nextPerPage !== '15' ? nextPerPage : undefined,
                page: nextPage > 1 ? nextPage : undefined,
            },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    }

    function handleFilterSubmit(e: FormEvent) {
        e.preventDefault();
        visitWithFilters({ page: 1 });
    }

    function handleCreateSubmit(e: FormEvent) {
        e.preventDefault();
        setCreating(true);
        router.post(
            '/admin/students',
            {
                nim: createNIM,
                name: createName,
                classroom_id: Number(createClassId) || 0,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setCreateNIM('');
                    setCreateName('');
                    setShowCreate(false);
                },
                onFinish: () => setCreating(false),
            },
        );
    }

    function openEditModal(st: StudentRow) {
        setEditTarget(st);
        setEditNIM(st.nim ?? st.username);
        setEditName(st.name);
        setEditClassId(st.classroom_id ? String(st.classroom_id) : '0');
    }

    function handleEditSubmit(e: FormEvent) {
        e.preventDefault();
        if (!editTarget) return;
        setSavingEdit(true);
        router.put(
            `/admin/students/${editTarget.id}`,
            {
                nim: editNIM,
                name: editName,
                classroom_id: Number(editClassId) || 0,
            },
            {
                preserveScroll: true,
                onSuccess: () => setEditTarget(null),
                onFinish: () => setSavingEdit(false),
            },
        );
    }

    function confirmResetPassword() {
        if (!resetTarget) return;
        setProcessingAction(true);
        router.post(
            `/admin/students/${resetTarget.id}/reset-password?from=students`,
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
        router.delete(`/admin/students/${deleteTarget.id}?from=students`, {
            preserveScroll: true,
            onFinish: () => {
                setProcessingAction(false);
                setDeleteTarget(null);
            },
        });
    }

    const pageNumbers: number[] = [];
    const startPage = Math.max(1, pagination.current_page - 2);
    const endPage = Math.min(pagination.last_page, pagination.current_page + 2);
    for (let p = startPage; p <= endPage; p++) {
        pageNumbers.push(p);
    }

    return (
        <AppLayout
            heroEyebrow="Direktori Akun Mahasiswa Lintas Kelas"
            heroTitle="Semua Mahasiswa"
            heroActions={
                <button
                    type="button"
                    onClick={() => setShowCreate(true)}
                    className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                >
                    <UserPlus className="h-3.5 w-3.5" />
                    <span>Tambah Mahasiswa</span>
                </button>
            }
        >
            <div className="space-y-5">
                {unassignedCount > 0 && (
                    <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#E7C663] bg-[#FDF6DC] px-5 py-3.5 text-xs text-[#4A3A08]">
                        <div className="flex items-start gap-2.5">
                            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-[#8A6D10]" />
                            <span>
                                Terdapat <strong>{unassignedCount} mahasiswa tanpa kelas</strong> (misalnya karena
                                kelas sebelumnya telah dihapus). Anda dapat memindahkan mereka ke kelas baru lewat
                                tombol <strong>Edit</strong> atau menghapus akun yang tidak diperlukan.
                            </span>
                        </div>
                        <button
                            type="button"
                            onClick={() => {
                                setClassroomFilter('unassigned');
                                visitWithFilters({ classroom_id: 'unassigned', page: 1 });
                            }}
                            className="shrink-0 rounded-full bg-[#0E4D45] px-4 py-1.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                        >
                            Tampilkan Tanpa Kelas ({unassignedCount})
                        </button>
                    </div>
                )}

                <form
                    onSubmit={handleFilterSubmit}
                    className="card-surface flex flex-col gap-3 p-4 sm:flex-row sm:items-center"
                >
                    <div className="relative flex-1">
                        <Search className="pointer-events-none absolute top-2.5 left-3.5 h-4 w-4 text-slate-400" />
                        <input
                            type="text"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                            placeholder="Cari nama mahasiswa atau NIM..."
                            className="block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] py-2 pr-3 pl-10 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                    </div>

                    <select
                        aria-label="Filter berdasarkan kelas"
                        value={classroomFilter}
                        onChange={(e) => {
                            const val = e.target.value;
                            setClassroomFilter(val);
                            visitWithFilters({ classroom_id: val, page: 1 });
                        }}
                        className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                    >
                        <option value="">Semua Kelas</option>
                        <option value="unassigned">
                            Tanpa Kelas{unassignedCount > 0 ? ` (${unassignedCount})` : ''}
                        </option>
                        {classes.map((c) => (
                            <option key={c.id} value={String(c.id)}>
                                {c.code} — {c.study_program}
                            </option>
                        ))}
                    </select>

                    <select
                        aria-label="Jumlah data per halaman"
                        value={perPage}
                        onChange={(e) => {
                            const val = e.target.value;
                            setPerPage(val);
                            visitWithFilters({ per_page: val, page: 1 });
                        }}
                        className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                    >
                        <option value="10">10 / hal</option>
                        <option value="15">15 / hal</option>
                        <option value="25">25 / hal</option>
                        <option value="50">50 / hal</option>
                    </select>

                    <button
                        type="submit"
                        className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                    >
                        Cari
                    </button>
                </form>

                <section className="card-surface overflow-hidden">
                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#EEF2EF] px-6 py-4">
                        <div className="flex items-center gap-2.5">
                            <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                                <Users className="h-4 w-4" />
                            </span>
                            <div>
                                <h2 className="text-sm font-semibold text-[#112420]">
                                    Daftar Mahasiswa ({pagination.total})
                                </h2>
                                <p className="text-xs text-slate-500">
                                    {pagination.total > 0
                                        ? `Menampilkan ${pagination.from}–${pagination.to} dari ${pagination.total} mahasiswa`
                                        : 'Tidak ada data yang cocok dengan filter saat ini.'}
                                </p>
                            </div>
                        </div>

                        {selectedIds.length > 0 && (
                            <div className="flex flex-wrap items-center gap-2 rounded-full border border-[#0E4D45]/25 bg-[#ECF2F0] px-3.5 py-1.5 text-xs">
                                <span className="font-semibold text-[#0E4D45]">
                                    {selectedIds.length} mahasiswa dipilih
                                </span>
                                <button
                                    type="button"
                                    onClick={() => {
                                        if (classes[0] && bulkClassId === '0') {
                                            setBulkClassId(String(classes[0].id));
                                        }
                                        setShowBulkModal(true);
                                    }}
                                    className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-3.5 py-1 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                >
                                    <ArrowRightLeft className="h-3 w-3" />
                                    <span>Pindahkan ke Kelas</span>
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setSelectedIds([])}
                                    className="rounded-full px-2 py-1 text-[11px] font-semibold text-slate-600 hover:text-[#112420]"
                                >
                                    Batal
                                </button>
                            </div>
                        )}
                    </div>

                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-[#EEF2EF] text-sm">
                            <thead className="bg-[#FAFBF9] text-left text-xs font-semibold text-slate-500">
                                <tr>
                                    <th className="w-11 px-5 py-3">
                                        <input
                                            type="checkbox"
                                            aria-label="Pilih semua mahasiswa di halaman ini"
                                            checked={allOnPageSelected}
                                            onChange={toggleSelectAll}
                                            className="h-4 w-4 cursor-pointer rounded border-slate-300 accent-[#0E4D45]"
                                        />
                                    </th>
                                    <th className="px-4 py-3">NIM</th>
                                    <th className="px-4 py-3">Nama Lengkap</th>
                                    <th className="px-4 py-3">Kelas</th>
                                    <th className="px-4 py-3">Password</th>
                                    <th className="px-4 py-3">Login Terakhir</th>
                                    <th className="px-6 py-3 text-right">Aksi</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[#F0F4F2]">
                                {students.length === 0 ? (
                                    <tr>
                                        <td colSpan={7} className="px-6 py-12 text-center text-xs text-slate-500">
                                            Belum ada mahasiswa yang cocok dengan filter ini.
                                        </td>
                                    </tr>
                                ) : (
                                    students.map((st) => {
                                        const checked = selectedIds.includes(st.id);
                                        return (
                                        <tr
                                            key={st.id}
                                            className={checked ? 'bg-[#ECF2F0]/45' : 'hover:bg-[#F5F6F1]/70'}
                                        >
                                            <td className="w-11 px-5 py-3.5">
                                                <input
                                                    type="checkbox"
                                                    aria-label={`Pilih ${st.name}`}
                                                    checked={checked}
                                                    onChange={() => toggleSelectOne(st.id)}
                                                    className="h-4 w-4 cursor-pointer rounded border-slate-300 accent-[#0E4D45]"
                                                />
                                            </td>
                                            <td className="px-4 py-3.5 font-mono text-xs font-semibold text-[#0E4D45]">
                                                {st.nim ?? st.username}
                                            </td>
                                            <td className="px-4 py-3.5 font-medium text-[#112420]">
                                                {st.name}
                                            </td>
                                            <td className="px-4 py-3.5">
                                                {st.classroom_id && st.classroom_code ? (
                                                    <Link
                                                        href={`/admin/classes/${st.classroom_id}`}
                                                        className="inline-flex rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[11px] font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                                    >
                                                        {st.classroom_code}
                                                    </Link>
                                                ) : (
                                                    <span className="inline-flex rounded-full bg-amber-50 px-2.5 py-0.5 text-[11px] font-semibold text-amber-800 border border-amber-200">
                                                        Tanpa Kelas
                                                    </span>
                                                )}
                                            </td>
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
                                                        onClick={() => openEditModal(st)}
                                                        title="Edit / Pindah Kelas"
                                                        className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] px-3 py-1 text-[11px] font-semibold text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                    >
                                                        <Pencil className="h-3 w-3" /> Edit
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setResetTarget(st)}
                                                        title="Reset Password ke NIM"
                                                        className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] px-3 py-1 text-[11px] font-semibold text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                    >
                                                        <KeyRound className="h-3 w-3" /> Reset
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setDeleteTarget(st)}
                                                        title="Hapus Mahasiswa"
                                                        className="rounded-full p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600"
                                                    >
                                                        <Trash2 className="h-3.5 w-3.5" />
                                                    </button>
                                                </div>
                                            </td>
                                        </tr>
                                        );
                                    })
                                )}
                            </tbody>
                        </table>
                    </div>

                    {pagination.last_page > 1 && (
                        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[#EEF2EF] bg-[#FAFBF9] px-6 py-3.5 text-xs">
                            <span className="text-slate-500 tabular-nums">
                                Halaman <strong>{pagination.current_page}</strong> dari{' '}
                                <strong>{pagination.last_page}</strong>
                            </span>
                            <div className="flex items-center gap-1.5">
                                <button
                                    type="button"
                                    disabled={pagination.current_page <= 1}
                                    onClick={() => visitWithFilters({ page: pagination.current_page - 1 })}
                                    className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1.5 font-semibold text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45] disabled:cursor-not-allowed disabled:opacity-40"
                                >
                                    <ChevronLeft className="h-3.5 w-3.5" />
                                    <span>Sebelumnya</span>
                                </button>
                                {pageNumbers.map((p) => (
                                    <button
                                        key={p}
                                        type="button"
                                        onClick={() => visitWithFilters({ page: p })}
                                        className={`flex h-8 w-8 items-center justify-center rounded-full font-mono text-xs font-semibold transition-colors ${
                                            p === pagination.current_page
                                                ? 'bg-[#0E4D45] text-white'
                                                : 'border border-[#DCE4E0] bg-white text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45]'
                                        }`}
                                    >
                                        {p}
                                    </button>
                                ))}
                                <button
                                    type="button"
                                    disabled={pagination.current_page >= pagination.last_page}
                                    onClick={() => visitWithFilters({ page: pagination.current_page + 1 })}
                                    className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1.5 font-semibold text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45] disabled:cursor-not-allowed disabled:opacity-40"
                                >
                                    <span>Berikutnya</span>
                                    <ChevronRight className="h-3.5 w-3.5" />
                                </button>
                            </div>
                        </div>
                    )}
                </section>
            </div>

            <Modal
                open={showCreate}
                onClose={() => setShowCreate(false)}
                title="Tambah Mahasiswa Baru"
                subtitle="Password awal otomatis diset sama dengan NIM mahasiswa."
                maxWidth="sm"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <UserPlus className="h-5 w-5" />
                    </span>
                }
            >
                <form onSubmit={handleCreateSubmit} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">NIM</label>
                        <input
                            type="text"
                            required
                            value={createNIM}
                            onChange={(e) => setCreateNIM(e.target.value.toUpperCase())}
                            placeholder="Contoh: AK240099"
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 font-mono text-sm uppercase focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                        {errors.nim && <p className="mt-1 text-xs text-red-600">{errors.nim}</p>}
                    </div>
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Nama Lengkap</label>
                        <input
                            type="text"
                            required
                            value={createName}
                            onChange={(e) => setCreateName(e.target.value)}
                            placeholder="Nama lengkap mahasiswa..."
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                    </div>
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Kelas</label>
                        <select
                            value={createClassId}
                            onChange={(e) => setCreateClassId(e.target.value)}
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        >
                            <option value="0">Tanpa Kelas</option>
                            {classes.map((c) => (
                                <option key={c.id} value={String(c.id)}>
                                    {c.code} — {c.study_program}
                                </option>
                            ))}
                        </select>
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
                            disabled={creating}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {creating ? 'Menyimpan...' : 'Simpan Mahasiswa'}
                        </button>
                    </div>
                </form>
            </Modal>

            <Modal
                open={editTarget !== null}
                onClose={() => setEditTarget(null)}
                title="Edit / Pindah Kelas Mahasiswa"
                subtitle={editTarget ? `Akun ${editTarget.name}` : undefined}
                maxWidth="sm"
            >
                <form onSubmit={handleEditSubmit} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">NIM</label>
                        <input
                            type="text"
                            required
                            value={editNIM}
                            onChange={(e) => setEditNIM(e.target.value.toUpperCase())}
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 font-mono text-sm uppercase focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                        {errors.nim && <p className="mt-1 text-xs text-red-600">{errors.nim}</p>}
                    </div>
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Nama Lengkap</label>
                        <input
                            type="text"
                            required
                            value={editName}
                            onChange={(e) => setEditName(e.target.value)}
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                    </div>
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Kelas</label>
                        <select
                            value={editClassId}
                            onChange={(e) => setEditClassId(e.target.value)}
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        >
                            <option value="0">Tanpa Kelas</option>
                            {classes.map((c) => (
                                <option key={c.id} value={String(c.id)}>
                                    {c.code} — {c.study_program}
                                </option>
                            ))}
                        </select>
                    </div>
                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setEditTarget(null)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={savingEdit}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {savingEdit ? 'Menyimpan...' : 'Simpan Perubahan'}
                        </button>
                    </div>
                </form>
            </Modal>

            <Modal
                open={showBulkModal}
                onClose={() => setShowBulkModal(false)}
                title="Pindahkan Mahasiswa ke Kelas"
                subtitle={`${selectedIds.length} mahasiswa terpilih akan dipindahkan sekaligus ke kelas tujuan.`}
                maxWidth="sm"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <ArrowRightLeft className="h-5 w-5" />
                    </span>
                }
            >
                <form onSubmit={handleBulkAssignSubmit} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">
                            Pilih Kelas Tujuan
                        </label>
                        <select
                            value={bulkClassId}
                            onChange={(e) => setBulkClassId(e.target.value)}
                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        >
                            {classes.map((c) => (
                                <option key={c.id} value={String(c.id)}>
                                    {c.code} — {c.study_program}
                                </option>
                            ))}
                            <option value="0">Tanpa Kelas (Keluarkan dari Kelas)</option>
                        </select>
                        {errors.classroom_id && (
                            <p className="mt-1 text-xs text-red-600">{errors.classroom_id}</p>
                        )}
                    </div>
                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setShowBulkModal(false)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={bulkSubmitting}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {bulkSubmitting
                                ? 'Memindahkan...'
                                : `Pindahkan ${selectedIds.length} Mahasiswa`}
                        </button>
                    </div>
                </form>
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
                        ? `Password akun ${resetTarget.name} akan dikembalikan ke NIM (${resetTarget.nim ?? resetTarget.username}).`
                        : ''
                }
                confirmLabel="Ya, Reset Password"
            />

            <Modal
                open={showBulkModal}
                onClose={() => setShowBulkModal(false)}
                title="Pindahkan Mahasiswa ke Kelas"
                subtitle={`${selectedIds.length} mahasiswa terpilih akan dipindahkan sekaligus ke kelas tujuan.`}
                maxWidth="sm"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <ArrowRightLeft className="h-5 w-5" />
                    </span>
                }
            >
                <form onSubmit={handleBulkAssignSubmit} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">
                            Pilih Kelas Tujuan
                        </label>
                        <select
                            value={bulkClassId}
                            onChange={(e) => setBulkClassId(e.target.value)}
                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        >
                            {classes.map((c) => (
                                <option key={c.id} value={String(c.id)}>
                                    {c.code} — {c.study_program}
                                </option>
                            ))}
                            <option value="0">Tanpa Kelas (Keluarkan dari Kelas)</option>
                        </select>
                        {errors.classroom_id && (
                            <p className="mt-1 text-xs text-red-600">{errors.classroom_id}</p>
                        )}
                    </div>
                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setShowBulkModal(false)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={bulkSubmitting}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {bulkSubmitting
                                ? 'Memindahkan...'
                                : `Pindahkan ${selectedIds.length} Mahasiswa`}
                        </button>
                    </div>
                </form>
            </Modal>

            <ConfirmModal
                open={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={confirmDeleteStudent}
                processing={processingAction}
                title="Hapus Akun Mahasiswa?"
                description={
                    deleteTarget
                        ? `Akun ${deleteTarget.name} (${deleteTarget.nim ?? deleteTarget.username}) beserta seluruh progres dan kuisnya akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Akun"
            />
        </AppLayout>
    );
}
