import { Form, Head } from '@inertiajs/react';
import { ChevronDown, ChevronUp, ShieldCheck } from 'lucide-react';
import { useState } from 'react';

const DEMO_ACCOUNTS = [
    { role: 'Dosen Pengampu', username: 'dosen', password: 'password123' },
    { role: 'Mahasiswa AK 24 (Ilkom)', username: '24010001', password: '24010001' },
    { role: 'Mahasiswa AS 25 (SI)', username: '25020001', password: '25020001' },
];

export default function Login() {
    const [showDemo, setShowDemo] = useState(false);

    return (
        <div className="flex min-h-screen flex-col bg-[#F5F6F1]">
            <Head title="Masuk" />
            <div className="bg-gradient-to-br from-[#0E4D45] via-[#0F534A] to-[#0B3F39] px-5 pt-10 pb-28 text-white">
                <div className="animate-hero mx-auto max-w-md text-center">
                    <div className="inline-flex items-center gap-2.5">
                        <svg width="30" height="30" viewBox="0 0 28 28" fill="none" aria-hidden="true">
                            <path d="M4 17.5L10.5 6H17L10.5 17.5H4Z" fill="#B5DFD7" />
                            <path d="M11 22L17.5 10.5H24L17.5 22H11Z" fill="#FFFFFF" />
                        </svg>
                        <span className="text-xl font-semibold tracking-tight">LabWeb</span>
                    </div>
                    <h1 className="mt-4 text-2xl font-semibold tracking-tight text-white">
                        Portal Praktik Mandiri Pemrograman Web
                    </h1>
                    <p className="mt-1.5 text-xs text-white/75">
                        Masuk menggunakan NIM mahasiswa atau akun dosen pengampu.
                    </p>
                </div>
            </div>

            <main className="mx-auto -mt-18 w-full max-w-md flex-1 px-5 pb-12">
                <div className="card-surface animate-card stagger-1 p-7">
                    <div className="flex items-center gap-2.5">
                        <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                            <ShieldCheck className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">Masuk ke Portal</h2>
                            <p className="text-xs text-slate-500">
                                Login pertama mahasiswa memakai NIM sebagai password awal.
                            </p>
                        </div>
                    </div>

                    <Form action="/login" method="post" className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label
                                        htmlFor="username"
                                        className="block text-xs font-semibold text-slate-700"
                                    >
                                        NIM / Username
                                    </label>
                                    <input
                                        id="username"
                                        name="username"
                                        type="text"
                                        autoComplete="username"
                                        required
                                        placeholder="Contoh: 24010001 atau dosen"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm text-[#112420] placeholder:text-slate-400 focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                                    />
                                    {errors.username && (
                                        <p className="mt-1 text-xs font-medium text-red-600">
                                            {errors.username}
                                        </p>
                                    )}
                                </div>

                                <div>
                                    <label
                                        htmlFor="password"
                                        className="block text-xs font-semibold text-slate-700"
                                    >
                                        Password
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        required
                                        placeholder="Masukkan password"
                                        className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm text-[#112420] placeholder:text-slate-400 focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                                    />
                                    {errors.password && (
                                        <p className="mt-1 text-xs font-medium text-red-600">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>

                                <div className="flex items-center gap-2 pt-0.5">
                                    <input
                                        id="remember"
                                        name="remember"
                                        type="checkbox"
                                        value="true"
                                        className="h-4 w-4 rounded border-slate-300 text-[#0E4D45] focus:ring-[#0E4D45]"
                                    />
                                    <label htmlFor="remember" className="text-xs text-slate-600">
                                        Ingat sesi saya di perangkat ini
                                    </label>
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full rounded-full bg-[#0E4D45] px-5 py-3 text-sm font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38] disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? 'Memverifikasi...' : 'Masuk ke Kelas'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>

                <div className="card-surface animate-card stagger-2 mt-4 px-5 py-3.5">
                    <button
                        type="button"
                        onClick={() => setShowDemo((v) => !v)}
                        className="flex w-full items-center justify-between text-xs font-semibold text-[#0E4D45]"
                    >
                        <span>Akun pengujian bawaan (Seeder)</span>
                        {showDemo ? <ChevronUp className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />}
                    </button>
                    {showDemo && (
                        <div className="mt-3 divide-y divide-slate-100 border-t border-slate-100 pt-2 text-xs">
                            {DEMO_ACCOUNTS.map((acc) => (
                                <div key={acc.username} className="flex items-center justify-between py-2">
                                    <span className="text-slate-600">{acc.role}</span>
                                    <span className="font-mono text-[11px] font-semibold text-[#0E4D45]">
                                        {acc.username} / {acc.password}
                                    </span>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </main>
        </div>
    );
}
