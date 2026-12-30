import { Form, Link } from '@inertiajs/react';
import { ArrowLeft, Sparkles } from 'lucide-react';

import { AppLayout } from '../../layouts/AppLayout';

interface CourseOpt {
    id: number;
    title: string;
}

export default function ShowcasesCreate({ courses }: { courses: CourseOpt[] }) {
    return (
        <AppLayout
            heroEyebrow="Portofolio Mahasiswa"
            heroTitle="Kirim Proyek ke Showcase"
            heroActions={
                <Link
                    href="/showcases"
                    className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white"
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
                            <h2 className="text-base font-semibold text-[#112420]">Detail Proyek Web</h2>
                            <p className="text-xs text-slate-500">
                                Cantumkan tautan aplikasi yang sudah online (Vercel / Netlify / GitHub Pages) &amp; repositori GitHub.
                            </p>
                        </div>
                    </div>

                    <Form action="/showcases" method="post" className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="course_id" className="block text-xs font-semibold text-slate-700">
                                            Mata Kuliah
                                        </label>
                                        <select
                                            id="course_id"
                                            name="course_id"
                                            required
                                            defaultValue={courses[0]?.id ?? ''}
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
                                        <label htmlFor="project_type" className="block text-xs font-semibold text-slate-700">
                                            Jenis Proyek
                                        </label>
                                        <select
                                            id="project_type"
                                            name="project_type"
                                            defaultValue="uas"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        >
                                            <option value="uas">Proyek Akhir UAS</option>
                                            <option value="uts">Mini Project UTS</option>
                                            <option value="practice">Latihan Mandiri</option>
                                        </select>
                                    </div>
                                </div>

                                <div>
                                    <label htmlFor="title" className="block text-xs font-semibold text-slate-700">
                                        Judul Proyek
                                    </label>
                                    <input
                                        id="title"
                                        name="title"
                                        type="text"
                                        required
                                        placeholder="Contoh: Portal Katalog UMKM Kopi Toraja"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.title && <p className="mt-1 text-xs text-red-600">{errors.title}</p>}
                                </div>

                                <div>
                                    <label htmlFor="description" className="block text-xs font-semibold text-slate-700">
                                        Deskripsi Singkat &amp; Fitur Utama
                                    </label>
                                    <textarea
                                        id="description"
                                        name="description"
                                        rows={3}
                                        required
                                        placeholder="Jelaskan masalah yang diselesaikan dan fitur yang dibangun..."
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.description && <p className="mt-1 text-xs text-red-600">{errors.description}</p>}
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="demo_url" className="block text-xs font-semibold text-slate-700">
                                            URL Live Demo
                                        </label>
                                        <input
                                            id="demo_url"
                                            name="demo_url"
                                            type="url"
                                            required
                                            placeholder="https://proyek-anda.vercel.app"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                        {errors.demo_url && <p className="mt-1 text-xs text-red-600">{errors.demo_url}</p>}
                                    </div>
                                    <div>
                                        <label htmlFor="repo_url" className="block text-xs font-semibold text-slate-700">
                                            URL Repository GitHub
                                        </label>
                                        <input
                                            id="repo_url"
                                            name="repo_url"
                                            type="url"
                                            required
                                            placeholder="https://github.com/username/repo"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                        {errors.repo_url && <p className="mt-1 text-xs text-red-600">{errors.repo_url}</p>}
                                    </div>
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="tech_tags" className="block text-xs font-semibold text-slate-700">
                                            Teknologi (pisahkan koma)
                                        </label>
                                        <input
                                            id="tech_tags"
                                            name="tech_tags"
                                            type="text"
                                            placeholder="React, Tailwind CSS, REST API"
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
                                            placeholder="Budi (24010010), Citra (24010011)"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                    </div>
                                </div>

                                <div>
                                    <label htmlFor="thumbnail" className="block text-xs font-semibold text-slate-700">
                                        Thumbnail / Screenshot (JPG, PNG, WebP · maks. 2 MB)
                                    </label>
                                    <input
                                        id="thumbnail"
                                        name="thumbnail"
                                        type="file"
                                        accept="image/jpeg,image/png,image/webp"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-xs"
                                    />
                                    {errors.thumbnail && <p className="mt-1 text-xs text-red-600">{errors.thumbnail}</p>}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-60"
                                >
                                    {processing ? 'Mengirim Proyek...' : 'Publikasikan ke Showcase'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </AppLayout>
    );
}
