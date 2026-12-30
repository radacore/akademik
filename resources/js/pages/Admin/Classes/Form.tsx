import { Form, Link } from '@inertiajs/react';
import { ArrowLeft, GraduationCap } from 'lucide-react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { Classroom } from '../../../types/app';

export default function ClassesForm({ classroom }: { classroom: Classroom | null }) {
    const isEdit = classroom !== null;

    return (
        <AppLayout
            heroEyebrow="Langkah 1 · Manajemen Kelas"
            heroTitle={isEdit ? `Edit Kelas ${classroom.code}` : 'Buat Kelas Baru'}
            heroActions={
                <Link
                    href="/admin/classes"
                    className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white"
                >
                    <ArrowLeft className="h-3.5 w-3.5" />
                    <span>Kembali</span>
                </Link>
            }
        >
            <div className="mx-auto max-w-xl">
                <div className="card-surface animate-card stagger-1 p-7">
                    <div className="flex items-center gap-3">
                        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                            <GraduationCap className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">Identitas Kelas</h2>
                            <p className="text-xs text-slate-500">
                                Setiap kelas memiliki daftar mahasiswa, mata kuliah, dan rekap progres tersendiri.
                            </p>
                        </div>
                    </div>

                    <Form
                        action={isEdit ? `/admin/classes/${classroom.id}` : '/admin/classes'}
                        method={isEdit ? 'put' : 'post'}
                        className="mt-6 space-y-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="code" className="block text-xs font-semibold text-slate-700">
                                            Kode Kelas
                                        </label>
                                        <input
                                            id="code"
                                            name="code"
                                            type="text"
                                            required
                                            defaultValue={classroom?.code ?? ''}
                                            placeholder="Contoh: AK 24 atau AS 25"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                        {errors.code && <p className="mt-1 text-xs text-red-600">{errors.code}</p>}
                                    </div>
                                    <div>
                                        <label htmlFor="cohort_year" className="block text-xs font-semibold text-slate-700">
                                            Tahun Angkatan
                                        </label>
                                        <input
                                            id="cohort_year"
                                            name="cohort_year"
                                            type="number"
                                            required
                                            min={2015}
                                            max={2040}
                                            defaultValue={classroom?.cohort_year ?? 2025}
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                    </div>
                                </div>

                                <div>
                                    <label htmlFor="name" className="block text-xs font-semibold text-slate-700">
                                        Nama Kelas
                                    </label>
                                    <input
                                        id="name"
                                        name="name"
                                        type="text"
                                        required
                                        defaultValue={classroom?.name ?? ''}
                                        placeholder="Contoh: Kelas AK 24"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                    />
                                    {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div>
                                        <label htmlFor="study_program" className="block text-xs font-semibold text-slate-700">
                                            Program Studi
                                        </label>
                                        <input
                                            id="study_program"
                                            name="study_program"
                                            type="text"
                                            required
                                            defaultValue={classroom?.study_program ?? ''}
                                            placeholder="Ilmu Komputer / Sistem Informasi"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                    </div>
                                    <div>
                                        <label htmlFor="academic_term" className="block text-xs font-semibold text-slate-700">
                                            Periode / Semester
                                        </label>
                                        <input
                                            id="academic_term"
                                            name="academic_term"
                                            type="text"
                                            required
                                            defaultValue={classroom?.academic_term ?? '2026/2027 Ganjil'}
                                            placeholder="2026/2027 Ganjil"
                                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                        />
                                    </div>
                                </div>

                                {isEdit && (
                                    <label className="flex items-center gap-2 text-xs text-slate-600">
                                        <input
                                            type="checkbox"
                                            name="is_active"
                                            value="true"
                                            defaultChecked={classroom.is_active}
                                            className="h-4 w-4 rounded border-slate-300 text-[#0E4D45]"
                                        />
                                        <span>Kelas Aktif</span>
                                    </label>
                                )}

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-60"
                                >
                                    {processing ? 'Menyimpan...' : isEdit ? 'Simpan Perubahan' : 'Buat Kelas'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </AppLayout>
    );
}
