import { Form, Link } from '@inertiajs/react';
import { ArrowLeft, ImagePlus, Sparkles } from 'lucide-react';
import { type ChangeEvent, useEffect, useState } from 'react';

import { AppLayout } from '../../layouts/AppLayout';

interface CourseOpt {
    id: number;
    title: string;
}

interface ChapterOpt {
    id: number;
    course_id: number;
    meeting_number: number;
    title: string;
}

export default function ShowcasesCreate({
    courses,
    chapters = [],
}: {
    courses: CourseOpt[];
    chapters?: ChapterOpt[];
}) {
    const [selectedCourseId, setSelectedCourseId] = useState<string>(courses[0] ? String(courses[0].id) : '');
    const [previewUrl, setPreviewUrl] = useState<string | null>(null);
    const [fileName, setFileName] = useState<string>('');

    const courseChapters = chapters.filter((ch) => String(ch.course_id) === selectedCourseId);

    useEffect(() => {
        return () => {
            if (previewUrl) URL.revokeObjectURL(previewUrl);
        };
    }, [previewUrl]);

    function handleFileChange(e: ChangeEvent<HTMLInputElement>) {
        const file = e.target.files?.[0] ?? null;
        if (previewUrl) URL.revokeObjectURL(previewUrl);
        if (file) {
            setPreviewUrl(URL.createObjectURL(file));
            setFileName(file.name);
        } else {
            setPreviewUrl(null);
            setFileName('');
        }
    }

    return (
        <AppLayout
            heroEyebrow="Portofolio Mahasiswa"
            heroTitle="Kirim Karya ke Showcase"
            heroActions={
                <Link
                    href="/showcases"
                    className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Kembali ke Galeri</span>
                </Link>
            }
        >
            <div className="mx-auto max-w-2xl">
                <div className="card-surface animate-card stagger-1 p-7">
                    <div className="flex items-center gap-3">
                        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                            <Sparkles className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">Detail Karya Praktik / Proyek</h2>
                            <p className="text-xs text-slate-500">
                                Cukup unggah screenshot hasil tampilan karya Anda dari Live Playground atau browser. Link Demo &amp; GitHub bersifat opsional.
                            </p>
                        </div>
                    </div>

                    <Form action="/showcases" method="post" className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label htmlFor="thumbnail" className="block text-xs font-semibold text-slate-700">
                                        Gambar / Screenshot Hasil Karya * (JPG, PNG, WebP · maks. 2 MB)
                                    </label>
                                    <label
                                        htmlFor="thumbnail"
                                        className="mt-1.5 flex cursor-pointer flex-col items-center justify-center overflow-hidden rounded-2xl border-2 border-dashed border-[#DCE4E0] bg-[#FAFBF9] p-4 text-center transition-colors hover:border-[#0E4D45]"
                                    >
                                        {previewUrl ? (
                                            <div className="w-full space-y-2">
                                                <img
                                                    src={previewUrl}
                                                    alt="Pratinjau gambar karya"
                                                    className="mx-auto max-h-64 rounded-xl object-contain"
                                                />
                                                <p className="text-xs font-medium text-[#0E4D45]">
                                                    {fileName} · klik untuk ganti gambar
                                                </p>
                                            </div>
                                        ) : (
                                            <div className="py-4">
                                                <ImagePlus className="mx-auto h-8 w-8 text-[#0E4D45]/70" />
                                                <p className="mt-2 text-xs font-semibold text-[#112420]">
                                                    Klik untuk memilih screenshot hasil karya Anda
                                                </p>
                                                <p className="mt-0.5 text-[11px] text-slate-500">
                                                    Format JPG, PNG, atau WebP (maksimal 2 MB)
                                                </p>
                                            </div>
                                        )}
                                        <input
                                            id="thumbnail"
                                            name="thumbnail"
                                            type="file"
                                            required
                                            accept="image/jpeg,image/png,image/webp"
                                            onChange={handleFileChange}
                                            className="sr-only"
                                        />
                                    </label>
                                    {errors.thumbnail && <p className="mt-1 text-xs text-red-600">{errors.thumbnail}</p>}
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="course_id" className="block text-xs font-semibold text-slate-700">
                                            Mata Kuliah
                                        </label>
                                        <select
                                            id="course_id"
                                            name="course_id"
                                            required
                                            value={selectedCourseId}
                                            onChange={(e) => setSelectedCourseId(e.target.value)}
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        >
                                            {courses.map((c) => (
                                                <option key={c.id} value={c.id}>
                                                    {c.title}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <div>
                                        <label htmlFor="chapter_id" className="block text-xs font-semibold text-slate-700">
                                            Pertemuan Praktik
                                        </label>
                                        <select
                                            id="chapter_id"
                                            name="chapter_id"
                                            required={courseChapters.length > 0}
                                            defaultValue={courseChapters[0]?.id ?? ''}
                                            key={selectedCourseId}
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        >
                                            {courseChapters.length === 0 ? (
                                                <option value="">Umum / Tanpa Pertemuan</option>
                                            ) : (
                                                courseChapters.map((ch) => (
                                                    <option key={ch.id} value={ch.id}>
                                                        Pertemuan {ch.meeting_number} — {ch.title}
                                                    </option>
                                                ))
                                            )}
                                        </select>
                                        {errors.chapter_id && <p className="mt-1 text-xs text-red-600">{errors.chapter_id}</p>}
                                    </div>
                                </div>

                                <div>
                                    <label htmlFor="project_type" className="block text-xs font-semibold text-slate-700">
                                        Jenis Karya
                                    </label>
                                    <select
                                        id="project_type"
                                        name="project_type"
                                        defaultValue="practice"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    >
                                        <option value="practice">Latihan Mandiri / Praktik Pertemuan</option>
                                        <option value="uts">Mini Project UTS</option>
                                        <option value="uas">Proyek Akhir UAS</option>
                                    </select>
                                </div>

                                <div>
                                    <label htmlFor="title" className="block text-xs font-semibold text-slate-700">
                                        Judul Karya *
                                    </label>
                                    <input
                                        id="title"
                                        name="title"
                                        type="text"
                                        required
                                        placeholder="Contoh: Kartu Profil Modern Pertemuan 9 — NIM 24010001"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.title && <p className="mt-1 text-xs text-red-600">{errors.title}</p>}
                                </div>

                                <div>
                                    <label htmlFor="description" className="block text-xs font-semibold text-slate-700">
                                        Deskripsi Singkat &amp; Modifikasi yang Dibuat *
                                    </label>
                                    <textarea
                                        id="description"
                                        name="description"
                                        rows={3}
                                        required
                                        placeholder="Jelaskan singkat karya yang dibuat, warna tema sesuai NIM, atau fitur yang ditambahkan..."
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.description && <p className="mt-1 text-xs text-red-600">{errors.description}</p>}
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="tech_tags" className="block text-xs font-semibold text-slate-700">
                                            Tag Materi (opsional, pisahkan koma)
                                        </label>
                                        <input
                                            id="tech_tags"
                                            name="tech_tags"
                                            type="text"
                                            placeholder="HTML, CSS Flexbox, Responsive"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                    </div>
                                    <div>
                                        <label htmlFor="team_members" className="block text-xs font-semibold text-slate-700">
                                            Anggota Tim (Opsional)
                                        </label>
                                        <input
                                            id="team_members"
                                            name="team_members"
                                            type="text"
                                            placeholder="Kosongkan jika tugas individu"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                    </div>
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="demo_url" className="block text-xs font-semibold text-slate-700">
                                            URL Live Demo (Opsional)
                                        </label>
                                        <input
                                            id="demo_url"
                                            name="demo_url"
                                            type="url"
                                            placeholder="Kosongkan jika hanya kirim gambar"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                        {errors.demo_url && <p className="mt-1 text-xs text-red-600">{errors.demo_url}</p>}
                                    </div>
                                    <div>
                                        <label htmlFor="repo_url" className="block text-xs font-semibold text-slate-700">
                                            URL Repository GitHub (Opsional)
                                        </label>
                                        <input
                                            id="repo_url"
                                            name="repo_url"
                                            type="url"
                                            placeholder="Kosongkan jika hanya kirim gambar"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                        {errors.repo_url && <p className="mt-1 text-xs text-red-600">{errors.repo_url}</p>}
                                    </div>
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-60"
                                >
                                    {processing ? 'Mengirim Karya...' : 'Publikasikan ke Showcase'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </AppLayout>
    );
}
