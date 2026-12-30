import { router } from '@inertiajs/react';
import { Sparkles, Trophy } from 'lucide-react';

import { AppLayout } from '../../layouts/AppLayout';
import type { Classroom } from '../../types/app';

interface CourseOpt {
    id: number;
    title: string;
    classroom_code: string;
}

interface RankRow {
    rank: number;
    user_id: number;
    nim: string;
    name: string;
    completed_required: number;
    total_required: number;
    bonus_completed: number;
    percent: number;
    has_showcase: boolean;
    is_me: boolean;
}

interface Props {
    courses: CourseOpt[];
    activeCourse: { id: number; title: string } | null;
    activeClass: Classroom | null;
    ranks: RankRow[];
}

export default function LeaderboardIndex({ courses, activeCourse, activeClass, ranks }: Props) {
    return (
        <AppLayout
            heroEyebrow={
                activeClass
                    ? `Peringkat Progres · Kelas ${activeClass.code} (${activeClass.study_program})`
                    : 'Peringkat Progres Kelas'
            }
            heroTitle="Leaderboard Kelas"
            heroActions={
                courses.length > 1 ? (
                    <select
                        value={activeCourse?.id ?? ''}
                        onChange={(e) =>
                            router.get('/leaderboard', { course_id: e.target.value }, { preserveState: true })
                        }
                        className="rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white"
                    >
                        {courses.map((c) => (
                            <option key={c.id} value={c.id} className="text-[#112420]">
                                {c.classroom_code} — {c.title}
                            </option>
                        ))}
                    </select>
                ) : undefined
            }
        >
            <div className="card-surface overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="min-w-full divide-y divide-[#EEF2EF] text-sm">
                        <thead className="bg-[#FAFBF9] text-left text-xs font-semibold text-slate-500">
                            <tr>
                                <th className="px-5 py-3.5">Peringkat</th>
                                <th className="px-4 py-3.5">Mahasiswa</th>
                                <th className="px-4 py-3.5">Modul Selesai</th>
                                <th className="px-4 py-3.5">Progres</th>
                                <th className="px-5 py-3.5 text-right">Showcase</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[#F0F4F2]">
                            {ranks.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="px-5 py-10 text-center text-xs text-slate-500">
                                        Belum ada data mahasiswa pada kelas ini.
                                    </td>
                                </tr>
                            ) : (
                                ranks.map((r) => (
                                    <tr
                                        key={r.user_id}
                                        className={r.is_me ? 'bg-[#ECF2F0]/60' : 'hover:bg-[#F5F6F1]/70'}
                                    >
                                        <td className="px-5 py-3.5">
                                            <span
                                                className={`inline-flex h-7 w-7 items-center justify-center rounded-full font-mono text-xs font-bold ${
                                                    r.rank === 1
                                                        ? 'bg-[#F6D87A] text-[#3B2E06]'
                                                        : r.rank <= 3
                                                          ? 'bg-[#0E4D45] text-white'
                                                          : 'bg-[#ECF2F0] text-[#0E4D45]'
                                                }`}
                                            >
                                                {r.rank === 1 ? <Trophy className="h-3.5 w-3.5" /> : r.rank}
                                            </span>
                                        </td>
                                        <td className="px-4 py-3.5">
                                            <div className="font-semibold text-[#112420]">
                                                {r.name}
                                                {r.is_me && (
                                                    <span className="ml-2 rounded-full bg-[#0E4D45] px-2 py-0.5 text-[10px] font-semibold text-white">
                                                        Anda
                                                    </span>
                                                )}
                                            </div>
                                            <div className="font-mono text-[11px] text-slate-500">{r.nim}</div>
                                        </td>
                                        <td className="px-4 py-3.5 font-mono text-xs tabular-nums">
                                            {r.completed_required}/{r.total_required}
                                            {r.bonus_completed > 0 && (
                                                <span className="ml-1.5 rounded-full bg-[#F6D87A] px-2 py-0.5 text-[10px] font-bold text-[#3B2E06]">
                                                    +{r.bonus_completed}
                                                </span>
                                            )}
                                        </td>
                                        <td className="px-4 py-3.5">
                                            <div className="flex items-center gap-2">
                                                <div className="h-2 w-24 overflow-hidden rounded-full bg-[#ECF2F0]">
                                                    <div
                                                        className="h-full rounded-full bg-[#0E4D45]"
                                                        style={{ width: `${r.percent}%` }}
                                                    />
                                                </div>
                                                <span className="font-mono text-xs font-bold text-[#0E4D45] tabular-nums">
                                                    {r.percent}%
                                                </span>
                                            </div>
                                        </td>
                                        <td className="px-5 py-3.5 text-right">
                                            {r.has_showcase ? (
                                                <span className="inline-flex items-center gap-1 rounded-full bg-[#ECF2F0] px-2.5 py-1 text-[11px] font-semibold text-[#0E4D45]">
                                                    <Sparkles className="h-3 w-3" /> Sudah Kirim
                                                </span>
                                            ) : (
                                                <span className="text-xs text-slate-400">Belum</span>
                                            )}
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </AppLayout>
    );
}
