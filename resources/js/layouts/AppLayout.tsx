import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    BookMarked,
    BookOpen,
    GraduationCap,
    KeyRound,
    Layers,
    LayoutDashboard,
    LogOut,
    Menu,
    Sparkles,
    Trophy,
    Users,
    X,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { ToastContainer } from '../components/ToastContainer';
import type { SharedPageProps } from '../types/app';

interface AppLayoutProps {
    pageTitle?: string;
    heroEyebrow?: string;
    heroTitle: string;
    heroActions?: ReactNode;
    overlapHeader?: boolean;
    children: ReactNode;
}

function getInitials(name: string): string {
    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) return 'LW';
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0][0] + parts[1][0]).toUpperCase();
}

export function AppLayout({
    pageTitle,
    heroEyebrow,
    heroTitle,
    heroActions,
    overlapHeader = true,
    children,
}: AppLayoutProps) {
    const page = usePage<SharedPageProps>();
    const user = page.props.auth?.user ?? null;
    const flash = (page.flash ?? {}) as Record<string, unknown>;

    const [mobileOpen, setMobileOpen] = useState(false);

    const currentUrl = page.url;
    const isActive = (prefix: string) =>
        currentUrl === prefix ||
        currentUrl.startsWith(prefix + '/') ||
        currentUrl.startsWith(prefix + '?');

    const isLecturer = user?.role === 'lecturer';

    const navItems = isLecturer
        ? [
              { label: 'Dashboard', href: '/dashboard', icon: LayoutDashboard },
              { label: 'Kelas', href: '/admin/classes', icon: GraduationCap },
              { label: 'Mahasiswa', href: '/admin/students', icon: Users },
              { label: 'Mata Kuliah', href: '/admin/courses', icon: BookOpen },
              { label: 'Paket Materi', href: '/admin/curriculums', icon: Layers },
              { label: 'Showcase', href: '/showcases', icon: Sparkles },
          ]
        : [
              { label: 'Kelas Saya', href: '/dashboard', icon: BookMarked },
              { label: 'Showcase', href: '/showcases', icon: Sparkles },
              { label: 'Leaderboard', href: '/leaderboard', icon: Trophy },
          ];

    function handleLogout() {
        router.post('/logout');
    }

    const subLabel = isLecturer
        ? user?.role_label ?? 'Dosen Pengampu'
        : [user?.classroom_code, user?.nim ? `NIM ${user.nim}` : ''].filter(Boolean).join(' · ');

    return (
        <div className="flex min-h-screen flex-col bg-[#F5F6F1] text-[#112420]">
            <Head title={pageTitle ?? heroTitle} />
            <ToastContainer flash={flash} />
            <div className="bg-gradient-to-br from-[#0E4D45] via-[#0F534A] to-[#0B3F39] text-white">
                <header className="border-b border-white/10">
                    <div className="mx-auto flex h-[74px] max-w-[1320px] items-center justify-between gap-4 px-5 sm:px-8">
                        <Link href="/dashboard" className="flex items-center gap-2.5">
                            <svg
                                width="28"
                                height="28"
                                viewBox="0 0 28 28"
                                fill="none"
                                aria-hidden="true"
                                className="shrink-0"
                            >
                                <path d="M4 17.5L10.5 6H17L10.5 17.5H4Z" fill="#B5DFD7" />
                                <path d="M11 22L17.5 10.5H24L17.5 22H11Z" fill="#FFFFFF" />
                            </svg>
                            <span className="text-[17px] font-semibold tracking-tight text-white">
                                LabWeb
                            </span>
                        </Link>

                        <nav className="hidden items-center gap-1.5 md:flex" aria-label="Navigasi utama">
                            {navItems.map((item) => {
                                const Icon = item.icon;
                                const active = isActive(item.href);
                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        className={`inline-flex items-center gap-2 rounded-full px-4 py-2 text-[13px] font-medium transition-all ${
                                            active
                                                ? 'bg-white/15 text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.18)]'
                                                : 'text-white/70 hover:bg-white/8 hover:text-white'
                                        }`}
                                    >
                                        <Icon className="h-4 w-4 opacity-90" />
                                        <span>{item.label}</span>
                                    </Link>
                                );
                            })}
                        </nav>

                        <div className="flex items-center gap-2.5">
                            <Link
                                href="/password/change"
                                title="Ubah Password"
                                aria-label="Ubah Password"
                                className="relative hidden h-10 w-10 items-center justify-center rounded-full border border-white/12 bg-white/10 text-white transition-colors hover:bg-white/18 sm:flex"
                            >
                                <KeyRound className="h-[17px] w-[17px]" />
                                {user?.must_change_password && (
                                    <span className="absolute -top-0.5 -right-0.5 h-3 w-3 rounded-full bg-[#F6D87A] ring-2 ring-[#0E4D45]" />
                                )}
                            </Link>

                            <button
                                type="button"
                                onClick={handleLogout}
                                title="Keluar"
                                aria-label="Keluar dari akun"
                                className="hidden h-10 w-10 items-center justify-center rounded-full border border-white/12 bg-white/10 text-white transition-colors hover:bg-white/18 sm:flex"
                            >
                                <LogOut className="h-[17px] w-[17px]" />
                            </button>

                            {user && (
                                <div className="hidden items-center gap-2.5 pl-1 sm:flex">
                                    <div className="relative flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#D9EBE6] text-xs font-bold text-[#0E4D45] ring-2 ring-white/20">
                                        {getInitials(user.name)}
                                        <span className="absolute right-0 bottom-0 h-2.5 w-2.5 rounded-full bg-[#38D399] ring-2 ring-[#0E4D45]" />
                                    </div>
                                    <div className="max-w-[180px] leading-tight">
                                        <div className="truncate text-[13px] font-semibold text-white">
                                            {user.name}
                                        </div>
                                        <div className="truncate text-[11px] text-white/65">
                                            {subLabel}
                                        </div>
                                    </div>
                                </div>
                            )}

                            <button
                                type="button"
                                onClick={() => setMobileOpen((v) => !v)}
                                aria-label="Buka menu navigasi"
                                className="flex h-10 w-10 items-center justify-center rounded-full border border-white/15 bg-white/10 text-white md:hidden"
                            >
                                {mobileOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
                            </button>
                        </div>
                    </div>

                    {mobileOpen && (
                        <div className="border-t border-white/10 bg-[#0B3E38] px-5 py-4 md:hidden">
                            <div className="space-y-1.5">
                                {navItems.map((item) => {
                                    const Icon = item.icon;
                                    const active = isActive(item.href);
                                    return (
                                        <Link
                                            key={item.href}
                                            href={item.href}
                                            onClick={() => setMobileOpen(false)}
                                            className={`flex items-center gap-2.5 rounded-full px-4 py-2.5 text-sm font-medium ${
                                                active ? 'bg-white/15 text-white' : 'text-white/75'
                                            }`}
                                        >
                                            <Icon className="h-4 w-4" />
                                            {item.label}
                                        </Link>
                                    );
                                })}
                                <Link
                                    href="/password/change"
                                    onClick={() => setMobileOpen(false)}
                                    className="flex items-center gap-2.5 rounded-full px-4 py-2.5 text-sm font-medium text-white/75"
                                >
                                    <KeyRound className="h-4 w-4" />
                                    Ubah Password
                                </Link>
                            </div>
                            {user && (
                                <div className="mt-4 flex items-center justify-between border-t border-white/10 pt-3">
                                    <div>
                                        <div className="text-xs font-semibold text-white">{user.name}</div>
                                        <div className="text-[11px] text-white/65">{subLabel}</div>
                                    </div>
                                    <button
                                        type="button"
                                        onClick={handleLogout}
                                        className="inline-flex items-center gap-1.5 rounded-full bg-white/12 px-3.5 py-1.5 text-xs font-medium text-white"
                                    >
                                        <LogOut className="h-3.5 w-3.5" />
                                        Keluar
                                    </button>
                                </div>
                            )}
                        </div>
                    )}
                </header>

                <div
                    key={`hero-${currentUrl}`}
                    className={`animate-hero mx-auto max-w-[1320px] px-5 pt-7 sm:px-8 ${
                        overlapHeader ? 'pb-24' : 'pb-9'
                    }`}
                >
                    <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                        <div>
                            {heroEyebrow && (
                                <p className="text-[13px] font-normal text-white/70">{heroEyebrow}</p>
                            )}
                            <h1 className="mt-1 text-[28px] font-semibold tracking-tight text-white sm:text-[32px]">
                                {heroTitle}
                            </h1>
                        </div>
                        {heroActions && (
                            <div className="flex flex-wrap items-center gap-2.5">{heroActions}</div>
                        )}
                    </div>
                </div>
            </div>

            <main
                key={`main-${currentUrl}`}
                className={`animate-page mx-auto w-full max-w-[1320px] flex-1 px-5 pb-10 sm:px-8 ${
                    overlapHeader ? '-mt-16' : 'pt-6'
                }`}
            >
                {children}
            </main>

            <footer className="border-t border-[#E7ECE9] bg-white/70 py-4">
                <div className="mx-auto flex max-w-[1320px] flex-col items-center justify-between gap-1 px-5 text-xs text-slate-500 sm:flex-row sm:px-8">
                    <span>LabWeb · Portal Praktik Mandiri Pemrograman Web</span>
                    <span>Program Studi Ilmu Komputer &amp; Sistem Informasi</span>
                </div>
            </footer>
        </div>
    );
}
