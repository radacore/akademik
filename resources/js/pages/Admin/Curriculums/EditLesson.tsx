import { Form, Link, router, usePage } from '@inertiajs/react';
import {
    AlertCircle,
    ArrowLeft,
    Bot,
    Check,
    CheckCircle2,
    Copy,
    Download,
    ExternalLink,
    FileCode2,
    ImagePlus,
    Network,
    RotateCcw,
    Upload,
} from 'lucide-react';
import { type ChangeEvent, type FormEvent, useEffect, useMemo, useRef, useState } from 'react';

import { Modal } from '../../../components/Modal';
import { AppLayout } from '../../../layouts/AppLayout';
import type { SharedPageProps } from '../../../types/app';

function previewLessonSlug(meetingNumber: number, title: string): string {
    const base = title
        .trim()
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, '')
        .slice(0, 80)
        .replace(/-+$/, '');
    return `p${meetingNumber}-${base || 'modul'}`;
}

function readXSRFToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

interface LessonModel {
    id: number;
    slug: string;
    title: string;
    content_md: string;
    attachment_path?: string | null;
    attachment_name?: string | null;
    track: string;
    verification_type: string;
    checkpoint_prompt: string | null;
    min_quiz_score: number;
    estimated_minutes: number;
}

interface ChapterModel {
    meeting_number: number;
    title: string;
    chapter_type?: string;
}

interface SiblingLessonView {
    id: number;
    slug: string;
    title: string;
    track: string;
    verification_type: string;
    content_summary: string;
}

interface ChapterNeighborView {
    meeting_number: number;
    title: string;
}

interface LinkedCoursePreview {
    id: number;
    title: string;
    classroom_code: string;
}

interface QuizQuestionView {
    id: number;
    question_text: string;
    options: { key: string; text: string }[];
    correct_key: string;
    explanation: string;
}

interface PromptDraftContext {
    curriculumTitle: string;
    curriculumContext: string;
    chapter: ChapterModel;
    prevChapter: ChapterNeighborView | null;
    nextChapter: ChapterNeighborView | null;
    slug: string;
    lessonId: number;
    title: string;
    track: string;
    verificationType: string;
    checkpointPrompt: string;
    minQuizScore: number;
    estimatedMinutes: number;
    questions: QuizQuestionView[];
    siblingLessons: SiblingLessonView[];
    includeQuizJSON: boolean;
}

function buildLessonAIPrompt(ctx: PromptDraftContext): string {
    const isUTS = ctx.chapter.chapter_type === 'uts' || ctx.chapter.meeting_number === 8;
    const isUAS = ctx.chapter.chapter_type === 'uas' || ctx.chapter.meeting_number === 16;
    const meetingKind = isUTS
        ? 'Ujian Tengah Semester (UTS)'
        : isUAS
          ? 'Ujian Akhir Semester (UAS)'
          : 'Perkuliahan Reguler';

    const trackLabel =
        ctx.track === 'extension'
            ? 'Ekstensi (Pendalaman Lanjutan / Studi Kasus Kompleks)'
            : 'Inti (Core / Fondasi Wajib)';

    const trackGuidance =
        ctx.track === 'extension'
            ? 'Karena ini modul EKSTENSI, fokuskan pembahasan pada pendalaman lanjutan, analisis kasus kompleks, perbandingan pendekatan/best practice industri, edge-case, dan tantangan mandiri tingkat lanjut.'
            : 'Karena ini modul INTI (Core), bangun pemahaman dari fondasi konsep secara runtut, gunakan analogi sederhana sebelum istilah teknis, sertakan contoh bertahap yang mudah diikuti pemula, dan latihan terpandu.';

    const currentIdx = ctx.siblingLessons.findIndex((s) => s.id === ctx.lessonId);
    const precedingSiblings =
        currentIdx > 0 ? ctx.siblingLessons.slice(0, currentIdx) : [];
    const followingSiblings =
        currentIdx >= 0 ? ctx.siblingLessons.slice(currentIdx + 1) : [];

    const precedingWithSummary = precedingSiblings.filter((s) => s.content_summary.trim() !== '');

    const chainBlockParts: string[] = [];
    if (ctx.curriculumContext.trim() !== '') {
        chainBlockParts.push(
            `BENANG MERAH MATA KULIAH (WAJIB DIJAGA KONSISTENSINYA):\n${ctx.curriculumContext.trim()}`,
        );
    }

    const neighborLines: string[] = [];
    if (ctx.prevChapter) {
        neighborLines.push(`- Pertemuan Praktik Sebelumnya (P${ctx.prevChapter.meeting_number}): ${ctx.prevChapter.title}`);
    }
    if (ctx.nextChapter) {
        neighborLines.push(`- Pertemuan Praktik Berikutnya (P${ctx.nextChapter.meeting_number}): ${ctx.nextChapter.title}`);
    }
    if (neighborLines.length > 0) {
        chainBlockParts.push(`POSISI DALAM ALUR PERTEMUAN PRAKTIK:\n${neighborLines.join('\n')}`);
    }

    if (precedingWithSummary.length > 0) {
        const summaries = precedingWithSummary
            .map(
                (s, idx) =>
                    `${idx + 1}. "${s.title}" (${s.track === 'extension' ? 'Ekstensi' : 'Inti'})\n   ${s.content_summary.replace(/\n/g, '\n   ')}`,
            )
            .join('\n');
        chainBlockParts.push(
            `KONTEKS MODUL SEBELUMNYA DI PERTEMUAN ${ctx.chapter.meeting_number} (SUDAH DIPELAJARI MAHASISWA):\n${summaries}\n-> WAJIB NYAMBUNG: Lanjutkan langsung menggunakan kerangka, terminologi, dan studi kasus dari modul sebelumnya di atas. JANGAN mengulang definisi dasar yang sudah dijelaskan.`,
        );
    } else if (precedingSiblings.length > 0) {
        chainBlockParts.push(
            `MODUL SEBELUMNYA DI PERTEMUAN ${ctx.chapter.meeting_number}: ${precedingSiblings
                .map((s) => `"${s.title}"`)
                .join('; ')} -> Pastikan modul ini langsung melanjutkan topik tersebut tanpa mengulang pengantar dasar.`,
        );
    }

    if (followingSiblings.length > 0) {
        chainBlockParts.push(
            `MODUL BERIKUTNYA DI PERTEMUAN ${ctx.chapter.meeting_number}: ${followingSiblings
                .map((s) => `"${s.title}" (${s.track === 'extension' ? 'Ekstensi' : 'Inti'})`)
                .join('; ')} -> Jaga ruang lingkup modul ini agar tidak mengambil porsi materi modul berikutnya.`,
        );
    }

    const contextSection = chainBlockParts.length > 0 ? `\n\n${chainBlockParts.join('\n\n')}` : '';

    const structureRule =
        isUTS || isUAS
            ? `1. STRUKTUR HEADING & ALUR EVALUASI:
   - Jangan menulis heading # (H1) karena judul modul sudah ditampilkan otomatis oleh LabWeb.
   - Awali dengan callout "> [!TUJUAN] Tujuan Evaluasi" lalu gunakan heading ## Langkah 1 - Ruang Lingkup & Tujuan Evaluasi, ## Langkah 2 - Spesifikasi Proyek & File Starter, ## Langkah 3 - Tahapan Pengerjaan Bertahap, dan ## Langkah 4 - Kriteria Penilaian & Aturan Keaslian Berbasis NIM.
   - Batasi subheading ### maksimal 2-3 per langkah agar panel "ON THIS PAGE" tetap ringkas.`
            : `1. STRUKTUR HEADING & ALUR STEP-BY-STEP (WAJIB SEPERTI PERTEMUAN 9–14):
   - Jangan menulis heading # (H1) karena judul modul sudah ditampilkan otomatis oleh LabWeb.
   - Awali halaman dengan 2 callout pembuka:
     a) "> [!TUJUAN] Tujuan Belajar Pertemuan ${ctx.chapter.meeting_number}" (3-4 poin hasil belajar konkret).
     b) "> [!TIP] Aturan Praktik Step-by-Step di Live Playground" (jelaskan bahwa Live Playground sengaja dimulai dari file starter kosong agar mahasiswa mengetik sendiri tahap demi tahap, bukan melihat hasil jadi).
   - Susun materi menjadi 7 hingga 9 langkah yang runtut (sesuai estimasi ~${ctx.estimatedMinutes} menit):
     • ## Langkah 1 - Pengenalan Konsep Singkat, Diagram Mermaid, Tabel Properti/Tag Inti, & File Starter
     • ## Langkah 2 s.d. Langkah 4 - Mengetik Struktur HTML secara bertahap (pecah per bagian kecil: misal Header/Navbar, Isi Utama/Kartu, Form/Footer)
     • ## Langkah 5 s.d. Langkah 7/8 - Mengetik Styling CSS (dan JavaScript jika relevan) secara bertahap dalam potongan pendek (10–30 baris per blok)
     • ## Langkah Terakhir - Eksperimen & Tantangan Modifikasi Mandiri (Unik per Mahasiswa / Anti-Sontek Berbasis NIM)`;

    let verificationRule = '';
    const hasExistingQuizzes = ctx.questions.length > 0;

    if (ctx.verificationType === 'quiz') {
        if (hasExistingQuizzes && !ctx.includeQuizJSON) {
            const existingList = ctx.questions
                .map((q, idx) => `   ${idx + 1}. ${q.question_text}`)
                .join('\n');
            verificationRule = `
7. STATUS MINI KUIS (SUDAH TERSEDIA DI DATABASE):
   - Modul ini SUDAH memiliki ${ctx.questions.length} soal Mini Kuis aktif dengan skor minimum kelulusan ${ctx.minQuizScore}%.
   - JANGAN menyertakan blok <!-- LABWEB_QUIZ_JSON ... --> di akhir file agar soal kuis yang sudah ada tidak tertimpa.
   - Pastikan seluruh konsep pada soal kuis berikut dijelaskan secara alami di dalam materi:
${existingList}`;
        } else {
            const quizActionNote = hasExistingQuizzes
                ? `mengganti ${ctx.questions.length} soal Mini Kuis lama`
                : 'mengisi Mini Kuis modul ini yang saat ini masih kosong';
            verificationRule = `
7. MINI KUIS (WAJIB DISERTAKAN — ${quizActionNote}):
   - Di bagian PALING BAWAH file .md, sertakan tepat 3 soal Mini Kuis pilihan ganda yang praktis dan menguji pemahaman langsung dari kode yang baru diketik mahasiswa (target skor lulus ${ctx.minQuizScore}%) dalam blok komentar JSON persis berformat berikut:

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Pertanyaan 1 sesuai materi praktik ${ctx.title}...",
    "options": [
      { "key": "a", "text": "Pilihan A" },
      { "key": "b", "text": "Pilihan B" },
      { "key": "c", "text": "Pilihan C" },
      { "key": "d", "text": "Pilihan D" }
    ],
    "correct_key": "a",
    "explanation": "Penjelasan singkat mengapa pilihan A benar."
  }
]
-->`;
        }
    } else if (ctx.verificationType === 'checkpoint') {
        const cpPrompt = ctx.checkpointPrompt.trim();
        verificationRule = `
7. VERIFIKASI CHECKPOINT PRAKTIK (TANPA MINI KUIS):
   - Modul ini menggunakan verifikasi Checkpoint Praktik, sehingga JANGAN menyertakan blok <!-- LABWEB_QUIZ_JSON ... -->.
   - Tutup materi dengan panduan hasil akhir yang perlu ditunjukkan/dilaporkan mahasiswa sesuai instruksi checkpoint${
       cpPrompt ? ` berikut:\n   "${cpPrompt}"` : ' modul ini.'
   } (DILARANG memakai daftar "- [ ]" Checklist Mandiri).`;
    } else {
        verificationRule = `
7. TANPA GERBANG VERIFIKASI (TANPA MINI KUIS):
   - Modul ini tidak menggunakan Mini Kuis, sehingga JANGAN menyertakan blok <!-- LABWEB_QUIZ_JSON ... -->.`;
    }

    return `Tolong buatkan 1 file Markdown (.md) modul praktikum yang SANGAT DETAIL, RINGAN, VISUAL, RAMAH PEMULA, dan 100% SIAP PRAKTIK DI LIVE PLAYGROUND LABWEB (tanpa instalasi lokal) untuk modul berikut:

- Mata Kuliah / Kurikulum : ${ctx.curriculumTitle}
- Pertemuan ke-${ctx.chapter.meeting_number}          : ${ctx.chapter.title} (${meetingKind})
- Judul Modul             : ${ctx.title}
- Jalur Modul             : ${trackLabel}
- Estimasi Belajar        : ${ctx.estimatedMinutes} menit
- Nama File Output        : ${ctx.slug}.md${contextSection}

ATURAN WAJIB STANDAR MODUL PRAKTIKUM LABWEB (WAJIB DIPATUHI 100%):
${structureRule}

2. ATURAN LIVE PLAYGROUND & FILE STARTER KOSONG (SANGAT PENTING!):
   - Semua kode HARUS berjalan 100% langsung di browser lewat **Live Playground** LabWeb (HTML/CSS/JS statis). DILARANG menyuruh mahasiswa menginstal VS Code, Live Server, Node.js, atau membuat folder di laptop!
   - **HANYA di Langkah 1** gunakan blok kode BER-NAMA FILE (\`\`\`html:index.html, \`\`\`css:styles.css, dan \`\`\`js:app.js jika ada JavaScript) sebagai **FILE STARTER MINIMAL/KOSONG** (hanya kerangka <!DOCTYPE html>, link ke styles.css, reset CSS dasar, dan komentar penanda seperti \`<!-- LANGKAH 2: Ketik ... di bawah baris ini -->\`).
   - Karena LabWeb otomatis memuat blok kode bernama file ke Live Playground, aturan ini menjamin saat mahasiswa membuka Live Playground, halamannya masih kosong sehingga mereka **WAJIB MENGETIK SENDIRI** dari awal!
   - **Di Langkah 2 sampai Langkah 8**, semua potongan kode WAJIB ditulis **TANPA NAMA FILE** (cukup \`\`\`html, \`\`\`css, atau \`\`\`js) agar tidak menimpa starter Playground.
   - Pecah kode menjadi potongan pendek & ringan (rata-rata 10–30 baris per blok; jika agak panjang bagi jadi sub-bagian 6A & 6B).
   - Di setiap langkah, sebutkan dengan jelas: (a) tab mana yang dibuka (\`index.html\` / \`styles.css\` / \`app.js\`), (b) persis di bawah komentar/bagian mana kode harus diketik, dan (c) tutup dengan callout \`> [!TIP] Cek Hasil Preview Langkah X\` yang menjelaskan perubahan visual apa yang seharusnya langsung terlihat di layar Preview kanan.

3. GAYA BAHASA & KEDALAMAN ISI:
   - ${trackGuidance}
   - Gunakan bahasa Indonesia yang santai, jelas, tidak kaku, dan ramah mahasiswa pemula. Hindari jargon berat yang membingungkan; selalu beri analogi sederhana sebelum memperkenalkan properti/tag baru.
   - Materi harus berdiri sendiri (JANGAN membahas atau menyebut pertemuan sebelumnya seperti P1–P8 atau UTS agar cocok untuk dosen tandem).

4. LANGKAH TERAKHIR WAJIB: EKSPERIMEN & TANTANGAN MODIFIKASI MANDIRI UNIK BERBASIS NIM (ANTI-SONTEK!):
   Buat langkah terakhir agar **TIDAK ADA DUA MAHASISWA YANG HASILNYA SAMA**, dengan struktur wajib berikut:
   - Callout pembuka \`> [!PENTING] Aturan Karya Unik — Tidak Boleh Sama dengan Teman Lain!\`.
   - **### 1. Identitas Asli & NIM Wajib Tampil:** Wajib menampilkan Nama Lengkap asli & NIM lengkap di halaman (misal di badge/hero) dan di bagian footer (\`Dibuat oleh [Nama Lengkap] ([NIM]) · Pertemuan ${ctx.chapter.meeting_number}\`).
   - **### 2. Warna Tema Wajib Mengikuti Digit Terakhir NIM (0–9):** Sertakan tabel GFM 10 palet warna hex berikut:
     0: Biru Navy (#1e3a8a), 1: Ungu Royal (#5b21b6), 2: Merah Marun (#881337), 3: Hijau Teal (#115e59), 4: Cokelat Kopi (#78350f), 5: Hijau Zaitun (#365314), 6: Biru Laut Gelap (#075985), 7: Indigo Gelap (#312e81), 8: Abu Slate Gelap (#1e293b), 9: Magenta Gelap (#701a75).
   - **### 3. Variasi Bentuk / Layout / Logika Mengikuti NIM Genap vs Ganjil:** Berikan 2 aturan modifikasi CSS/HTML/JS yang berbeda nyata untuk NIM berakhiran Genap (0,2,4,6,8) vs Ganjil (1,3,5,7,9).
   - **### 4. Topik / Konten / Fitur Tambahan Unik Mengikuti Digit ke-2 dari Belakang NIM:** Berikan 5 pilihan topik/kategori/fitur berbeda untuk angka (0 atau 5), (1 atau 6), (2 atau 7), (3 atau 8), dan (4 atau 9).
   - Tutup dengan callout \`> [!PERHATIAN] Pemeriksaan Keaslian Karya\`.

5. LARANGAN KERAS (JANGAN DILANGGAR):
   - DILARANG membuat bagian \`Checklist Mandiri\` atau daftar \`- [ ] ...\` karena kotak centang Markdown tidak bisa diklik oleh mahasiswa di Reader.
   - DILARANG menaruh tabel GFM di dalam blockquote (\`>\`). Tulis tabel di level utama dengan baris kosong sebelum & sesudahnya.
   - DILARANG menggambar diagram ASCII art di dalam blok kode.

6. KARTU CALLOUT & DIAGRAM MERMAID SVG:
   - Gunakan kartu callout akademik LabWeb: \`> [!TUJUAN]\`, \`> [!STUDI-KASUS]\`, \`> [!TIP]\`, \`> [!PERHATIAN]\`, \`> [!PENTING]\`.
   - Sertakan minimal 1 diagram alur visual menggunakan blok Mermaid SVG asli:
     \`\`\`mermaid:judul-diagram-singkat
     flowchart LR
         A["Label A (pakai tanda kutip jika ada tanda kurung)"] --> B["Label B"]
     \`\`\`${verificationRule}

OUTPUT YANG DIINGINKAN:
Simpan hasilnya sebagai file "${ctx.slug}.md" yang siap saya upload langsung ke tombol Import Markdown (.md) di LabWeb.`;
}

export default function EditLesson({
    curriculum,
    chapter,
    lesson,
    questions,
    sibling_lessons = [],
    linked_courses = [],
    prev_chapter = null,
    next_chapter = null,
}: {
    curriculum: { id: number; title: string; ai_context?: string | null };
    chapter: ChapterModel;
    lesson: LessonModel;
    questions: QuizQuestionView[];
    sibling_lessons?: SiblingLessonView[];
    linked_courses?: LinkedCoursePreview[];
    prev_chapter?: ChapterNeighborView | null;
    next_chapter?: ChapterNeighborView | null;
}) {
    const pageErrors = (usePage<SharedPageProps>().props.errors ?? {}) as Record<string, string>;

    const [title, setTitle] = useState(lesson.title);
    const [contentMD, setContentMD] = useState(lesson.content_md);
    const [track, setTrack] = useState(lesson.track);
    const [verificationType, setVerificationType] = useState(lesson.verification_type);
    const [minQuizScore, setMinQuizScore] = useState(lesson.min_quiz_score);
    const [estimatedMinutes, setEstimatedMinutes] = useState(lesson.estimated_minutes);
    const [checkpointPrompt, setCheckpointPrompt] = useState(lesson.checkpoint_prompt ?? '');

    const [includeQuizJSON, setIncludeQuizJSON] = useState(
        lesson.verification_type === 'quiz' && questions.length === 0,
    );
    const [isPromptEditedManually, setIsPromptEditedManually] = useState(false);

    useEffect(() => {
        setTitle(lesson.title);
        setContentMD(lesson.content_md);
        setTrack(lesson.track);
        setVerificationType(lesson.verification_type);
        setMinQuizScore(lesson.min_quiz_score);
        setEstimatedMinutes(lesson.estimated_minutes);
        setCheckpointPrompt(lesson.checkpoint_prompt ?? '');
        setIncludeQuizJSON(lesson.verification_type === 'quiz' && questions.length === 0);
        setIsPromptEditedManually(false);
    }, [
        lesson.id,
        lesson.title,
        lesson.content_md,
        lesson.track,
        lesson.verification_type,
        lesson.min_quiz_score,
        lesson.estimated_minutes,
        lesson.checkpoint_prompt,
        questions.length,
    ]);

    const defaultPrompt = useMemo(
        () =>
            buildLessonAIPrompt({
                curriculumTitle: curriculum.title,
                curriculumContext: curriculum.ai_context ?? '',
                chapter,
                prevChapter: prev_chapter,
                nextChapter: next_chapter,
                slug: previewLessonSlug(chapter.meeting_number, title.trim() || lesson.title),
                lessonId: lesson.id,
                title: title.trim() || lesson.title,
                track,
                verificationType,
                checkpointPrompt,
                minQuizScore,
                estimatedMinutes,
                questions,
                siblingLessons: sibling_lessons,
                includeQuizJSON,
            }),
        [
            curriculum.title,
            curriculum.ai_context,
            chapter,
            prev_chapter,
            next_chapter,
            lesson.slug,
            lesson.id,
            lesson.title,
            title,
            track,
            verificationType,
            checkpointPrompt,
            minQuizScore,
            estimatedMinutes,
            questions,
            sibling_lessons,
            includeQuizJSON,
        ],
    );

    const chainedPrevCount = useMemo(() => {
        const idx = sibling_lessons.findIndex((s) => s.id === lesson.id);
        if (idx <= 0) return 0;
        return sibling_lessons.slice(0, idx).filter((s) => s.content_summary.trim() !== '').length;
    }, [sibling_lessons, lesson.id]);

    const [mdFile, setMdFile] = useState<File | null>(null);
    const [importing, setImporting] = useState(false);
    const [showQuizImportModal, setShowQuizImportModal] = useState(false);
    const [quizFile, setQuizFile] = useState<File | null>(null);
    const [quizJSONText, setQuizJSONText] = useState('');
    const [quizImportMode, setQuizImportMode] = useState<'replace' | 'append'>('replace');
    const [importingQuiz, setImportingQuiz] = useState(false);
    const [uploadingImage, setUploadingImage] = useState(false);
    const [imageError, setImageError] = useState<string | null>(null);
    const contentTextareaRef = useRef<HTMLTextAreaElement | null>(null);
    const [promptText, setPromptText] = useState(defaultPrompt);
    const [copiedPrompt, setCopiedPrompt] = useState(false);

    useEffect(() => {
        if (!isPromptEditedManually) {
            setPromptText(defaultPrompt);
        }
    }, [defaultPrompt, isPromptEditedManually]);

    function handleImportMD(e: FormEvent) {
        e.preventDefault();
        if (!mdFile) return;
        setImporting(true);
        router.post(
            `/admin/lessons/${lesson.id}/import`,
            { file: mdFile },
            {
                forceFormData: true,
                preserveScroll: true,
                onSuccess: () => setMdFile(null),
                onFinish: () => setImporting(false),
            },
        );
    }

    function handleImportQuizzes(e: FormEvent) {
        e.preventDefault();
        if (!quizFile && !quizJSONText.trim()) return;
        setImportingQuiz(true);
        router.post(
            `/admin/lessons/${lesson.id}/quizzes/import`,
            {
                file: quizFile ?? undefined,
                json_text: quizFile ? '' : quizJSONText,
                mode: quizImportMode,
            },
            {
                forceFormData: true,
                preserveScroll: true,
                onSuccess: () => {
                    setQuizFile(null);
                    setQuizJSONText('');
                    setShowQuizImportModal(false);
                },
                onFinish: () => setImportingQuiz(false),
            },
        );
    }

    function insertSnippetAtCursor(snippet: string) {
        const el = contentTextareaRef.current;
        if (!el) {
            setContentMD((prev) => `${prev.trimEnd()}\n\n${snippet}\n`);
            return;
        }
        const start = el.selectionStart ?? contentMD.length;
        const end = el.selectionEnd ?? contentMD.length;
        const before = contentMD.slice(0, start);
        const after = contentMD.slice(end);
        const prefix = before.endsWith('\n') || before.length === 0 ? '' : '\n\n';
        const suffix = after.startsWith('\n') || after.length === 0 ? '\n' : '\n\n';
        const nextVal = `${before}${prefix}${snippet}${suffix}${after}`;
        setContentMD(nextVal);
        requestAnimationFrame(() => {
            el.focus();
            const pos = before.length + prefix.length + snippet.length;
            el.setSelectionRange(pos, pos);
        });
    }

    async function handleUploadImage(e: ChangeEvent<HTMLInputElement>) {
        const file = e.target.files?.[0];
        e.target.value = '';
        if (!file) return;
        setUploadingImage(true);
        setImageError(null);
        try {
            const fd = new FormData();
            fd.append('image', file);
            const resp = await fetch(`/admin/lessons/${lesson.id}/images`, {
                method: 'POST',
                headers: {
                    'X-XSRF-TOKEN': readXSRFToken(),
                    Accept: 'application/json',
                },
                body: fd,
            });
            const data = (await resp.json()) as { markdown?: string; error?: string };
            if (!resp.ok || !data.markdown) {
                setImageError(data.error || 'Gagal mengunggah gambar ilustrasi.');
                return;
            }
            insertSnippetAtCursor(data.markdown);
        } catch {
            setImageError('Terjadi kesalahan jaringan saat mengunggah gambar.');
        } finally {
            setUploadingImage(false);
        }
    }

    function handleCopyPrompt() {
        void navigator.clipboard.writeText(promptText).then(() => {
            setCopiedPrompt(true);
            setTimeout(() => setCopiedPrompt(false), 1800);
        });
    }

    function handleToggleQuizJSON(checked: boolean) {
        setIncludeQuizJSON(checked);
        setIsPromptEditedManually(false);
    }

    function handleVerificationChange(nextType: string) {
        setVerificationType(nextType);
        setIncludeQuizJSON(nextType === 'quiz' && questions.length === 0);
        setIsPromptEditedManually(false);
    }

    const hasExistingQuizzes = questions.length > 0;
    const primaryLinkedCourse = linked_courses[0];

    return (
        <AppLayout
            heroEyebrow={`${curriculum.title} · Pertemuan ${chapter.meeting_number} (${chapter.title})`}
            heroTitle={`Edit Modul: ${title || lesson.title}`}
            heroActions={
                <>
                    {primaryLinkedCourse && (
                        <a
                            href={`/courses/${primaryLinkedCourse.id}/learn/${lesson.slug}`}
                            target="_blank"
                            rel="noopener noreferrer"
                            title={`Buka langsung di Reader Mahasiswa (${primaryLinkedCourse.classroom_code || primaryLinkedCourse.title})`}
                            className="inline-flex items-center gap-1.5 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#0E4D45] shadow-sm hover:bg-[#ECF2F0]"
                        >
                            <span>Reader {primaryLinkedCourse.classroom_code || 'Kelas'}</span>
                            <ExternalLink className="h-3.5 w-3.5" />
                        </a>
                    )}
                    <Link
                        href={`/admin/curriculums/${curriculum.id}`}
                        className="inline-flex items-center gap-2 rounded-full border border-white/20 bg-white/10 px-4 py-2.5 text-xs font-semibold text-white hover:bg-white/18"
                    >
                        <ArrowLeft className="h-3.5 w-3.5" />
                        <span>Kembali</span>
                    </Link>
                </>
            }
        >
            <div className="space-y-6">
                {linked_courses.length > 1 && (
                    <div className="flex flex-wrap items-center justify-end gap-2 rounded-2xl border border-[#DCE4E0] bg-white px-4 py-2.5 shadow-xs">
                        <span className="text-[11px] font-medium text-slate-500">Buka Reader Kelas:</span>
                        {linked_courses.map((co) => (
                            <a
                                key={co.id}
                                href={`/courses/${co.id}/learn/${lesson.slug}`}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-1 text-[11px] font-semibold text-[#0E4D45] transition-colors hover:border-[#0E4D45] hover:bg-[#ECF2F0]"
                            >
                                <span>
                                    {co.classroom_code ? `${co.classroom_code} · ` : ''}
                                    {co.title}
                                </span>
                                <ExternalLink className="h-3 w-3" />
                            </a>
                        ))}
                    </div>
                )}

                <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
                            <section className="card-surface animate-card stagger-1 flex flex-col justify-between p-6 lg:col-span-5">
                                <div>
                                    <div className="flex items-center gap-3">
                                        <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                                            <FileCode2 className="h-5 w-5" />
                                        </span>
                                        <div>
                                            <h2 className="text-base font-semibold text-[#112420]">
                                                Import Materi Markdown (.md)
                                            </h2>
                                            <p className="text-xs text-slate-500">
                                                Unggah file <code className="font-mono">.md</code> untuk mengisi konten
                                                modul &amp; soal kuis otomatis.
                                            </p>
                                        </div>
                                    </div>

                                    <div className="mt-4">
                                        <a
                                            href={`/admin/lessons/${lesson.id}/template`}
                                            className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-4 py-2 text-xs font-semibold text-[#0E4D45] hover:bg-[#DCEBE6]"
                                        >
                                            <Download className="h-3.5 w-3.5" />
                                            <span>Unduh Template Markdown (.md)</span>
                                        </a>
                                    </div>

                                    <form onSubmit={handleImportMD} className="mt-4 space-y-3">
                                        <label className="block cursor-pointer rounded-2xl border-2 border-dashed border-[#DCE4E0] bg-[#FAFBF9] p-5 text-center transition-colors hover:border-[#0E4D45]">
                                            <Upload className="mx-auto h-6 w-6 text-[#0E4D45]" />
                                            <p className="mt-2 text-xs font-semibold text-[#112420]">
                                                {mdFile ? mdFile.name : 'Pilih file Markdown (.md / .txt)'}
                                            </p>
                                            <p className="mt-0.5 text-[11px] text-slate-500">
                                                {hasExistingQuizzes
                                                    ? `Kuis existing (${questions.length} soal) tetap aman bila file .md tanpa blok LABWEB_QUIZ_JSON`
                                                    : 'Otomatis memisahkan materi & blok LABWEB_QUIZ_JSON bila ada'}
                                            </p>
                                            <input
                                                type="file"
                                                accept=".md,.markdown,.txt,text/markdown,text/plain"
                                                className="hidden"
                                                onChange={(e) => setMdFile(e.target.files?.[0] ?? null)}
                                            />
                                        </label>

                                        {pageErrors.file && (
                                            <p className="text-xs font-medium text-red-600">{pageErrors.file}</p>
                                        )}

                                        <button
                                            type="submit"
                                            disabled={importing || !mdFile}
                                            className="w-full rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38] disabled:cursor-not-allowed disabled:opacity-50"
                                        >
                                            {importing ? 'Mengimpor Markdown...' : 'Import & Simpan Materi (.md)'}
                                        </button>
                                    </form>
                                </div>
                            </section>

                            <section className="card-surface animate-card stagger-2 flex flex-col p-6 lg:col-span-7">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div className="flex items-center gap-3">
                                        <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-[#F6D87A] text-[#3B2E06]">
                                            <Bot className="h-5 w-5" />
                                        </span>
                                        <div>
                                            <h2 className="text-base font-semibold text-[#112420]">
                                                Instruksi Prompt untuk AI Agent
                                            </h2>
                                            <p className="text-xs text-slate-500">
                                                Otomatis menyesuaikan modul, jalur, estimasi waktu, &amp; status soal
                                                kuis.
                                            </p>
                                        </div>
                                    </div>

                                    <div className="flex items-center gap-1.5">
                                        <button
                                            type="button"
                                            onClick={() => {
                                                setIsPromptEditedManually(false);
                                                setPromptText(defaultPrompt);
                                            }}
                                            title="Sinkronkan ulang prompt sesuai pengaturan modul"
                                            className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1.5 text-[11px] font-semibold text-slate-600 hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                        >
                                            <RotateCcw className="h-3 w-3" />
                                            <span>Reset</span>
                                        </button>
                                        <button
                                            type="button"
                                            onClick={handleCopyPrompt}
                                            className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-4 py-1.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                        >
                                            {copiedPrompt ? (
                                                <>
                                                    <Check className="h-3.5 w-3.5 text-[#F6D87A]" />
                                                    <span>Prompt Tersalin</span>
                                                </>
                                            ) : (
                                                <>
                                                    <Copy className="h-3.5 w-3.5" />
                                                    <span>Salin Instruksi</span>
                                                </>
                                            )}
                                        </button>
                                    </div>
                                </div>

                                <div className="mt-3.5 flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] px-3.5 py-2.5 text-xs">
                                    <div className="flex flex-wrap items-center gap-2">
                                        {verificationType === 'quiz' ? (
                                            hasExistingQuizzes ? (
                                                <span className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-2.5 py-1 text-[11px] font-semibold text-[#0E4D45]">
                                                    <CheckCircle2 className="h-3.5 w-3.5" />
                                                    <span>Kuis sudah ada ({questions.length} soal)</span>
                                                </span>
                                            ) : (
                                                <span className="inline-flex items-center gap-1.5 rounded-full bg-[#FEF3C7] px-2.5 py-1 text-[11px] font-semibold text-[#92400E]">
                                                    <AlertCircle className="h-3.5 w-3.5" />
                                                    <span>Belum ada soal kuis</span>
                                                </span>
                                            )
                                        ) : verificationType === 'checkpoint' ? (
                                            <span className="inline-flex items-center gap-1.5 rounded-full bg-[#ECF2F0] px-2.5 py-1 text-[11px] font-semibold text-[#0E4D45]">
                                                <CheckCircle2 className="h-3.5 w-3.5" />
                                                <span>Verifikasi: Checkpoint Praktik (tanpa kuis)</span>
                                            </span>
                                        ) : (
                                            <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-600">
                                                <span>Tanpa Gerbang Verifikasi</span>
                                            </span>
                                        )}
                                        {chainedPrevCount > 0 && (
                                            <span className="inline-flex items-center gap-1 rounded-full bg-[#ECF2F0] px-2.5 py-1 text-[11px] font-semibold text-[#0E4D45]">
                                                <CheckCircle2 className="h-3 w-3" />
                                                <span>Context Chain ({chainedPrevCount} modul sebelumnya)</span>
                                            </span>
                                        )}
                                        {curriculum.ai_context && (
                                            <span className="inline-flex items-center gap-1 rounded-full bg-[#F6D87A]/45 px-2.5 py-1 text-[11px] font-semibold text-[#3B2E06]">
                                                <span>Benang Merah aktif</span>
                                            </span>
                                        )}
                                        {isPromptEditedManually && (
                                            <span className="text-[11px] text-amber-700">
                                                · Diedit manual (klik Reset untuk sinkron ulang)
                                            </span>
                                        )}
                                    </div>

                                    {verificationType === 'quiz' && (
                                        <label className="inline-flex cursor-pointer items-center gap-2 text-[11px] font-medium text-slate-700 select-none">
                                            <input
                                                type="checkbox"
                                                checked={includeQuizJSON}
                                                onChange={(e) => handleToggleQuizJSON(e.target.checked)}
                                                className="h-3.5 w-3.5 rounded border-[#DCE4E0] accent-[#0E4D45]"
                                            />
                                            <span>
                                                {hasExistingQuizzes
                                                    ? 'Buat ulang & timpa kuis (LABWEB_QUIZ_JSON)'
                                                    : 'Minta AI buat soal kuis (LABWEB_QUIZ_JSON)'}
                                            </span>
                                        </label>
                                    )}
                                </div>

                                <textarea
                                    rows={11}
                                    value={promptText}
                                    onChange={(e) => {
                                        setPromptText(e.target.value);
                                        setIsPromptEditedManually(true);
                                    }}
                                    aria-label="Instruksi prompt AI agent untuk modul"
                                    className="mt-3 block w-full flex-1 rounded-2xl border border-[#DCE4E0] bg-[#FAFBF9] p-4 font-mono text-xs leading-relaxed text-[#112420] focus:border-[#0E4D45] focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#0E4D45]/15"
                                />
                            </section>
                        </div>

                        <div className="card-surface p-7">
                            <h2 className="text-base font-semibold text-[#112420]">
                                Editor Manual Pengaturan &amp; Konten Modul
                            </h2>
                            <Form
                                key={`${lesson.id}-${lesson.content_md.length}`}
                                action={`/admin/lessons/${lesson.id}`}
                                method="put"
                                className="mt-5 space-y-4"
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Judul Modul
                                            </label>
                                            <input
                                                name="title"
                                                type="text"
                                                required
                                                value={title}
                                                onChange={(e) => setTitle(e.target.value)}
                                                className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm"
                                            />
                                            <p className="mt-1.5 text-[11px] text-slate-500">
                                                Slug URL otomatis:{' '}
                                                <code className="rounded bg-[#ECF2F0] px-1.5 py-0.5 font-mono text-[#0E4D45]">
                                                    {previewLessonSlug(chapter.meeting_number, title || lesson.title)}
                                                </code>
                                            </p>
                                            {errors.title && (
                                                <p className="mt-1 text-xs text-red-600">{errors.title}</p>
                                            )}
                                        </div>

                                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-4">
                                            <div>
                                                <label className="block text-xs font-semibold text-slate-700">
                                                    Jalur Modul
                                                </label>
                                                <select
                                                    name="track"
                                                    value={track}
                                                    onChange={(e) => setTrack(e.target.value)}
                                                    className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-sm"
                                                >
                                                    <option value="core">Inti (Core)</option>
                                                    <option value="extension">Ekstensi</option>
                                                </select>
                                            </div>
                                            <div>
                                                <label className="block text-xs font-semibold text-slate-700">
                                                    Gerbang Verifikasi
                                                </label>
                                                <select
                                                    name="verification_type"
                                                    value={verificationType}
                                                    onChange={(e) => handleVerificationChange(e.target.value)}
                                                    className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 text-sm"
                                                >
                                                    <option value="quiz">Mini Kuis</option>
                                                    <option value="checkpoint">Checkpoint Praktik</option>
                                                    <option value="none">Tanpa Verifikasi</option>
                                                </select>
                                            </div>
                                            <div>
                                                <label className="block text-xs font-semibold text-slate-700">
                                                    Skor Min (%)
                                                </label>
                                                <input
                                                    name="min_quiz_score"
                                                    type="number"
                                                    min={50}
                                                    max={100}
                                                    value={minQuizScore}
                                                    onChange={(e) => setMinQuizScore(Number(e.target.value) || 0)}
                                                    className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 font-mono text-sm"
                                                />
                                            </div>
                                            <div>
                                                <label className="block text-xs font-semibold text-slate-700">
                                                    Estimasi (mnt)
                                                </label>
                                                <input
                                                    name="estimated_minutes"
                                                    type="number"
                                                    min={5}
                                                    max={180}
                                                    value={estimatedMinutes}
                                                    onChange={(e) => setEstimatedMinutes(Number(e.target.value) || 0)}
                                                    className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2 font-mono text-sm"
                                                />
                                            </div>
                                        </div>

                                        <div>
                                            <label className="block text-xs font-semibold text-slate-700">
                                                Instruksi Checkpoint (jika tipe Checkpoint Praktik)
                                            </label>
                                            <input
                                                name="checkpoint_prompt"
                                                type="text"
                                                value={checkpointPrompt}
                                                onChange={(e) => setCheckpointPrompt(e.target.value)}
                                                className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-sm"
                                            />
                                        </div>

                                        <div>
                                            <div className="flex flex-wrap items-center justify-between gap-2">
                                                <label className="block text-xs font-semibold text-slate-700">
                                                    Konten Materi (mendukung Diagram Mermaid SVG, Gambar, YouTube,
                                                    Callout Akademik, Tabel, &amp; Blok Kode)
                                                </label>
                                                <div className="flex flex-wrap items-center gap-1.5">
                                                    <label className="inline-flex cursor-pointer items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1 text-[11px] font-semibold text-[#0E4D45] transition-colors hover:border-[#0E4D45] hover:bg-[#ECF2F0]">
                                                        <ImagePlus className="h-3.5 w-3.5" />
                                                        <span>
                                                            {uploadingImage ? 'Mengunggah...' : 'Sisipkan Gambar'}
                                                        </span>
                                                        <input
                                                            type="file"
                                                            accept="image/png,image/jpeg,image/webp,image/gif"
                                                            className="hidden"
                                                            disabled={uploadingImage}
                                                            onChange={(e) => void handleUploadImage(e)}
                                                        />
                                                    </label>
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            insertSnippetAtCursor(
                                                                '```mermaid:diagram-alur\nflowchart LR\n    A["Input"] --> B["Proses"]\n    B --> C["Output"]\n```',
                                                            )
                                                        }
                                                        className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1 text-[11px] font-semibold text-slate-700 transition-colors hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                    >
                                                        <Network className="h-3.5 w-3.5" />
                                                        <span>+ Diagram Mermaid</span>
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            insertSnippetAtCursor(
                                                                '> [!STUDI-KASUS] Judul Studi Kasus\n> Tuliskan ringkasan studi kasus nyata di sini.',
                                                            )
                                                        }
                                                        className="inline-flex items-center gap-1 rounded-full border border-[#DCE4E0] bg-white px-3 py-1 text-[11px] font-semibold text-slate-700 transition-colors hover:border-[#0E4D45] hover:text-[#0E4D45]"
                                                    >
                                                        <span>+ Kartu Studi Kasus</span>
                                                    </button>
                                                </div>
                                            </div>
                                            {imageError && (
                                                <p className="mt-1 text-xs font-medium text-red-600">{imageError}</p>
                                            )}
                                            <textarea
                                                ref={contentTextareaRef}
                                                name="content_md"
                                                rows={16}
                                                required
                                                value={contentMD}
                                                onChange={(e) => setContentMD(e.target.value)}
                                                className="mt-2 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-3 font-mono text-xs leading-relaxed focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                                            />
                                        </div>

                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-full bg-[#0E4D45] px-6 py-2.5 text-sm font-semibold text-white hover:bg-[#0B3E38]"
                                        >
                                            {processing ? 'Menyimpan...' : 'Simpan Perubahan Materi'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>

                        <section className="card-surface p-6">
                            <div className="flex flex-wrap items-center justify-between gap-3">
                                <div>
                                    <h2 className="text-base font-semibold text-[#112420]">
                                        Soal Mini Kuis Tersimpan ({questions.length})
                                    </h2>
                                    <p className="text-xs text-slate-500">
                                        Kelola soal lewat <strong>Export / Import JSON</strong> di kanan, atau otomatis
                                        saat mengimpor Markdown dengan blok <code className="font-mono">LABWEB_QUIZ_JSON</code>.
                                    </p>
                                </div>

                                <div className="flex flex-wrap items-center gap-2">
                                    <a
                                        href={`/admin/lessons/${lesson.id}/quizzes/export`}
                                        className="inline-flex items-center gap-1.5 rounded-full border border-[#DCE4E0] bg-white px-4 py-2 text-xs font-semibold text-[#0E4D45] transition-colors hover:border-[#0E4D45] hover:bg-[#ECF2F0]"
                                    >
                                        <Download className="h-3.5 w-3.5" />
                                        <span>{questions.length > 0 ? 'Export JSON' : 'Unduh Template JSON'}</span>
                                    </a>
                                    <button
                                        type="button"
                                        onClick={() => setShowQuizImportModal(true)}
                                        className="inline-flex items-center gap-1.5 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-[#0B3E38]"
                                    >
                                        <Upload className="h-3.5 w-3.5" />
                                        <span>Import JSON</span>
                                    </button>
                                </div>
                            </div>

                            {pageErrors.quiz_file && (
                                <p className="mt-3 rounded-xl border border-red-200 bg-red-50 px-3.5 py-2 text-xs font-medium text-red-700">
                                    {pageErrors.quiz_file}
                                </p>
                            )}

                            {questions.length === 0 ? (
                                <p className="mt-4 rounded-2xl bg-[#FAFBF9] p-5 text-center text-xs text-slate-500">
                                    Belum ada soal Mini Kuis untuk modul ini.
                                </p>
                            ) : (
                                <div className="mt-4 space-y-3">
                                    {questions.map((q, idx) => (
                                        <div
                                            key={q.id}
                                            className="rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] p-4 text-xs"
                                        >
                                            <p className="font-semibold text-[#112420]">
                                                {idx + 1}. {q.question_text}
                                            </p>
                                            <ul className="mt-2 grid grid-cols-1 gap-1.5 sm:grid-cols-2">
                                                {q.options.map((opt) => (
                                                    <li
                                                        key={opt.key}
                                                        className={`rounded-xl px-3 py-1.5 ${
                                                            opt.key === q.correct_key
                                                                ? 'bg-[#ECF2F0] font-semibold text-[#0E4D45]'
                                                                : 'bg-white text-slate-600'
                                                        }`}
                                                    >
                                                        <strong className="mr-1 uppercase">{opt.key}.</strong>{' '}
                                                        {opt.text}
                                                    </li>
                                                ))}
                                            </ul>
                                            {q.explanation && (
                                                <p className="mt-2 text-[11px] text-slate-500">
                                                    <strong>Penjelasan:</strong> {q.explanation}
                                                </p>
                                            )}
                                        </div>
                                    ))}
                                </div>
                            )}
                        </section>
            </div>

            <Modal
                open={showQuizImportModal}
                onClose={() => setShowQuizImportModal(false)}
                title="Import Soal Mini Kuis (.json)"
                subtitle="Unggah file hasil Export JSON atau tempelkan array JSON soal kuis secara langsung."
                maxWidth="lg"
                icon={
                    <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#ECF2F0] text-[#0E4D45]">
                        <Upload className="h-5 w-5" />
                    </span>
                }
            >
                <form onSubmit={handleImportQuizzes} className="space-y-4">
                    <div>
                        <label className="block text-xs font-semibold text-slate-700">
                            Pilih File JSON (.json)
                        </label>
                        <label className="mt-1.5 flex cursor-pointer items-center gap-3 rounded-2xl border-2 border-dashed border-[#DCE4E0] bg-[#FAFBF9] px-4 py-3.5 text-xs transition-colors hover:border-[#0E4D45]">
                            <Upload className="h-4 w-4 shrink-0 text-[#0E4D45]" />
                            <span className="truncate font-medium text-[#112420]">
                                {quizFile ? quizFile.name : 'Klik untuk pilih file .json (maks. 2 MB)'}
                            </span>
                            <input
                                type="file"
                                accept=".json,application/json"
                                className="hidden"
                                onChange={(e) => setQuizFile(e.target.files?.[0] ?? null)}
                            />
                        </label>
                    </div>

                    <div>
                        <label className="block text-xs font-semibold text-slate-700">
                            Atau Tempelkan JSON Langsung (opsional jika tidak unggah file)
                        </label>
                        <textarea
                            rows={6}
                            value={quizJSONText}
                            onChange={(e) => setQuizJSONText(e.target.value)}
                            placeholder={'[\n  {\n    "question_text": "Pertanyaan...",\n    "options": [{"key":"a","text":"..."},{"key":"b","text":"..."}],\n    "correct_key": "a",\n    "explanation": "Penjelasan..."\n  }\n]'}
                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] p-3 font-mono text-xs text-[#112420] focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        />
                    </div>

                    <div>
                        <label className="block text-xs font-semibold text-slate-700">Mode Import</label>
                        <select
                            value={quizImportMode}
                            onChange={(e) => setQuizImportMode(e.target.value as 'replace' | 'append')}
                            className="mt-1.5 block w-full rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2 text-xs font-medium text-[#112420] focus:border-[#0E4D45] focus:bg-white focus:outline-none"
                        >
                            <option value="replace">Ganti semua soal lama dengan soal dari file ini</option>
                            <option value="append">Tambahkan ke belakang soal yang sudah ada</option>
                        </select>
                    </div>

                    {pageErrors.quiz_file && (
                        <p className="text-xs font-medium text-red-600">{pageErrors.quiz_file}</p>
                    )}

                    <div className="flex items-center justify-end gap-2 pt-2">
                        <button
                            type="button"
                            onClick={() => setShowQuizImportModal(false)}
                            className="rounded-full border border-[#DCE4E0] px-4 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-50"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={importingQuiz || (!quizFile && !quizJSONText.trim())}
                            className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white hover:bg-[#0B3E38] disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            {importingQuiz ? 'Mengimpor...' : 'Import Soal Kuis'}
                        </button>
                    </div>
                </form>
            </Modal>
        </AppLayout>
    );
}
