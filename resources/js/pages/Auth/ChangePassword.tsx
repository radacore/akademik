import { Form } from '@inertiajs/react';
import { KeyRound } from 'lucide-react';

import { AppLayout } from '../../layouts/AppLayout';

export default function ChangePassword() {
    return (
        <AppLayout
            heroEyebrow="Keamanan Akun"
            heroTitle="Ubah Password"
        >
            <div className="mx-auto max-w-lg">
                <div className="card-surface animate-card stagger-1 p-7">
                    <div className="flex items-center gap-3">
                        <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                            <KeyRound className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">
                                Perbarui Password Pribadi
                            </h2>
                            <p className="text-xs text-slate-500">
                                Gunakan minimal 6 karakter yang tidak mudah ditebak dari NIM Anda.
                            </p>
                        </div>
                    </div>

                    <Form action="/password/change" method="put" className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label htmlFor="current_password" className="block text-xs font-semibold text-slate-700">
                                        Password Saat Ini
                                    </label>
                                    <input
                                        id="current_password"
                                        name="current_password"
                                        type="password"
                                        required
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                                    />
                                    {errors.current_password && (
                                        <p className="mt-1 text-xs font-medium text-red-600">{errors.current_password}</p>
                                    )}
                                </div>

                                <div>
                                    <label htmlFor="new_password" className="block text-xs font-semibold text-slate-700">
                                        Password Baru
                                    </label>
                                    <input
                                        id="new_password"
                                        name="new_password"
                                        type="password"
                                        required
                                        minLength={6}
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                                    />
                                    {errors.new_password && (
                                        <p className="mt-1 text-xs font-medium text-red-600">{errors.new_password}</p>
                                    )}
                                </div>

                                <div>
                                    <label htmlFor="confirm_password" className="block text-xs font-semibold text-slate-700">
                                        Konfirmasi Password Baru
                                    </label>
                                    <input
                                        id="confirm_password"
                                        name="confirm_password"
                                        type="password"
                                        required
                                        minLength={6}
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                                    />
                                    {errors.confirm_password && (
                                        <p className="mt-1 text-xs font-medium text-red-600">{errors.confirm_password}</p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white transition-colors hover:bg-[#0B3E38] disabled:opacity-60"
                                >
                                    {processing ? 'Menyimpan...' : 'Simpan Password Baru'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </AppLayout>
    );
}
