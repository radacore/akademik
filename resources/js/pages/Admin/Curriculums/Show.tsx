import { Link, usePage } from '@inertiajs/react';
import { ArrowLeft, Plus } from 'lucide-react';
import { useState } from 'react';

import { type ManagedChapter, type ManagedLesson, MeetingManager } from '../../../components/MeetingManager';
import { AppLayout } from '../../../layouts/AppLayout';
import type { SharedPageProps } from '../../../types/app';

interface ChapterDetail {
    id: number;
    meeting_number: number;
    title: string;
    chapter_type: string;
    allow_code_copy: boolean;
    lessons: ManagedLesson[];
}

export default function CurriculumsShow({
    curriculum,
    chapters,
}: {
    curriculum: { id: number; slug: string; title: string; version: string; ai_context?: string | null };
    chapters: ChapterDetail[];
}) {
    const errors = (usePage<SharedPageProps>().props.errors ?? {}) as Record<string, string>;
    const [openCreateSignal, setOpenCreateSignal] = useState(0);

    const managedChapters: ManagedChapter[] = chapters.map((ch) => ({
        id: ch.id,
        meeting_number: ch.meeting_number,
        title: ch.title,
        chapter_type: ch.chapter_type,
        allow_code_copy: ch.allow_code_copy,
        lessons: ch.lessons ?? [],
    }));

    return (
        <AppLayout
            heroEyebrow={`Paket Materi v${curriculum.version} · Perubahan Otomatis Berlaku ke Semua Kelas Tertaut`}
            heroTitle={curriculum.title}
            heroActions={
                <>
                    <Link
                        href="/admin/curriculums"
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <ArrowLeft className="h-3.5 w-3.5" />
                        <span>Semua Paket Materi</span>
                    </Link>
                    <button
                        type="button"
                        onClick={() => setOpenCreateSignal((n) => n + 1)}
                        className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        <span>Buat Pertemuan</span>
                    </button>
                </>
            }
        >
            <div className="space-y-6">
                <MeetingManager
                    curriculumId={curriculum.id}
                    curriculumTitle={curriculum.title}
                    aiContext={curriculum.ai_context ?? ''}
                    chapters={managedChapters}
                    errors={errors}
                    openCreateSignal={openCreateSignal}
                />
            </div>
        </AppLayout>
    );
}
