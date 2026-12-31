import { Link, router, usePage } from '@inertiajs/react';
import { Code2, ExternalLink, Maximize2, Plus, Search, Sparkles, Trash2 } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { ConfirmModal } from '../../components/ConfirmModal';
import { Modal } from '../../components/Modal';
import { StatusBadge } from '../../components/StatusBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { Classroom, SharedPageProps } from '../../types/app';

interface ShowcaseRow {
    id: number;
    user_id: number;
    student_name: string;
    student_nim: string | null;
    classroom_id: number;
    classroom_code: string;
    course_id: number;
    course_title: string;
    chapter_id: number | null;
    meeting_number: number | null;
    chapter_title: string | null;
    project_type: string;
    title: string;
    description: string;
    team_members: string | null;
    demo_url: string;
    repo_url: string;
    thumbnail_path: string | null;
    tech_tags: string;
    status: string;
    lecturer_feedback: string | null;
}

interface Props {
    showcases: ShowcaseRow[];
    classes: Classroom[];
    meeting_numbers?: number[];
    filters: { classroom_id: number; meeting_number?: number; status: string; q: string };
}

function parseTags(raw: string): string[] {
    try {
        const parsed = JSON.parse(raw) as unknown;
        return Array.isArray(parsed) ? parsed.filter((x): x is string => typeof x === 'string') : [];
    } catch {
        return [];
    }
}

export default function ShowcasesIndex({ showcases, classes, meeting_numbers = [], filters }: Props) {
    const user = usePage<SharedPageProps>().props.auth.user;
    const isLecturer = user?.role === 'lecturer';

    const [q, setQ] = useState(filters.q ?? '');
    const [classroomID, setClassroomID] = useState(filters.classroom_id ? String(filters.classroom_id) : '');
    const [meetingNumber, setMeetingNumber] = useState(filters.meeting_number ? String(filters.meeting_number) : '');
    const [status, setStatus] = useState(filters.status ?? '');
    const [reviewTarget, setReviewTarget] = useState<ShowcaseRow | null>(null);
    const [reviewStatus, setReviewStatus] = useState('approved');
    const [reviewFeedback, setReviewFeedback] = useState('');
    const [savingReview, setSavingReview] = useState(false);
    const [deleteTarget, setDeleteTarget] = useState<ShowcaseRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [zoomTarget, setZoomTarget] = useState<ShowcaseRow | null>(null);

    function applyFilter(e: FormEvent) {
        e.preventDefault();
        router.get(
            '/showcases',
            {
                q: q || undefined,
                classroom_id: classroomID || undefined,
                meeting_number: meetingNumber || undefined,
                status: status || undefined,
            },
            { preserveState: true, replace: true },
        );
    }

    function submitReview(e: FormEvent) {
        e.preventDefault();
        if (!reviewTarget) return;
        setSavingReview(true);
        router.put(
            `/showcases/${reviewTarget.id}/review`,
            { status: reviewStatus, lecturer_feedback: reviewFeedback },
            {
                preserveScroll: true,
                onSuccess: () => setReviewTarget(null),
                onFinish: () => setSavingReview(false),
            },
        );
    }

    function confirmDelete() {
        if (!deleteTarget) return;
        setDeleting(true);
        router.delete(`/showcases/${deleteTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setDeleteTarget(null);
            },
        });
    }

    return (
        <AppLayout
            heroEyebrow={isLecturer ? 'Kurasi & Penilaian Proyek Mahasiswa' : `Galeri Proyek · Kelas ${user?.classroom_code ?? ''}`}
            heroTitle="Showcase Proyek Web"
            heroActions={
                !isLecturer ? (
                    <Link
                        href="/showcases/create"
                        className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        <span>Kirim Proyek Baru</span>
                    </Link>
                ) : undefined
            }
        >
            <form onSubmit={applyFilter} className="card-surface mb-6 flex flex-col gap-3 p-4 sm:flex-row">
                <div className="relative flex-1">
                    <Search className="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
                    <input
                        type="text"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        placeholder="Cari judul proyek, nama mahasiswa, atau NIM..."
                        className="block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] py-2 pr-3 pl-9 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                    />
                </div>
                {isLecturer && (
                    <select
                        value={classroomID}
                        onChange={(e) => setClassroomID(e.target.value)}
                        className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                    >
                        <option value="">Semua Kelas</option>
                        {classes.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.code} — {c.study_program}
                            </option>
                        ))}
                    </select>
                )}
                {meeting_numbers.length > 0 && (
                    <select
                        value={meetingNumber}
                        onChange={(e) => setMeetingNumber(e.target.value)}
                        className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                    >
                        <option value="">Semua Pertemuan</option>
                        {meeting_numbers.map((num) => (
                            <option key={num} value={num}>
                                Pertemuan {num}
                            </option>
                        ))}
                    </select>
                )}
                <select
                    value={status}
                    onChange={(e) => setStatus(e.target.value)}
                    className="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                >
                    <option value="">Semua Status</option>
                    <option value="submitted">Menunggu Review</option>
                    <option value="approved">Disetujui</option>
                    <option value="featured">Pilihan Terbaik</option>
                    <option value="revision">Perlu Revisi</option>
                </select>
                <button
                    type="submit"
                    className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                >
                    Filter
                </button>
            </form>

            {showcases.length === 0 ? (
                <div className="card-surface p-12 text-center">
                    <Sparkles className="mx-auto h-10 w-10 text-[#0E4D45]/40" />
                    <h2 className="mt-3 text-base font-semibold text-[#112420]">Belum Ada Proyek Showcase</h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Screenshot hasil praktik Live Playground, latihan mandiri, maupun proyek akhir mahasiswa akan tampil di sini.
                    </p>
                </div>
            ) : (
                <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
                    {showcases.map((sc) => {
                        const tags = parseTags(sc.tech_tags);
                        const canDelete = isLecturer || sc.user_id === user?.id;
                        return (
                            <article key={sc.id} className="card-surface flex flex-col overflow-hidden">
                                <div className="relative aspect-[16/10] bg-gradient-to-br from-[#0E4D45]/10 to-[#ECF2F0]">
                                    {sc.thumbnail_path ? (
                                        <button
                                            type="button"
                                            onClick={() => setZoomTarget(sc)}
                                            title="Klik untuk memperbesar gambar"
                                            className="group relative block h-full w-full cursor-zoom-in overflow-hidden"
                                        >
                                            <img
                                                src={`/showcases/${sc.id}/thumbnail`}
                                                alt={sc.title}
                                                className="h-full w-full object-cover transition-transform duration-200 group-hover:scale-[1.03]"
                                            />
                                            <span className="absolute right-3 bottom-3 inline-flex items-center gap-1 rounded-full bg-black/60 px-2.5 py-1 text-[10px] font-semibold text-white opacity-0 transition-opacity group-hover:opacity-100">
                                                <Maximize2 className="h-3 w-3" />
                                                <span>Perbesar</span>
                                            </span>
                                        </button>
                                    ) : (
                                        <div className="flex h-full items-center justify-center text-xs font-semibold text-[#0E4D45]/60">
                                            {sc.course_title}
                                        </div>
                                    )}
                                    <div className="pointer-events-none absolute top-3 right-3">
                                        <StatusBadge status={sc.status} />
                                    </div>
                                </div>

                                <div className="flex flex-1 flex-col p-5">
                                    <div className="flex flex-wrap items-center gap-1.5">
                                        <StatusBadge status={sc.classroom_code} label={sc.classroom_code} />
                                        {sc.meeting_number !== null && sc.meeting_number !== undefined && (
                                            <span className="rounded-full bg-[#0E4D45] px-2.5 py-0.5 font-mono text-[10px] font-bold text-white">
                                                Pertemuan {sc.meeting_number}
                                            </span>
                                        )}
                                        <StatusBadge status={sc.project_type} />
                                    </div>
                                    <h3 className="mt-3 text-base font-semibold text-[#112420]">{sc.title}</h3>
                                    <p className="mt-1 line-clamp-2 text-xs text-slate-600">{sc.description}</p>
                                    <p className="mt-2.5 text-xs font-medium text-slate-500">
                                        {sc.student_name}{' '}
                                        {sc.student_nim && <span className="font-mono">({sc.student_nim})</span>}
                                    </p>
                                    {sc.team_members && (
                                        <p className="mt-0.5 text-[11px] text-slate-400">Tim: {sc.team_members}</p>
                                    )}

                                    {tags.length > 0 && (
                                        <div className="mt-3 flex flex-wrap gap-1.5">
                                            {tags.map((t) => (
                                                <span
                                                    key={t}
                                                    className="rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[10px] font-semibold text-[#0E4D45]"
                                                >
                                                    {t}
                                                </span>
                                            ))}
                                        </div>
                                    )}

                                    {sc.lecturer_feedback && (
                                        <div className="mt-3 rounded-xl border border-[#E7C663] bg-[#FDF6DC] px-3 py-2 text-[11px] text-[#4A3A08]">
                                            <strong>Catatan Dosen:</strong> {sc.lecturer_feedback}
                                        </div>
                                    )}

                                    <div className="mt-auto flex flex-wrap items-center gap-2 pt-4">
                                        {sc.thumbnail_path && (
                                            <button
                                                type="button"
                                                onClick={() => setZoomTarget(sc)}
                                                className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-3.5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                            >
                                                <Maximize2 className="h-3.5 w-3.5" />
                                                <span>Lihat Gambar</span>
                                            </button>
                                        )}
                                        {sc.demo_url && (
                                            <a
                                                href={sc.demo_url}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] px-3.5 py-2 text-xs font-semibold text-[#0E4D45] hover:bg-[#ECF2F0]"
                                            >
                                                <ExternalLink className="h-3.5 w-3.5" />
                                                <span>Live Demo</span>
                                            </a>
                                        )}
                                        {sc.repo_url && (
                                            <a
                                                href={sc.repo_url}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] px-3.5 py-2 text-xs font-semibold text-[#112420] hover:bg-[#FAFBF9]"
                                            >
                                                <Code2 className="h-3.5 w-3.5" />
                                                <span>GitHub</span>
                                            </a>
                                        )}
                                        {isLecturer && (
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setReviewTarget(sc);
                                                    setReviewStatus(sc.status);
                                                    setReviewFeedback(sc.lecturer_feedback ?? '');
                                                }}
                                                className="ml-auto rounded-full bg-[#ECF2F0] px-3 py-1.5 text-xs font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                            >
                                                Review
                                            </button>
                                        )}
                                        {canDelete && (
                                            <button
                                                type="button"
                                                onClick={() => setDeleteTarget(sc)}
                                                title="Hapus"
                                                className="rounded-full p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600"
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </button>
                                        )}
                                    </div>
                                </div>
                            </article>
                        );
                    })}
                </div>
            )}

            <Modal
                open={reviewTarget !== null}
                onClose={() => setReviewTarget(null)}
                title={reviewTarget ? `Review Showcase — ${reviewTarget.title}` : 'Review Showcase'}
                subtitle={
                    reviewTarget
                        ? `${reviewTarget.student_name} (${reviewTarget.classroom_code} · ${reviewTarget.course_title})`
                        : undefined
                }
                maxWidth="sm"
            >
                <form onSubmit={submitReview} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Status Kurasi</label>
                        <select
                            value={reviewStatus}
                            onChange={(e) => setReviewStatus(e.target.value)}
                            className="mt-1 w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        >
                            <option value="approved">Disetujui</option>
                            <option value="featured">Pilihan Terbaik (Featured)</option>
                            <option value="revision">Perlu Revisi</option>
                            <option value="submitted">Menunggu Review</option>
                        </select>
                    </div>
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">
                            Catatan Umpan Balik (opsional)
                        </label>
                        <textarea
                            rows={3}
                            value={reviewFeedback}
                            onChange={(e) => setReviewFeedback(e.target.value)}
                            placeholder="Catatan umpan balik untuk mahasiswa..."
                            className="mt-1 w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-xs focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                    </div>
                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setReviewTarget(null)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={savingReview}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {savingReview ? 'Menyimpan...' : 'Simpan Review'}
                        </button>
                    </div>
                </form>
            </Modal>

            <Modal
                open={zoomTarget !== null}
                onClose={() => setZoomTarget(null)}
                title={zoomTarget?.title ?? 'Pratinjau Karya'}
                subtitle={
                    zoomTarget
                        ? `${zoomTarget.student_name}${zoomTarget.student_nim ? ` (${zoomTarget.student_nim})` : ''} · ${zoomTarget.classroom_code}${zoomTarget.meeting_number ? ` · Pertemuan ${zoomTarget.meeting_number}` : ''}`
                        : undefined
                }
                maxWidth="xl"
            >
                {zoomTarget && (
                    <div className="space-y-4">
                        <div className="overflow-hidden rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9]">
                            <img
                                src={`/showcases/${zoomTarget.id}/thumbnail`}
                                alt={zoomTarget.title}
                                className="mx-auto max-h-[70vh] w-full object-contain"
                            />
                        </div>
                        <p className="text-xs leading-relaxed text-slate-600">{zoomTarget.description}</p>
                        <div className="flex flex-wrap items-center justify-end gap-2">
                            {zoomTarget.demo_url && (
                                <a
                                    href={zoomTarget.demo_url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-[#0E4D45] hover:bg-[#ECF2F0]"
                                >
                                    <ExternalLink className="h-3.5 w-3.5" />
                                    <span>Live Demo</span>
                                </a>
                            )}
                            {zoomTarget.repo_url && (
                                <a
                                    href={zoomTarget.repo_url}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-[#112420] hover:bg-[#FAFBF9]"
                                >
                                    <Code2 className="h-3.5 w-3.5" />
                                    <span>GitHub</span>
                                </a>
                            )}
                            <button
                                type="button"
                                onClick={() => setZoomTarget(null)}
                                className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                            >
                                Tutup
                            </button>
                        </div>
                    </div>
                )}
            </Modal>

            <ConfirmModal
                open={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={confirmDelete}
                processing={deleting}
                title="Hapus Showcase?"
                description={
                    deleteTarget
                        ? `Proyek showcase "${deleteTarget.title}" milik ${deleteTarget.student_name} akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Showcase"
            />
        </AppLayout>
    );
}
