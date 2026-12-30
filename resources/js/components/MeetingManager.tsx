import { Link, router } from '@inertiajs/react';
import {
    BookPlus,
    Check,
    ChevronDown,
    ChevronUp,
    Copy,
    Download,
    FileCode2,
    Lock,
    LockOpen,
    Pencil,
    Plus,
    RotateCcw,
    Sparkles,
    Trash2,
    Upload,
} from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { ConfirmModal } from './ConfirmModal';
import { Modal } from './Modal';
import { StatusBadge } from './StatusBadge';

export interface ManagedLesson {
    id: number;
    slug: string;
    title: string;
    track: string;
    verification_type: string;
    checkpoint_prompt?: string | null;
    min_quiz_score: number;
    quiz_count: number;
    quiz_questions: string[];
    has_content: boolean;
    estimated_minutes: number;
}

export interface ManagedChapter {
    id: number;
    meeting_number: number;
    title: string;
    chapter_type: string;
    allow_code_copy?: boolean;
    is_unlocked?: boolean;
    lessons: ManagedLesson[];
}

interface MeetingManagerProps {
    curriculumId: number;
    curriculumTitle: string;
    aiContext?: string | null;
    courseId?: number;
    classroomCode?: string;
    chapters: ManagedChapter[];
    errors?: Record<string, string>;
    openCreateSignal?: number;
}

function buildChapterBundleAIPrompt(
    curriculumTitle: string,
    aiContext: string,
    chapters: ManagedChapter[],
    chapterIdx: number,
): string {
    const ch = chapters[chapterIdx];
    let prevCh: ManagedChapter | null = null;
    for (let i = chapterIdx - 1; i >= 0; i--) {
        if (chapters[i].lessons.length > 0) {
            prevCh = chapters[i];
            break;
        }
    }
    let nextCh: ManagedChapter | null = null;
    for (let i = chapterIdx + 1; i < chapters.length; i++) {
        if (chapters[i].lessons.length > 0) {
            nextCh = chapters[i];
            break;
        }
    }

    const isUTS = ch.chapter_type === 'uts';
    const isUAS = ch.chapter_type === 'uas';
    const meetingKind = isUTS
        ? 'Ujian Tengah Semester (UTS)'
        : isUAS
          ? 'Ujian Akhir Semester (UAS)'
          : 'Pertemuan Praktik Reguler';

    const courseThread = aiContext.trim()
        ? `\nBENANG MERAH MATA KULIAH (WAJIB DIJAGA KONSISTENSINYA):\n${aiContext.trim()}\n`
        : '';

    const neighborLines: string[] = [];
    if (prevCh) {
        neighborLines.push(`- Pertemuan Praktik Sebelumnya (P${prevCh.meeting_number}): ${prevCh.title}`);
    }
    if (nextCh) {
        neighborLines.push(`- Pertemuan Praktik Berikutnya (P${nextCh.meeting_number}): ${nextCh.title}`);
    }
    const neighborBlock =
        neighborLines.length > 0 ? `\nPOSISI DALAM ALUR PERTEMUAN PRAKTIK:\n${neighborLines.join('\n')}\n` : '';

    const moduleSpecs = ch.lessons
        .map((l, idx) => {
            const trackText = l.track === 'extension' ? 'Ekstensi (Pendalaman Lanjutan)' : 'Inti (Core)';
            let verifNote = '';
            if (l.verification_type === 'quiz') {
                if (l.quiz_count > 0) {
                    const qList = l.quiz_questions.map((qt, qi) => `      ${qi + 1}) ${qt}`).join('\n');
                    verifNote = `   - Status Kuis: SUDAH ADA ${l.quiz_count} soal di database (skor min ${l.min_quiz_score}%). JANGAN tulis blok LABWEB_QUIZ_JSON untuk modul ini agar kuis lama tidak tertimpa. Pastikan materi menjawab tuntas konsep pada soal berikut:\n${qList}`;
                } else {
                    verifNote = `   - Status Kuis: BELUM ADA soal (skor min ${l.min_quiz_score}%). WAJIB sertakan blok <!-- LABWEB_QUIZ_JSON [ ... 3 soal analitis ... ] --> di akhir bagian modul ini.`;
                }
            } else if (l.verification_type === 'checkpoint') {
                const cp = l.checkpoint_prompt?.trim();
                verifNote = `   - Verifikasi: Checkpoint Praktik (JANGAN tulis LABWEB_QUIZ_JSON). Tutup modul dengan langkah kerja konkret & checklist mandiri sesuai instruksi checkpoint${cp ? `: "${cp}"` : '.'}`;
            } else {
                verifNote = `   - Verifikasi: Tanpa gerbang verifikasi (JANGAN tulis LABWEB_QUIZ_JSON).`;
            }

            return `MODUL ${idx + 1} — Penanda Wajib: <!-- LABWEB_LESSON: ${l.slug} -->
   - Judul     : ${l.title}
   - Jalur     : ${trackText}
   - Estimasi  : ${l.estimated_minutes} menit
${verifNote}`;
        })
        .join('\n\n');

    return `Tolong buatkan 1 FILE MARKDOWN LENGKAP bernama "pertemuan-${ch.meeting_number}.md" yang berisi SELURUH ${ch.lessons.length} MODUL untuk Pertemuan ${ch.meeting_number} mata kuliah "${curriculumTitle}" (${meetingKind}) agar materi teori, praktik, dan pendalamannya 100% NYAMBUNG dalam satu benang merah.

DETAIL PERTEMUAN:
- Mata Kuliah / Materi : ${curriculumTitle}
- Pertemuan ke-${ch.meeting_number}       : ${ch.title} (${meetingKind})
- Jumlah Modul         : ${ch.lessons.length} modul berurutan
- Nama File Output     : pertemuan-${ch.meeting_number}.md
${courseThread}${neighborBlock}
DAFTAR MODUL YANG WAJIB DIBUAT BERURUTAN DALAM 1 FILE INI:

${moduleSpecs}

ATURAN WAJIB KUALITAS & GAYA MODUL PRAKTIK LABWEB (STANDAR PERTEMUAN 9–14):
1. RINGAN, VISUAL, RAMAH PEMULA, & 100% LIVE PLAYGROUND:
   - Seluruh praktik WAJIB berjalan 100% langsung di browser lewat **Live Playground** LabWeb (DILARANG menyuruh mahasiswa menginstal VS Code, Live Server, Node.js, atau membuat folder di komputer lokal).
   - Gunakan bahasa Indonesia yang santai, jelas, analogi sederhana sebelum istilah teknis, dan berdiri sendiri (JANGAN membahas atau merujuk pertemuan sebelumnya yang belum tentu diajarkan dosen yang sama).
2. WAJIB STEP-BY-STEP DARI FILE STARTER KOSONG (MAHASISWA MENGETIK SENDIRI!):
   - Di **Langkah 1**, berikan HANYA **file starter minimal/kosong** dengan penamaan file (\`\`\`html:index.html, \`\`\`css:styles.css, dan opsional \`\`\`js:app.js) yang berisi kerangka dasar + komentar penanda posisi ketik (misal \`<!-- LANGKAH 2: Ketik ... di bawah baris ini -->\`). LabWeb otomatis memuat blok kode bernama tersebut ke Live Playground, sehingga mahasiswa TIDAK langsung melihat hasil jadi.
   - Di **Langkah 2 sampai Langkah 7/8**, pecah pengerjaan menjadi potongan kode pendek (10–30 baris per langkah) menggunakan blok kode TANPA nama file (\`\`\`html, \`\`\`css, \`\`\`js) agar tidak menimpa starter Playground. Sebutkan dengan jelas tab file mana yang dibuka, persis di bawah komentar mana harus diketik, lalu tutup setiap langkah dengan callout \`> [!TIP] Cek Hasil Preview Langkah X\` agar mahasiswa bisa langsung memverifikasi tampilannya.
3. LANGKAH TERAKHIR WAJIB: EKSPERIMEN & TANTANGAN MODIFIKASI MANDIRI UNIK BERBASIS NIM (ANTI-SONTEK):
   - Tutup modul dengan 1 langkah khusus modifikasi mandiri yang membuat hasil setiap mahasiswa DIJAMIN BERBEDA satu sama lain berdasarkan NIM asli mereka:
     a) Identitas asli & NIM lengkap wajib tampil di halaman dan di footer.
     b) Tabel 10 Warna Tema Hex berdasarkan **digit terakhir NIM (0–9)** (0: #1e3a8a, 1: #5b21b6, 2: #881337, 3: #115e59, 4: #78350f, 5: #365314, 6: #075985, 7: #312e81, 8: #1e293b, 9: #701a75).
     c) Variasi layout/bentuk/logika berbeda untuk **NIM Genap vs NIM Ganjil**.
     d) 5 pilihan topik/kategori/fitur tambahan berbeda berdasarkan **digit ke-2 dari belakang NIM** (0/5, 1/6, 2/7, 3/8, 4/9).
     e) Akhiri dengan callout \`> [!PERHATIAN] Pemeriksaan Keaslian Karya\`.
4. ATURAN FORMAT MARKDOWN & LARANGAN KERAS:
   - SETIAP MODUL WAJIB DIAWALI BARIS PENANDA PERSIS BERIKUT DI BARIS SENDIRI (jangan ubah slug-nya):
     <!-- LABWEB_LESSON: slug_modul -->
   - Jangan tulis heading # (H1); gunakan ## Langkah 1 - ..., ## Langkah 2 - ..., dst.
   - DILARANG membuat daftar \`Checklist Mandiri\` (\`- [ ]\`) karena tidak bisa dicentang di Reader.
   - Gunakan tabel GFM standar di level utama (JANGAN bungkus tabel di dalam blockquote ">").
   - Gunakan callout LabWeb: \`> [!TUJUAN]\`, \`> [!STUDI-KASUS]\`, \`> [!TIP]\`, \`> [!PERHATIAN]\`, \`> [!PENTING]\`.
   - Untuk diagram alur, WAJIB gunakan blok Mermaid (\`\`\`mermaid:judul-diagram ... \`\`\`).
   - Bila ada modul yang berstatus "BELUM ADA soal", sertakan blok \`<!-- LABWEB_QUIZ_JSON [ ... 3 soal pilihan ganda yang menguji materi praktik ... ] -->\` di bagian paling bawah modul tersebut.

OUTPUT YANG DIINGINKAN:
Simpan seluruh ${ch.lessons.length} modul tersebut ke dalam SATU file "pertemuan-${ch.meeting_number}.md" yang siap saya upload langsung ke tombol Import 1 Pertemuan di LabWeb.`;
}

function ChapterBundlePanel({
    curriculumTitle,
    aiContext,
    chapters,
    chapterIdx,
    courseId,
    pageError,
}: {
    curriculumTitle: string;
    aiContext: string;
    chapters: ManagedChapter[];
    chapterIdx: number;
    courseId?: number;
    pageError?: string;
}) {
    const ch = chapters[chapterIdx];
    const defaultPrompt = useMemo(
        () => buildChapterBundleAIPrompt(curriculumTitle, aiContext, chapters, chapterIdx),
        [curriculumTitle, aiContext, chapters, chapterIdx],
    );

    const [promptText, setPromptText] = useState(defaultPrompt);
    const [manuallyEdited, setManuallyEdited] = useState(false);
    const [copied, setCopied] = useState(false);
    const [bundleFile, setBundleFile] = useState<File | null>(null);
    const [uploading, setUploading] = useState(false);

    useEffect(() => {
        if (!manuallyEdited) {
            setPromptText(defaultPrompt);
        }
    }, [defaultPrompt, manuallyEdited]);

    function handleCopy() {
        void navigator.clipboard.writeText(promptText).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1800);
        });
    }

    function handleUploadBundle(e: FormEvent) {
        e.preventDefault();
        if (!bundleFile) return;
        setUploading(true);
        const payload = courseId ? { file: bundleFile, course_id: courseId } : { file: bundleFile };
        router.post(`/admin/chapters/${ch.id}/import`, payload, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => setBundleFile(null),
            onFinish: () => setUploading(false),
        });
    }

    return (
        <div className="border-b border-[#DCE4E0] bg-[#F5F8F6] px-6 py-5">
            <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
                <div className="flex flex-col justify-between rounded-2xl border border-[#DCE4E0] bg-white p-5 lg:col-span-5">
                    <div>
                        <div className="flex items-center gap-2.5">
                            <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                                <FileCode2 className="h-4 w-4" />
                            </span>
                            <div>
                                <h3 className="text-sm font-semibold text-[#112420]">
                                    Import 1 File Pertemuan {ch.meeting_number} (.md)
                                </h3>
                                <p className="text-[11px] text-slate-500">
                                    1 file otomatis mengisi semua {ch.lessons.length} modul di pertemuan ini.
                                </p>
                            </div>
                        </div>

                        <div className="mt-3">
                            <a
                                href={`/admin/chapters/${ch.id}/template`}
                                className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-3.5 py-1.5 text-[11px] font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                            >
                                <Download className="h-3.5 w-3.5" />
                                <span>Unduh Template pertemuan-{ch.meeting_number}.md</span>
                            </a>
                        </div>

                        <div className="mt-3 space-y-1.5 rounded-xl border border-[#EEF2EF] bg-[#FAFBF9] p-3 text-[11px]">
                            <p className="font-semibold text-slate-600">Urutan Penanda Modul:</p>
                            {ch.lessons.map((l, idx) => (
                                <div key={l.id} className="flex items-center justify-between gap-2">
                                    <span className="truncate font-mono text-[#0E4D45]">
                                        {idx + 1}. {l.slug}
                                    </span>
                                    <span className="shrink-0 text-[10px] text-slate-500">
                                        {l.verification_type === 'quiz'
                                            ? l.quiz_count > 0
                                                ? `Kuis ada (${l.quiz_count})`
                                                : 'Minta kuis AI'
                                            : l.verification_type === 'checkpoint'
                                              ? 'Checkpoint'
                                              : 'Tanpa verif.'}
                                    </span>
                                </div>
                            ))}
                        </div>

                        <form onSubmit={handleUploadBundle} className="mt-3.5 space-y-2.5">
                            <label className="block cursor-pointer rounded-xl border-2 border-dashed border-[#DCE4E0] bg-[#FAFBF9] p-4 text-center transition-colors hover:border-[#0E4D45]">
                                <Upload className="mx-auto h-5 w-5 text-[#0E4D45]" />
                                <p className="mt-1.5 text-xs font-semibold text-[#112420]">
                                    {bundleFile ? bundleFile.name : `Pilih file pertemuan-${ch.meeting_number}.md`}
                                </p>
                                <p className="mt-0.5 text-[10px] text-slate-500">
                                    Memakai penanda <code className="font-mono">&lt;!-- LABWEB_LESSON: slug --&gt;</code>
                                </p>
                                <input
                                    type="file"
                                    accept=".md,.markdown,.txt,text/markdown,text/plain"
                                    className="hidden"
                                    onChange={(e) => setBundleFile(e.target.files?.[0] ?? null)}
                                />
                            </label>

                            {pageError && <p className="text-xs font-medium text-red-600">{pageError}</p>}

                            <button
                                type="submit"
                                disabled={uploading || !bundleFile}
                                className="w-full rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38] disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                {uploading
                                    ? 'Mengimpor Pertemuan...'
                                    : `Import Semua ${ch.lessons.length} Modul Pertemuan ${ch.meeting_number}`}
                            </button>
                        </form>
                    </div>
                </div>

                <div className="flex flex-col rounded-2xl border border-[#DCE4E0] bg-white p-5 lg:col-span-7">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex items-center gap-2.5">
                            <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-[#F6D87A] text-[#3B2E06]">
                                <Sparkles className="h-4 w-4" />
                            </span>
                            <div>
                                <h3 className="text-sm font-semibold text-[#112420]">
                                    Prompt AI 1 Pertemuan Utuh
                                </h3>
                                <p className="text-[11px] text-slate-500">
                                    1x prompt menghasilkan seluruh modul Pertemuan {ch.meeting_number}.
                                </p>
                            </div>
                        </div>

                        <div className="flex items-center gap-1.5">
                            <button
                                type="button"
                                onClick={() => {
                                    setManuallyEdited(false);
                                    setPromptText(defaultPrompt);
                                }}
                                className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-600 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                            >
                                <RotateCcw className="h-3 w-3" />
                                <span>Reset</span>
                            </button>
                            <button
                                type="button"
                                onClick={handleCopy}
                                className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                            >
                                {copied ? (
                                    <>
                                        <Check className="h-3.5 w-3.5 text-[#F6D87A]" />
                                        <span>Tersalin</span>
                                    </>
                                ) : (
                                    <>
                                        <Copy className="h-3.5 w-3.5" />
                                        <span>Salin Prompt P{ch.meeting_number}</span>
                                    </>
                                )}
                            </button>
                        </div>
                    </div>

                    <textarea
                        rows={11}
                        value={promptText}
                        onChange={(e) => {
                            setPromptText(e.target.value);
                            setManuallyEdited(true);
                        }}
                        aria-label={`Prompt AI 1 Pertemuan ${ch.meeting_number}`}
                        className="mt-3 block w-full flex-1 rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] p-3.5 font-mono text-[11.5px] leading-relaxed text-[#112420] focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                    />
                </div>
            </div>
        </div>
    );
}

function suggestNextMeetingNumber(chapters: ManagedChapter[]): number {
    if (chapters.length === 0) return 1;
    const maxNum = Math.max(...chapters.map((c) => c.meeting_number));
    return Math.min(maxNum + 1, 32);
}

export function MeetingManager({
    curriculumId,
    curriculumTitle,
    aiContext = '',
    courseId,
    classroomCode,
    chapters,
    errors = {},
    openCreateSignal = 0,
}: MeetingManagerProps) {
    const [showCreateForm, setShowCreateForm] = useState(false);
    const [meetingNumber, setMeetingNumber] = useState<string>(() => String(suggestNextMeetingNumber(chapters)));
    const [chapterTitle, setChapterTitle] = useState('');
    const [chapterType, setChapterType] = useState<'regular' | 'uts' | 'uas'>('regular');
    const [isUnlocked, setIsUnlocked] = useState(false);
    const [allowCodeCopy, setAllowCodeCopy] = useState(false);
    const [initialLessonTitle, setInitialLessonTitle] = useState('');
    const [initialLessonTrack, setInitialLessonTrack] = useState<'core' | 'extension'>('core');
    const [initialLessonVerif, setInitialLessonVerif] = useState<'quiz' | 'checkpoint' | 'none'>('checkpoint');
    const [initialLessonCP, setInitialLessonCP] = useState('');
    const [creatingChapter, setCreatingChapter] = useState(false);

    const [editingChapterId, setEditingChapterId] = useState<number | null>(null);
    const [editMeetingNum, setEditMeetingNum] = useState('');
    const [editTitle, setEditTitle] = useState('');
    const [editType, setEditType] = useState<'regular' | 'uts' | 'uas'>('regular');
    const [editAllowCodeCopy, setEditAllowCodeCopy] = useState(false);
    const [savingChapterEdit, setSavingChapterEdit] = useState(false);

    const [addingLessonChapter, setAddingLessonChapter] = useState<ManagedChapter | null>(null);
    const [newLessonTitle, setNewLessonTitle] = useState('');
    const [newLessonTrack, setNewLessonTrack] = useState<'core' | 'extension'>('core');
    const [newLessonVerif, setNewLessonVerif] = useState<'quiz' | 'checkpoint' | 'none'>('checkpoint');
    const [newLessonCP, setNewLessonCP] = useState('');
    const [newLessonMins, setNewLessonMins] = useState('35');
    const [savingLesson, setSavingLesson] = useState(false);

    const [deleteChapterTarget, setDeleteChapterTarget] = useState<ManagedChapter | null>(null);
    const [deleteLessonTarget, setDeleteLessonTarget] = useState<ManagedLesson | null>(null);
    const [deletingItem, setDeletingItem] = useState(false);

    const [openBundleChapterId, setOpenBundleChapterId] = useState<number | null>(null);

    useEffect(() => {
        if (openCreateSignal > 0) {
            setMeetingNumber(String(suggestNextMeetingNumber(chapters)));
            setShowCreateForm(true);
        }
    }, [openCreateSignal]);

    useEffect(() => {
        if (!showCreateForm) {
            setMeetingNumber(String(suggestNextMeetingNumber(chapters)));
        }
    }, [chapters.length, showCreateForm]);

    function handleCreateChapter(e: FormEvent) {
        e.preventDefault();
        setCreatingChapter(true);
        const targetUrl = courseId
            ? `/admin/courses/${courseId}/chapters`
            : `/admin/curriculums/${curriculumId}/chapters`;
        router.post(
            targetUrl,
            {
                meeting_number: Number(meetingNumber),
                title: chapterTitle,
                chapter_type: chapterType,
                is_unlocked: isUnlocked,
                allow_code_copy: allowCodeCopy,
                initial_lesson_title: initialLessonTitle,
                initial_lesson_track: initialLessonTrack,
                initial_lesson_verification: initialLessonVerif,
                initial_lesson_checkpoint_prompt: initialLessonCP,
                course_id: courseId ?? 0,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setChapterTitle('');
                    setChapterType('regular');
                    setIsUnlocked(false);
                    setAllowCodeCopy(false);
                    setInitialLessonTitle('');
                    setInitialLessonCP('');
                    setShowCreateForm(false);
                },
                onFinish: () => setCreatingChapter(false),
            },
        );
    }

    function startEditChapter(ch: ManagedChapter) {
        setEditingChapterId(ch.id);
        setEditMeetingNum(String(ch.meeting_number));
        setEditTitle(ch.title);
        setEditType((ch.chapter_type as 'regular' | 'uts' | 'uas') || 'regular');
        setEditAllowCodeCopy(Boolean(ch.allow_code_copy));
    }

    function handleUpdateChapter(e: FormEvent, chId: number) {
        e.preventDefault();
        setSavingChapterEdit(true);
        router.put(
            `/admin/chapters/${chId}`,
            {
                meeting_number: Number(editMeetingNum),
                title: editTitle,
                chapter_type: editType,
                allow_code_copy: editAllowCodeCopy,
                course_id: courseId ?? 0,
            },
            {
                preserveScroll: true,
                onSuccess: () => setEditingChapterId(null),
                onFinish: () => setSavingChapterEdit(false),
            },
        );
    }

    function confirmDeleteChapter() {
        if (!deleteChapterTarget) return;
        setDeletingItem(true);
        const suffix = courseId ? `?course_id=${courseId}` : '';
        router.delete(`/admin/chapters/${deleteChapterTarget.id}${suffix}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeletingItem(false);
                setDeleteChapterTarget(null);
            },
        });
    }

    function handleToggleUnlock(ch: ManagedChapter) {
        if (!courseId) return;
        router.put(
            `/admin/courses/${courseId}/chapters/${ch.id}`,
            { is_unlocked: !ch.is_unlocked },
            { preserveScroll: true },
        );
    }

    function handleToggleCodeCopy(ch: ManagedChapter) {
        router.put(
            `/admin/chapters/${ch.id}/code-copy`,
            { allow_code_copy: !ch.allow_code_copy, course_id: courseId ?? 0 },
            { preserveScroll: true },
        );
    }

    function handleAddLesson(e: FormEvent, openEditor: boolean) {
        e.preventDefault();
        if (!addingLessonChapter || !newLessonTitle.trim()) return;
        setSavingLesson(true);
        router.post(
            `/admin/chapters/${addingLessonChapter.id}/lessons`,
            {
                title: newLessonTitle,
                track: newLessonTrack,
                verification_type: newLessonVerif,
                checkpoint_prompt: newLessonCP,
                estimated_minutes: Number(newLessonMins) || 35,
                course_id: courseId ?? 0,
                open_editor: openEditor,
            },
            {
                preserveScroll: !openEditor,
                onSuccess: () => {
                    setNewLessonTitle('');
                    setNewLessonCP('');
                    setNewLessonTrack('core');
                    setNewLessonVerif('checkpoint');
                    setAddingLessonChapter(null);
                },
                onFinish: () => setSavingLesson(false),
            },
        );
    }

    function confirmDeleteLesson() {
        if (!deleteLessonTarget) return;
        setDeletingItem(true);
        const suffix = courseId ? `?course_id=${courseId}` : '';
        router.delete(`/admin/lessons/${deleteLessonTarget.id}${suffix}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeletingItem(false);
                setDeleteLessonTarget(null);
            },
        });
    }

    return (
        <div className="space-y-4">
            <div className="card-surface px-6 py-4">
                <h2 className="text-base font-semibold text-[#112420]">
                    Daftar Pertemuan Praktik ({chapters.length})
                </h2>
                <p className="mt-0.5 text-xs text-slate-600">
                    Buat pertemuan hanya saat ada sesi praktik, studi kasus, UTS, atau UAS. Pertemuan teori tatap muka tidak perlu dibuat di sini.
                </p>
            </div>

            <Modal
                open={showCreateForm}
                onClose={() => setShowCreateForm(false)}
                title="Tambah Pertemuan Praktik Baru"
                subtitle="Tentukan nomor pertemuan sesuai RPS (boleh loncat, mis. Pertemuan 3, 5, 8) dan opsional langsung buat modul pertamanya."
                maxWidth="lg"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <BookPlus className="h-5 w-5" />
                    </span>
                }
            >
                <form onSubmit={handleCreateChapter} className="space-y-4">
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-12">
                        <div className="sm:col-span-3">
                            <label className="block text-xs font-semibold text-slate-700">
                                Pertemuan ke-
                            </label>
                            <input
                                type="number"
                                min={1}
                                max={32}
                                required
                                value={meetingNumber}
                                onChange={(e) => setMeetingNumber(e.target.value)}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 font-mono text-sm font-semibold text-[#0E4D45] focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            />
                            {errors.meeting_number && (
                                <p className="mt-1 text-[11px] text-red-600">{errors.meeting_number}</p>
                            )}
                        </div>
                        <div className="sm:col-span-6">
                            <label className="block text-xs font-semibold text-slate-700">
                                Judul / Topik Pertemuan
                            </label>
                            <input
                                type="text"
                                required
                                value={chapterTitle}
                                onChange={(e) => setChapterTitle(e.target.value)}
                                placeholder="Misal: Praktik Layout Flexbox & Grid"
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            />
                            {errors.title && <p className="mt-1 text-[11px] text-red-600">{errors.title}</p>}
                        </div>
                        <div className="sm:col-span-3">
                            <label className="block text-xs font-semibold text-slate-700">
                                Jenis
                            </label>
                            <select
                                value={chapterType}
                                onChange={(e) => setChapterType(e.target.value as 'regular' | 'uts' | 'uas')}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            >
                                <option value="regular">Praktik Reguler</option>
                                <option value="uts">UTS</option>
                                <option value="uas">UAS</option>
                            </select>
                        </div>
                    </div>

                    <div className="rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] p-4">
                        <p className="text-xs font-semibold text-[#112420]">
                            Modul Pertama (Opsional — bisa ditambah nanti)
                        </p>
                        <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-12">
                            <div className="sm:col-span-6">
                                <label className="block text-[11px] font-semibold text-slate-600">
                                    Judul Modul Praktik
                                </label>
                                <input
                                    type="text"
                                    value={initialLessonTitle}
                                    onChange={(e) => setInitialLessonTitle(e.target.value)}
                                    placeholder="Kosongkan jika ingin menambah modul nanti"
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-white px-3 py-2 text-xs focus:border-[#0E4D45] focus:outline-none"
                                />
                            </div>
                            <div className="sm:col-span-3">
                                <label className="block text-[11px] font-semibold text-slate-600">Jalur</label>
                                <select
                                    value={initialLessonTrack}
                                    onChange={(e) => setInitialLessonTrack(e.target.value as 'core' | 'extension')}
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-white px-3 py-2 text-xs focus:border-[#0E4D45] focus:outline-none"
                                >
                                    <option value="core">Inti (Core)</option>
                                    <option value="extension">Ekstensi</option>
                                </select>
                            </div>
                            <div className="sm:col-span-3">
                                <label className="block text-[11px] font-semibold text-slate-600">Verifikasi</label>
                                <select
                                    value={initialLessonVerif}
                                    onChange={(e) =>
                                        setInitialLessonVerif(e.target.value as 'quiz' | 'checkpoint' | 'none')
                                    }
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-white px-3 py-2 text-xs focus:border-[#0E4D45] focus:outline-none"
                                >
                                    <option value="checkpoint">Checkpoint</option>
                                    <option value="quiz">Mini Kuis</option>
                                    <option value="none">Tanpa Verif.</option>
                                </select>
                            </div>
                            {initialLessonTitle.trim() !== '' && initialLessonVerif === 'checkpoint' && (
                                <div className="sm:col-span-12">
                                    <label className="block text-[11px] font-semibold text-slate-600">
                                        Instruksi Checkpoint (opsional)
                                    </label>
                                    <input
                                        type="text"
                                        value={initialLessonCP}
                                        onChange={(e) => setInitialLessonCP(e.target.value)}
                                        placeholder="Misal: Cantumkan tautan repositori GitHub atau ringkasan hasil praktik Anda."
                                        className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-white px-3 py-2 text-xs focus:border-[#0E4D45] focus:outline-none"
                                    />
                                </div>
                            )}
                        </div>
                    </div>

                    <label className="flex cursor-pointer items-center gap-2 text-xs text-slate-700 select-none">
                        <input
                            type="checkbox"
                            checked={isUnlocked}
                            onChange={(e) => setIsUnlocked(e.target.checked)}
                            className="h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                        />
                        <span>
                            Langsung <strong>Buka untuk Mahasiswa</strong> (biarkan tidak dicentang untuk simpan sebagai <strong>Draft / Terkunci</strong> dulu)
                        </span>
                    </label>

                    <label className="flex cursor-pointer items-center gap-2 text-xs text-slate-700 select-none">
                        <input
                            type="checkbox"
                            checked={allowCodeCopy}
                            onChange={(e) => setAllowCodeCopy(e.target.checked)}
                            className="h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                        />
                        <span>
                            Izinkan mahasiswa <strong>Salin Kode (Copy)</strong> pada blok kode (default nonaktif agar mahasiswa mengetik mandiri)
                        </span>
                    </label>

                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setShowCreateForm(false)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={creatingChapter}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white shadow-sm hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            {creatingChapter ? 'Menyimpan...' : 'Simpan Pertemuan'}
                        </button>
                    </div>
                </form>
            </Modal>

            <Modal
                open={editingChapterId !== null}
                onClose={() => setEditingChapterId(null)}
                title="Edit Pertemuan Praktik"
                subtitle="Ubah nomor pertemuan, judul, atau jenis pertemuan."
                maxWidth="md"
            >
                {editingChapterId !== null && (
                    <form onSubmit={(e) => handleUpdateChapter(e, editingChapterId)} className="space-y-4">
                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-12">
                            <div className="sm:col-span-4">
                                <label className="block text-xs font-semibold text-slate-700">Pertemuan ke-</label>
                                <input
                                    type="number"
                                    min={1}
                                    max={32}
                                    required
                                    value={editMeetingNum}
                                    onChange={(e) => setEditMeetingNum(e.target.value)}
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 font-mono text-sm font-semibold text-[#0E4D45]"
                                />
                            </div>
                            <div className="sm:col-span-8">
                                <label className="block text-xs font-semibold text-slate-700">Jenis Pertemuan</label>
                                <select
                                    value={editType}
                                    onChange={(e) => setEditType(e.target.value as 'regular' | 'uts' | 'uas')}
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-sm"
                                >
                                    <option value="regular">Praktik Reguler</option>
                                    <option value="uts">UTS</option>
                                    <option value="uas">UAS</option>
                                </select>
                            </div>
                            <div className="sm:col-span-12">
                                <label className="block text-xs font-semibold text-slate-700">Judul Pertemuan</label>
                                <input
                                    type="text"
                                    required
                                    value={editTitle}
                                    onChange={(e) => setEditTitle(e.target.value)}
                                    className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm"
                                />
                            </div>
                            <div className="sm:col-span-12">
                                <label className="flex cursor-pointer items-center gap-2 text-xs text-slate-700 select-none">
                                    <input
                                        type="checkbox"
                                        checked={editAllowCodeCopy}
                                        onChange={(e) => setEditAllowCodeCopy(e.target.checked)}
                                        className="h-4 w-4 rounded border-slate-300 accent-[#0E4D45]"
                                    />
                                    <span>
                                        Izinkan mahasiswa <strong>Salin Kode (Copy)</strong> pada blok kode pertemuan ini
                                    </span>
                                </label>
                            </div>
                        </div>
                        <div className="flex items-center justify-end gap-2 pt-2">
                            <button
                                type="button"
                                onClick={() => setEditingChapterId(null)}
                                className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                            >
                                Batal
                            </button>
                            <button
                                type="submit"
                                disabled={savingChapterEdit}
                                className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                            >
                                {savingChapterEdit ? 'Menyimpan...' : 'Simpan Perubahan'}
                            </button>
                        </div>
                    </form>
                )}
            </Modal>

            <Modal
                open={addingLessonChapter !== null}
                onClose={() => setAddingLessonChapter(null)}
                title={
                    addingLessonChapter
                        ? `Tambah Modul — Pertemuan ${addingLessonChapter.meeting_number}`
                        : 'Tambah Modul'
                }
                subtitle={addingLessonChapter?.title}
                maxWidth="md"
            >
                <form onSubmit={(e) => handleAddLesson(e, false)} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Judul Modul</label>
                        <input
                            type="text"
                            required
                            value={newLessonTitle}
                            onChange={(e) => setNewLessonTitle(e.target.value)}
                            placeholder="Misal: Praktik Membuat Navbar Responsif"
                            className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                    </div>
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                        <div>
                            <label className="block text-xs font-semibold text-slate-700">Jalur</label>
                            <select
                                value={newLessonTrack}
                                onChange={(e) => setNewLessonTrack(e.target.value as 'core' | 'extension')}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-2.5 py-2 text-xs"
                            >
                                <option value="core">Inti (Core)</option>
                                <option value="extension">Ekstensi</option>
                            </select>
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-slate-700">Verifikasi</label>
                            <select
                                value={newLessonVerif}
                                onChange={(e) =>
                                    setNewLessonVerif(e.target.value as 'quiz' | 'checkpoint' | 'none')
                                }
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-2.5 py-2 text-xs"
                            >
                                <option value="checkpoint">Checkpoint Praktik</option>
                                <option value="quiz">Mini Kuis</option>
                                <option value="none">Tanpa Verifikasi</option>
                            </select>
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-slate-700">Estimasi (Menit)</label>
                            <input
                                type="number"
                                min={5}
                                max={240}
                                value={newLessonMins}
                                onChange={(e) => setNewLessonMins(e.target.value)}
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-2.5 py-2 font-mono text-xs"
                            />
                        </div>
                    </div>
                    {newLessonVerif === 'checkpoint' && (
                        <div>
                            <label className="block text-xs font-semibold text-slate-700">
                                Instruksi Checkpoint (opsional)
                            </label>
                            <input
                                type="text"
                                value={newLessonCP}
                                onChange={(e) => setNewLessonCP(e.target.value)}
                                placeholder="Contoh: Tuliskan tautan repositori GitHub dan catatan hasil uji coba."
                                className="mt-1 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-xs focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                            />
                        </div>
                    )}
                    <div className="flex flex-wrap items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setAddingLessonChapter(null)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={savingLesson}
                            className="rounded-full border border-[#0E4D45] bg-white px-4 py-2 text-xs font-semibold text-[#0E4D45] hover:bg-[#ECF2F0] disabled:opacity-50"
                        >
                            Simpan Modul
                        </button>
                        <button
                            type="button"
                            disabled={savingLesson || !newLessonTitle.trim()}
                            onClick={(e) => handleAddLesson(e, true)}
                            className="rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:opacity-50"
                        >
                            Simpan &amp; Isi Materi
                        </button>
                    </div>
                </form>
            </Modal>

            <ConfirmModal
                open={deleteChapterTarget !== null}
                onClose={() => setDeleteChapterTarget(null)}
                onConfirm={confirmDeleteChapter}
                processing={deletingItem}
                title="Hapus Pertemuan Praktik?"
                description={
                    deleteChapterTarget
                        ? `Pertemuan ${deleteChapterTarget.meeting_number} ("${deleteChapterTarget.title}") beserta seluruh ${deleteChapterTarget.lessons.length} modul dan progres mahasiswa di dalamnya akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Pertemuan"
            />

            <ConfirmModal
                open={deleteLessonTarget !== null}
                onClose={() => setDeleteLessonTarget(null)}
                onConfirm={confirmDeleteLesson}
                processing={deletingItem}
                title="Hapus Modul?"
                description={
                    deleteLessonTarget
                        ? `Modul "${deleteLessonTarget.title}" beserta soal kuis dan progres mahasiswa pada modul ini akan dihapus permanen.`
                        : ''
                }
                confirmLabel="Ya, Hapus Modul"
            />

            {chapters.length === 0 ? (
                <div className="card-surface border-2 border-dashed border-[#DCE4E0] p-10 text-center">
                    <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-[#ECF2F0] text-[#0E4D45]">
                        <BookPlus className="h-6 w-6" />
                    </span>
                    <h3 className="mt-3 text-sm font-semibold text-[#112420]">
                        Belum Ada Pertemuan Praktik
                    </h3>
                    <p className="mx-auto mt-1 max-w-md text-xs text-slate-500">
                        Pertemuan dibuat sesuai kebutuhan saja. Jika minggu ini ada sesi praktik, studi kasus, UTS, atau UAS, klik tombol di bawah untuk membuatnya.
                    </p>
                    <button
                        type="button"
                        onClick={() => {
                            setMeetingNumber('1');
                            setShowCreateForm(true);
                        }}
                        className="mt-4 inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white shadow-sm hover:bg-[#0B3E38]"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        <span>Buat Pertemuan Pertama</span>
                    </button>
                </div>
            ) : (
                <div className="space-y-3.5">
                    {chapters.map((ch, chIdx) => {
                        const filledCount = ch.lessons.filter((l) => l.has_content).length;
                        const isPanelOpen = openBundleChapterId === ch.id;

                        return (
                            <section key={ch.id} className="card-surface overflow-hidden">
                                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#EEF2EF] bg-[#FAFBF9] px-5 py-3.5 sm:px-6">
                                    <div className="flex flex-wrap items-center gap-2.5">
                                        <span className="rounded-full bg-[#0E4D45] px-2.5 py-0.5 font-mono text-[11px] font-bold text-white">
                                            Pertemuan {ch.meeting_number}
                                        </span>
                                        <h3 className="text-sm font-semibold text-[#112420]">{ch.title}</h3>
                                        {ch.chapter_type !== 'regular' && (
                                            <StatusBadge status={ch.chapter_type} />
                                        )}
                                        <span
                                            className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                                                ch.lessons.length === 0
                                                    ? 'border border-amber-200 bg-amber-50 text-amber-800'
                                                    : filledCount === ch.lessons.length
                                                      ? 'bg-[#ECF2F0] text-[#0E4D45]'
                                                      : 'bg-slate-100 text-slate-700'
                                            }`}
                                        >
                                            {ch.lessons.length === 0
                                                ? 'Belum ada modul'
                                                : `${filledCount}/${ch.lessons.length} terisi`}
                                        </span>
                                    </div>

                                    <div className="flex flex-wrap items-center gap-1.5">
                                        {courseId !== undefined && (
                                            <button
                                                type="button"
                                                onClick={() => handleToggleUnlock(ch)}
                                                title={
                                                    ch.is_unlocked
                                                        ? `Tutup pertemuan ini untuk kelas ${classroomCode ?? ''}`
                                                        : `Buka pertemuan ini untuk kelas ${classroomCode ?? ''}`
                                                }
                                                className={`inline-flex items-center gap-1 rounded-full px-3 py-1.5 text-[11px] font-semibold transition-colors ${
                                                    ch.is_unlocked
                                                        ? 'bg-[#0E4D45] text-white hover:bg-[#0B3E38]'
                                                        : 'bg-[#F6D87A] text-[#3B2E06] hover:bg-[#E7C663]'
                                                }`}
                                            >
                                                {ch.is_unlocked ? (
                                                    <>
                                                        <LockOpen className="h-3 w-3" />
                                                        <span>Terbuka</span>
                                                    </>
                                                ) : (
                                                    <>
                                                        <Lock className="h-3 w-3" />
                                                        <span>Draft (Terkunci)</span>
                                                    </>
                                                )}
                                            </button>
                                        )}

                                        <button
                                            type="button"
                                            role="switch"
                                            aria-checked={!ch.allow_code_copy}
                                            onClick={() => handleToggleCodeCopy(ch)}
                                            title={
                                                !ch.allow_code_copy
                                                    ? 'Anti-Copy AKTIF (mahasiswa tidak bisa menyalin kode) — klik untuk menonaktifkan'
                                                    : 'Anti-Copy NONAKTIF (mahasiswa boleh menyalin kode) — klik untuk mengaktifkan'
                                            }
                                            className="inline-flex items-center gap-2 rounded-full border border-[#DCE4E0] bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-700 transition-colors hover:border-[#0E4D45]"
                                        >
                                            <span className={!ch.allow_code_copy ? 'text-[#0E4D45]' : 'text-slate-500'}>
                                                Anti-Copy
                                            </span>
                                            <span
                                                className={`relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors ${
                                                    !ch.allow_code_copy ? 'bg-[#0E4D45]' : 'bg-slate-300'
                                                }`}
                                            >
                                                <span
                                                    className={`inline-block h-3 w-3 rounded-full bg-white shadow-xs transition-transform ${
                                                        !ch.allow_code_copy ? 'translate-x-3.5' : 'translate-x-0.5'
                                                    }`}
                                                />
                                            </span>
                                        </button>

                                        <button
                                            type="button"
                                            onClick={() => setAddingLessonChapter(ch)}
                                            className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1.5 text-[11px] font-semibold text-[#0E4D45] hover:border-[#0E4D45] hover:bg-[#ECF2F0]"
                                        >
                                            <Plus className="h-3 w-3" />
                                            <span>Tambah Modul</span>
                                        </button>

                                        {ch.lessons.length > 0 && (
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    setOpenBundleChapterId((prev) =>
                                                        prev === ch.id ? null : ch.id,
                                                    )
                                                }
                                                className={`inline-flex items-center gap-1 rounded-full px-3 py-1.5 text-[11px] font-semibold transition-colors ${
                                                    isPanelOpen
                                                        ? 'bg-[#0E4D45] text-white'
                                                        : 'border border-[#DCE4E0] bg-white text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45]'
                                                }`}
                                            >
                                                <Sparkles className="h-3 w-3" />
                                                <span>Prompt &amp; Import .md</span>
                                                {isPanelOpen ? (
                                                    <ChevronUp className="h-3 w-3" />
                                                ) : (
                                                    <ChevronDown className="h-3 w-3" />
                                                )}
                                            </button>
                                        )}

                                        <button
                                            type="button"
                                            onClick={() => startEditChapter(ch)}
                                            title="Edit nomor / judul pertemuan"
                                            className="flex h-7 w-7 items-center justify-center rounded-full text-slate-400 hover:bg-white hover:text-[#0E4D45]"
                                        >
                                            <Pencil className="h-3.5 w-3.5" />
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => setDeleteChapterTarget(ch)}
                                            title={`Hapus Pertemuan ${ch.meeting_number}`}
                                            className="flex h-7 w-7 items-center justify-center rounded-full text-slate-400 hover:bg-red-50 hover:text-red-600"
                                        >
                                            <Trash2 className="h-3.5 w-3.5" />
                                        </button>
                                    </div>
                                </div>

                                {isPanelOpen && ch.lessons.length > 0 && (
                                    <ChapterBundlePanel
                                        curriculumTitle={curriculumTitle}
                                        aiContext={aiContext ?? ''}
                                        chapters={chapters}
                                        chapterIdx={chIdx}
                                        courseId={courseId}
                                        pageError={errors.chapter_file}
                                    />
                                )}

                                {ch.lessons.length === 0 ? (
                                    <div className="px-6 py-4">
                                        <p className="text-xs text-slate-500">
                                            Belum ada modul praktik (belum tampil di Reader mahasiswa). Klik <strong className="text-slate-700">+ Tambah Modul</strong> di kanan atas untuk menambahkan modul manual atau import <code className="font-mono">.md</code>.
                                        </p>
                                    </div>
                                ) : (
                                    <div className="divide-y divide-[#F0F4F2]">
                                        {ch.lessons.map((l) => (
                                            <div
                                                key={l.id}
                                                className="flex flex-wrap items-center justify-between gap-3 px-6 py-3.5 hover:bg-[#F5F6F1]/70"
                                            >
                                                <div>
                                                    <div className="flex flex-wrap items-center gap-2">
                                                        <span className="text-sm font-semibold text-[#112420]">
                                                            {l.title}
                                                        </span>
                                                        <StatusBadge status={l.track} />
                                                        {l.has_content ? (
                                                            <span className="rounded-full bg-[#ECF2F0] px-2 py-0.5 text-[10px] font-semibold text-[#0E4D45]">
                                                                Materi terisi
                                                            </span>
                                                        ) : (
                                                            <span className="rounded-full bg-amber-50 px-2 py-0.5 text-[10px] font-medium text-amber-700">
                                                                Belum diisi
                                                            </span>
                                                        )}
                                                    </div>
                                                    <p className="mt-0.5 text-xs text-slate-500">
                                                        Verifikasi:{' '}
                                                        <strong>
                                                            {l.verification_type === 'checkpoint'
                                                                ? 'Checkpoint Praktik'
                                                                : l.verification_type === 'none'
                                                                  ? 'Tanpa Verifikasi'
                                                                  : `Mini Kuis (${l.quiz_count} soal)`}
                                                        </strong>{' '}
                                                        · {l.estimated_minutes} menit ·{' '}
                                                        <code className="font-mono text-[11px] text-slate-400">
                                                            {l.slug}
                                                        </code>
                                                    </p>
                                                </div>
                                                <div className="flex items-center gap-1.5">
                                                    <Link
                                                        href={`/admin/lessons/${l.id}/edit`}
                                                        className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-3.5 py-1.5 text-xs font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                                    >
                                                        <Pencil className="h-3.5 w-3.5" />
                                                        <span>Edit Materi</span>
                                                    </Link>
                                                    <button
                                                        type="button"
                                                        onClick={() => setDeleteLessonTarget(l)}
                                                        title={`Hapus modul ${l.title}`}
                                                        className="flex h-8 w-8 items-center justify-center rounded-full text-slate-400 transition-colors hover:bg-red-50 hover:text-red-600"
                                                    >
                                                        <Trash2 className="h-3.5 w-3.5" />
                                                    </button>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </section>
                        );
                    })}
                </div>
            )}
        </div>
    );
}
