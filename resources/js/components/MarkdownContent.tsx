import {
    AlertTriangle,
    BookOpen,
    Check,
    Copy,
    Info,
    Lightbulb,
    Lock,
    Maximize2,
    Minus,
    Plus,
    Sparkles,
    WrapText,
    X,
} from 'lucide-react';
import { Highlight, themes } from 'prism-react-renderer';
import { type ReactNode, useEffect, useState } from 'react';

import { MermaidDiagram } from './MermaidDiagram';

export interface HeadingItem {
    id: string;
    text: string;
    level: number;
}

function slugifyHeading(text: string): string {
    return text
        .toLowerCase()
        .replace(/[^a-z0-9\s-]/g, '')
        .trim()
        .replace(/\s+/g, '-');
}

export function extractHeadings(markdown: string): HeadingItem[] {
    const headings: HeadingItem[] = [];
    const lines = markdown.split('\n');
    let inCode = false;
    for (const line of lines) {
        if (line.trim().startsWith('```')) {
            inCode = !inCode;
            continue;
        }
        if (inCode) continue;
        const match = /^(#{2,3})\s+(.+)$/.exec(line.trim());
        if (match) {
            const text = match[2].replace(/`/g, '').trim();
            headings.push({
                id: slugifyHeading(text),
                text,
                level: match[1].length,
            });
        }
    }
    return headings;
}

function isPlainTextLang(rawLang: string): boolean {
    const l = rawLang.trim().toLowerCase();
    return l === '' || l === 'text' || l === 'txt' || l === 'plain' || l === 'ascii' || l === 'diagram';
}

function normalizePrismLang(rawLang: string): string {
    const l = rawLang.trim().toLowerCase();
    switch (l) {
        case 'html':
        case 'xml':
        case 'svg':
            return 'markup';
        case 'js':
            return 'javascript';
        case 'ts':
            return 'typescript';
        case 'sh':
        case 'shell':
        case 'zsh':
        case 'terminal':
            return 'bash';
        case 'md':
            return 'markdown';
        default:
            return l;
    }
}

function HighlightedLines({
    code,
    language,
    fontSizePx,
    wrap,
    allowCopy = true,
}: {
    code: string;
    language: string;
    fontSizePx: number;
    wrap: boolean;
    allowCopy?: boolean;
}) {
    const trimmedCode = code.replace(/\n$/, '');
    const copyGuardProps = allowCopy
        ? {}
        : {
              onCopy: (e: React.ClipboardEvent) => e.preventDefault(),
              onCut: (e: React.ClipboardEvent) => e.preventDefault(),
              onDragStart: (e: React.DragEvent) => e.preventDefault(),
              onContextMenu: (e: React.MouseEvent) => e.preventDefault(),
          };
    const noSelectCls = allowCopy ? '' : 'select-none';

    if (isPlainTextLang(language)) {
        const plainLines = trimmedCode.split('\n');
        return (
            <pre
                {...copyGuardProps}
                className={`m-0 bg-[#1E1E1E] py-4 font-mono leading-[1.65] text-[#E2ECE9] ${noSelectCls} ${
                    wrap ? 'whitespace-pre-wrap break-words' : 'overflow-x-auto whitespace-pre'
                }`}
                style={{ fontSize: `${fontSizePx}px` }}
            >
                <code className="block min-w-max">
                    {plainLines.map((lineText, i) => (
                        <div key={i} className="flex px-4 transition-colors hover:bg-white/[0.04]">
                            <span
                                aria-hidden="true"
                                className="mr-5 w-8 shrink-0 select-none border-r border-white/10 pr-3 text-right font-mono text-[12px] text-[#858585] tabular-nums"
                            >
                                {i + 1}
                            </span>
                            <span className="flex-1">{lineText || ' '}</span>
                        </div>
                    ))}
                </code>
            </pre>
        );
    }

    const prismLang = normalizePrismLang(language);

    return (
        <Highlight theme={themes.vsDark} code={trimmedCode} language={prismLang}>
            {({ tokens, getLineProps, getTokenProps }) => (
                <pre
                    {...copyGuardProps}
                    className={`m-0 bg-[#1E1E1E] py-4 font-mono leading-[1.65] ${noSelectCls} ${
                        wrap ? 'whitespace-pre-wrap break-words' : 'overflow-x-auto whitespace-pre'
                    }`}
                    style={{ fontSize: `${fontSizePx}px` }}
                >
                    <code className="block min-w-max">
                        {tokens.map((line, i) => {
                            const lineProps = getLineProps({ line });
                            return (
                                <div
                                    key={i}
                                    {...lineProps}
                                    className={`flex px-4 transition-colors hover:bg-white/[0.04] ${
                                        lineProps.className ?? ''
                                    }`}
                                >
                                    <span
                                        aria-hidden="true"
                                        className="mr-5 w-8 shrink-0 select-none border-r border-white/10 pr-3 text-right font-mono text-[12px] text-[#858585] tabular-nums"
                                    >
                                        {i + 1}
                                    </span>
                                    <span className="flex-1">
                                        {line.map((token, key) => (
                                            <span key={key} {...getTokenProps({ token })} />
                                        ))}
                                    </span>
                                </div>
                            );
                        })}
                    </code>
                </pre>
            )}
        </Highlight>
    );
}

function CodeBlock({
    lang,
    filename,
    code,
    allowCodeCopy = true,
}: {
    lang: string;
    filename?: string;
    code: string;
    allowCodeCopy?: boolean;
}) {
    const [copied, setCopied] = useState(false);
    const [maximized, setMaximized] = useState(false);
    const [fontSize, setFontSize] = useState(15);
    const [wrap, setWrap] = useState(false);

    useEffect(() => {
        if (!maximized) return;
        function onKey(e: KeyboardEvent) {
            if (e.key === 'Escape') setMaximized(false);
        }
        const prevOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        window.addEventListener('keydown', onKey);
        return () => {
            document.body.style.overflow = prevOverflow;
            window.removeEventListener('keydown', onKey);
        };
    }, [maximized]);

    function handleCopy() {
        if (!allowCodeCopy) return;
        void navigator.clipboard.writeText(code).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1800);
        });
    }

    const lineCount = code.replace(/\n$/, '').split('\n').length;

    return (
        <>
            <div className="my-5 overflow-hidden rounded-2xl border border-[#2C3533] bg-[#1E1E1E] shadow-md">
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-white/10 bg-[#181818] px-4 py-2.5">
                    <div className="flex min-w-0 items-center gap-2">
                        <span className="flex items-center gap-1.5" aria-hidden="true">
                            <span className="h-2.5 w-2.5 rounded-full bg-[#FF5F56]/80" />
                            <span className="h-2.5 w-2.5 rounded-full bg-[#FFBD2E]/80" />
                            <span className="h-2.5 w-2.5 rounded-full bg-[#27C93F]/80" />
                        </span>
                        <span className="ml-1 truncate font-mono text-xs font-medium text-[#D4D4D4]">
                            {filename || lang || 'code'}
                        </span>
                        {filename && lang && (
                            <span className="rounded-full bg-white/10 px-2 py-0.5 font-mono text-[10px] uppercase text-[#9CDCFE]">
                                {lang}
                            </span>
                        )}
                        <span className="hidden font-mono text-[10px] text-[#858585] sm:inline">
                            {lineCount} baris
                        </span>
                    </div>

                    <div className="flex items-center gap-1.5">
                        <button
                            type="button"
                            onClick={() => setMaximized(true)}
                            title="Perbesar kode (Fullscreen)"
                            className="inline-flex items-center gap-1.5 rounded-full bg-white/10 px-3 py-1 text-[11px] font-medium text-[#D4D4D4] transition-colors hover:bg-white/18 hover:text-white"
                        >
                            <Maximize2 className="h-3.5 w-3.5" />
                            <span className="hidden sm:inline">Perbesar</span>
                        </button>
                        {allowCodeCopy ? (
                            <button
                                type="button"
                                onClick={handleCopy}
                                className="inline-flex items-center gap-1.5 rounded-full bg-white/10 px-3 py-1 text-[11px] font-medium text-[#D4D4D4] transition-colors hover:bg-white/18 hover:text-white"
                            >
                                {copied ? (
                                    <>
                                        <Check className="h-3.5 w-3.5 text-[#38D399]" />
                                        <span className="text-[#38D399]">Tersalin</span>
                                    </>
                                ) : (
                                    <>
                                        <Copy className="h-3.5 w-3.5" />
                                        <span>Salin</span>
                                    </>
                                )}
                            </button>
                        ) : (
                            <span
                                title="Dosen menonaktifkan fitur salin kode pada pertemuan ini agar Anda mengetik mandiri."
                                className="inline-flex items-center gap-1.5 rounded-full border border-amber-400/25 bg-amber-400/10 px-2.5 py-1 text-[11px] font-medium text-amber-200 select-none"
                            >
                                <Lock className="h-3 w-3" />
                                <span>Ketik Mandiri</span>
                            </span>
                        )}
                    </div>
                </div>

                <HighlightedLines
                    code={code}
                    language={lang}
                    fontSizePx={13}
                    wrap={false}
                    allowCopy={allowCodeCopy}
                />
            </div>

            {maximized && (
                <div
                    role="dialog"
                    aria-modal="true"
                    aria-label={`Tampilan penuh kode ${filename || lang || 'code'}`}
                    className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-3 backdrop-blur-xs sm:p-6"
                    onClick={() => setMaximized(false)}
                >
                    <div
                        className="flex h-[90vh] w-[96vw] max-w-6xl flex-col overflow-hidden rounded-2xl border border-white/15 bg-[#1E1E1E] shadow-2xl"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-white/10 bg-[#181818] px-5 py-3">
                            <div className="flex min-w-0 items-center gap-2.5">
                                <span className="flex items-center gap-1.5" aria-hidden="true">
                                    <span className="h-3 w-3 rounded-full bg-[#FF5F56]" />
                                    <span className="h-3 w-3 rounded-full bg-[#FFBD2E]" />
                                    <span className="h-3 w-3 rounded-full bg-[#27C93F]" />
                                </span>
                                <span className="ml-1 truncate font-mono text-sm font-semibold text-white">
                                    {filename || lang || 'code'}
                                </span>
                                {lang && (
                                    <span className="rounded-full bg-white/10 px-2.5 py-0.5 font-mono text-[11px] uppercase text-[#9CDCFE]">
                                        {lang}
                                    </span>
                                )}
                                <span className="font-mono text-xs text-[#858585]">{lineCount} baris</span>
                            </div>

                            <div className="flex flex-wrap items-center gap-2">
                                <div className="inline-flex items-center overflow-hidden rounded-full border border-white/12 bg-white/6">
                                    <button
                                        type="button"
                                        onClick={() => setFontSize((s) => Math.max(12, s - 1))}
                                        title="Perkecil huruf"
                                        className="px-2.5 py-1.5 text-[#D4D4D4] hover:bg-white/12 hover:text-white"
                                    >
                                        <Minus className="h-3.5 w-3.5" />
                                    </button>
                                    <span className="px-2 font-mono text-[11px] text-[#D4D4D4] tabular-nums">
                                        {fontSize}px
                                    </span>
                                    <button
                                        type="button"
                                        onClick={() => setFontSize((s) => Math.min(22, s + 1))}
                                        title="Perbesar huruf"
                                        className="px-2.5 py-1.5 text-[#D4D4D4] hover:bg-white/12 hover:text-white"
                                    >
                                        <Plus className="h-3.5 w-3.5" />
                                    </button>
                                </div>

                                <button
                                    type="button"
                                    onClick={() => setWrap((w) => !w)}
                                    title="Aktifkan/matikan bungkus baris (Word Wrap)"
                                    className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium transition-colors ${
                                        wrap
                                            ? 'bg-[#0E4D45] text-white'
                                            : 'bg-white/10 text-[#D4D4D4] hover:bg-white/18 hover:text-white'
                                    }`}
                                >
                                    <WrapText className="h-3.5 w-3.5" />
                                    <span>Wrap</span>
                                </button>

                                {allowCodeCopy ? (
                                    <button
                                        type="button"
                                        onClick={handleCopy}
                                        className="inline-flex items-center gap-1.5 rounded-full bg-white/10 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-white/18"
                                    >
                                        {copied ? (
                                            <>
                                                <Check className="h-3.5 w-3.5 text-[#38D399]" />
                                                <span className="text-[#38D399]">Tersalin</span>
                                            </>
                                        ) : (
                                            <>
                                                <Copy className="h-3.5 w-3.5" />
                                                <span>Salin Kode</span>
                                            </>
                                        )}
                                    </button>
                                ) : (
                                    <span
                                        title="Dosen menonaktifkan fitur salin kode pada pertemuan ini agar Anda mengetik mandiri."
                                        className="inline-flex items-center gap-1.5 rounded-full border border-amber-400/25 bg-amber-400/10 px-3 py-1.5 text-xs font-medium text-amber-200 select-none"
                                    >
                                        <Lock className="h-3.5 w-3.5" />
                                        <span>Ketik Mandiri</span>
                                    </span>
                                )}

                                <button
                                    type="button"
                                    onClick={() => setMaximized(false)}
                                    title="Tutup (Esc)"
                                    className="inline-flex items-center gap-1 rounded-full bg-[#0E4D45] px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-[#155F56]"
                                >
                                    <X className="h-3.5 w-3.5" />
                                    <span>Tutup</span>
                                </button>
                            </div>
                        </div>

                        <div className="flex-1 overflow-auto bg-[#1E1E1E]">
                            <HighlightedLines
                                code={code}
                                language={lang}
                                fontSizePx={fontSize}
                                wrap={wrap}
                                allowCopy={allowCodeCopy}
                            />
                        </div>
                    </div>
                </div>
            )}
        </>
    );
}

function renderInline(text: string, dark: boolean): ReactNode[] {
    const tokens = text.split(
        /(`[^`]+`|\[[^\]]+\]\([^)]+\)|\*\*[^*]+\*\*|~~[^~]+~~|\*[^*\n]+\*)/g,
    );
    return tokens.map((tok, idx) => {
        if (tok.startsWith('`') && tok.endsWith('`') && tok.length > 2) {
            return (
                <code
                    key={idx}
                    className={`rounded-md px-1.5 py-0.5 font-mono text-[13px] font-medium ${
                        dark ? 'bg-[#193530] text-[#9FE0D4]' : 'bg-[#ECF2F0] text-[#0E4D45]'
                    }`}
                >
                    {tok.slice(1, -1)}
                </code>
            );
        }
        const linkMatch = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(tok);
        if (linkMatch) {
            const label = linkMatch[1];
            const href = linkMatch[2].trim();
            const isSafeHref = /^(https?:\/\/|mailto:|#|\/)/i.test(href);
            if (isSafeHref) {
                const isExternal = /^https?:\/\//i.test(href);
                return (
                    <a
                        key={idx}
                        href={href}
                        target={isExternal ? '_blank' : undefined}
                        rel={isExternal ? 'noopener noreferrer' : undefined}
                        className={`underline underline-offset-2 transition-colors ${
                            dark
                                ? 'text-[#86E0CE] hover:text-[#B5F0E4]'
                                : 'text-[#0E4D45] hover:text-[#08332E]'
                        }`}
                    >
                        {label}
                    </a>
                );
            }
            return label;
        }
        if (tok.startsWith('**') && tok.endsWith('**') && tok.length > 4) {
            return (
                <strong key={idx} className={dark ? 'font-semibold text-white' : 'font-semibold text-[#112420]'}>
                    {renderInline(tok.slice(2, -2), dark)}
                </strong>
            );
        }
        if (tok.startsWith('~~') && tok.endsWith('~~') && tok.length > 4) {
            return (
                <del key={idx} className="line-through opacity-75">
                    {renderInline(tok.slice(2, -2), dark)}
                </del>
            );
        }
        if (tok.startsWith('*') && tok.endsWith('*') && tok.length > 2) {
            return (
                <em key={idx} className="italic">
                    {renderInline(tok.slice(1, -1), dark)}
                </em>
            );
        }
        return tok;
    });
}

function splitTableRow(line: string): string[] {
    let trimmed = line.trim();
    if (trimmed.startsWith('|')) trimmed = trimmed.slice(1);
    if (trimmed.endsWith('|') && !trimmed.endsWith('\\|')) trimmed = trimmed.slice(0, -1);

    const cells: string[] = [];
    let current = '';
    for (let idx = 0; idx < trimmed.length; idx++) {
        if (trimmed[idx] === '\\' && trimmed[idx + 1] === '|') {
            current += '|';
            idx++;
            continue;
        }
        if (trimmed[idx] === '|') {
            cells.push(current.trim());
            current = '';
            continue;
        }
        current += trimmed[idx];
    }
    cells.push(current.trim());
    return cells;
}

function isTableSeparatorLine(line: string): boolean {
    const trimmed = line.trim();
    if (!trimmed.includes('|') && !trimmed.includes('-')) return false;
    const cells = splitTableRow(trimmed);
    if (cells.length === 0) return false;
    return cells.every((c) => /^:?-{3,}:?$/.test(c));
}

function parseTableAlignments(line: string): ('left' | 'center' | 'right')[] {
    return splitTableRow(line).map((c) => {
        if (c.startsWith(':') && c.endsWith(':')) return 'center';
        if (c.endsWith(':')) return 'right';
        return 'left';
    });
}

function isTableStart(lines: string[], idx: number): boolean {
    if (idx + 1 >= lines.length) return false;
    const headerLine = lines[idx].trim();
    const sepLine = lines[idx + 1].trim();
    if (!headerLine.includes('|')) return false;
    if (!isTableSeparatorLine(sepLine)) return false;
    return splitTableRow(headerLine).length >= 2;
}

function ZoomableImage({ alt, src, dark }: { alt: string; src: string; dark: boolean }) {
    const [open, setOpen] = useState(false);

    useEffect(() => {
        if (!open) return;
        function onKey(e: KeyboardEvent) {
            if (e.key === 'Escape') setOpen(false);
        }
        const prev = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        window.addEventListener('keydown', onKey);
        return () => {
            document.body.style.overflow = prev;
            window.removeEventListener('keydown', onKey);
        };
    }, [open]);

    return (
        <>
            <figure
                className={`my-5 overflow-hidden rounded-2xl border shadow-xs ${
                    dark ? 'border-white/12 bg-[#0F221F]' : 'border-[#DCE4E0] bg-white'
                }`}
            >
                <button
                    type="button"
                    onClick={() => setOpen(true)}
                    className="group relative block w-full cursor-zoom-in overflow-hidden bg-black/5 text-left"
                    title="Klik untuk memperbesar gambar"
                >
                    <img
                        src={src}
                        alt={alt}
                        loading="lazy"
                        className="mx-auto max-h-[480px] w-auto max-w-full object-contain transition-transform duration-200 group-hover:scale-[1.01]"
                    />
                    <span className="pointer-events-none absolute right-3 bottom-3 inline-flex items-center gap-1 rounded-full bg-black/65 px-2.5 py-1 text-[11px] font-medium text-white opacity-0 transition-opacity group-hover:opacity-100">
                        <Maximize2 className="h-3 w-3" />
                        <span>Perbesar</span>
                    </span>
                </button>
                {alt.trim() !== '' && (
                    <figcaption
                        className={`border-t px-4 py-2.5 text-center text-xs ${
                            dark
                                ? 'border-white/10 bg-[#142925] text-[#9AB5AE]'
                                : 'border-[#E7ECE9] bg-[#FAFBF9] text-slate-600'
                        }`}
                    >
                        {alt}
                    </figcaption>
                )}
            </figure>

            {open && (
                <div
                    role="dialog"
                    aria-modal="true"
                    aria-label={alt || 'Pratinjau gambar'}
                    className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4 backdrop-blur-xs"
                    onClick={() => setOpen(false)}
                >
                    <div
                        className="relative max-h-[92vh] max-w-[94vw] overflow-hidden rounded-2xl bg-[#111] shadow-2xl"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <button
                            type="button"
                            onClick={() => setOpen(false)}
                            className="absolute top-3 right-3 inline-flex items-center gap-1 rounded-full bg-black/70 px-3 py-1.5 text-xs font-semibold text-white hover:bg-black"
                        >
                            <X className="h-3.5 w-3.5" />
                            <span>Tutup</span>
                        </button>
                        <img src={src} alt={alt} className="max-h-[84vh] w-auto max-w-full object-contain" />
                        {alt.trim() !== '' && (
                            <p className="bg-black/75 px-4 py-2.5 text-center text-xs text-white/90">{alt}</p>
                        )}
                    </div>
                </div>
            )}
        </>
    );
}

function extractYouTubeId(rawUrl: string): string | null {
    const trimmed = rawUrl.trim();
    const patterns = [
        /(?:https?:\/\/)?(?:www\.)?youtube\.com\/watch\?v=([a-zA-Z0-9_-]{11})/,
        /(?:https?:\/\/)?(?:www\.)?youtu\.be\/([a-zA-Z0-9_-]{11})/,
        /(?:https?:\/\/)?(?:www\.)?youtube\.com\/embed\/([a-zA-Z0-9_-]{11})/,
    ];
    for (const rx of patterns) {
        const m = rx.exec(trimmed);
        if (m) return m[1];
    }
    return null;
}

type CalloutKind = 'info' | 'tip' | 'case' | 'warning' | 'important';

function parseCalloutHeader(firstLine: string): { kind: CalloutKind; title: string } | null {
    const m = /^\[!([A-Za-z0-9_-]+)\]\s*(.*)$/.exec(firstLine.trim());
    if (!m) return null;
    const rawKind = m[1].toUpperCase();
    const customTitle = m[2].trim();

    switch (rawKind) {
        case 'INFO':
        case 'NOTE':
        case 'CATATAN':
            return { kind: 'info', title: customTitle || 'Informasi & Catatan' };
        case 'TIP':
        case 'TIPS':
            return { kind: 'tip', title: customTitle || 'Tips Praktik' };
        case 'CASE':
        case 'STUDI-KASUS':
        case 'STUDI_KASUS':
        case 'KASUS':
            return { kind: 'case', title: customTitle || 'Studi Kasus' };
        case 'WARNING':
        case 'CAUTION':
        case 'PERHATIAN':
        case 'KESALAHAN-UMUM':
        case 'KESALAHAN_UMUM':
            return { kind: 'warning', title: customTitle || 'Perhatian & Kesalahan Umum' };
        case 'IMPORTANT':
        case 'PENTING':
        case 'TUJUAN':
            return { kind: 'important', title: customTitle || 'Poin Penting' };
        default:
            return null;
    }
}

function CalloutCard({
    kind,
    title,
    dark,
    children,
}: {
    kind: CalloutKind;
    title: string;
    dark: boolean;
    children: ReactNode;
}) {
    const styles: Record<
        CalloutKind,
        { container: string; header: string; Icon: typeof Info }
    > = {
        info: {
            container: dark
                ? 'border-[#2D6E64] bg-[#112A26] text-[#D9EBE6]'
                : 'border-[#B8D5CE] bg-[#F2F8F6] text-[#112420]',
            header: dark ? 'text-[#86E0CE]' : 'text-[#0E4D45]',
            Icon: Info,
        },
        tip: {
            container: dark
                ? 'border-emerald-500/40 bg-emerald-950/35 text-[#D9EBE6]'
                : 'border-emerald-300 bg-emerald-50/75 text-[#112420]',
            header: dark ? 'text-emerald-300' : 'text-emerald-800',
            Icon: Lightbulb,
        },
        case: {
            container: dark
                ? 'border-[#F6D87A]/40 bg-[#262111] text-[#F4ECD4]'
                : 'border-[#E9CC70] bg-[#FFFBEB] text-[#1F1A09]',
            header: dark ? 'text-[#F6D87A]' : 'text-[#855B0A]',
            Icon: BookOpen,
        },
        warning: {
            container: dark
                ? 'border-rose-400/40 bg-rose-950/35 text-rose-100'
                : 'border-rose-200 bg-rose-50/80 text-rose-950',
            header: dark ? 'text-rose-300' : 'text-rose-800',
            Icon: AlertTriangle,
        },
        important: {
            container: dark
                ? 'border-[#4BA594] bg-[#142D28] text-[#E4F3EF]'
                : 'border-[#0E4D45] bg-[#ECF2F0] text-[#112420]',
            header: dark ? 'text-[#9FE0D4]' : 'text-[#0E4D45]',
            Icon: Sparkles,
        },
    };

    const cfg = styles[kind];
    const IconComp = cfg.Icon;

    return (
        <aside className={`my-5 rounded-2xl border border-l-4 p-4 text-sm leading-relaxed ${cfg.container}`}>
            <div className={`mb-2 flex items-center gap-2 text-xs font-bold tracking-wide uppercase ${cfg.header}`}>
                <IconComp className="h-4 w-4 shrink-0" />
                <span>{title}</span>
            </div>
            <div className="space-y-1.5">{children}</div>
        </aside>
    );
}

function isBlockStart(lines: string[], idx: number): boolean {
    const t = lines[idx].trim();
    if (t === '') return true;
    if (t.startsWith('```')) return true;
    if (/^>/.test(t)) return true;
    if (/^#{1,4}\s+/.test(t)) return true;
    if (/^(-{3,}|\*{3,}|_{3,})$/.test(t)) return true;
    if (/^[-*+]\s+/.test(t)) return true;
    if (/^\d+\.\s+/.test(t)) return true;
    if (/^!\[[^\]]*\]\([^)]+\)$/.test(t)) return true;
    if (/^@\[youtube\]\([^)]+\)$/i.test(t)) return true;
    if (isTableStart(lines, idx)) return true;
    return false;
}

function renderMarkdownBlocks(
    lines: string[],
    dark: boolean,
    keyPrefix: string,
    compact = false,
    allowCodeCopy = true,
): ReactNode[] {
    const blocks: ReactNode[] = [];
    let i = 0;

    while (i < lines.length) {
        const line = lines[i];
        const trimmed = line.trim();

        if (trimmed === '') {
            i++;
            continue;
        }

        // Fenced code blocks & Native Mermaid SVG diagrams
        if (trimmed.startsWith('```')) {
            const meta = trimmed.slice(3).trim();
            const colonIdx = meta.indexOf(':');
            const lang = (colonIdx >= 0 ? meta.slice(0, colonIdx) : meta).trim();
            const filename = colonIdx >= 0 ? meta.slice(colonIdx + 1).trim() : undefined;
            const codeLines: string[] = [];
            i++;
            while (i < lines.length && !lines[i].trim().startsWith('```')) {
                codeLines.push(lines[i]);
                i++;
            }
            if (i < lines.length) i++;
            const rawCode = codeLines.join('\n');
            if (lang.toLowerCase() === 'mermaid') {
                blocks.push(
                    <MermaidDiagram
                        key={`${keyPrefix}-mermaid-${i}`}
                        code={rawCode}
                        title={filename}
                        dark={dark}
                    />,
                );
                continue;
            }
            blocks.push(
                <CodeBlock
                    key={`${keyPrefix}-code-${i}`}
                    lang={lang}
                    filename={filename}
                    code={rawCode}
                    allowCodeCopy={allowCodeCopy}
                />,
            );
            continue;
        }

        // Standalone Image: ![caption](url)
        const imgMatch = /^!\[([^\]]*)\]\(([^)]+)\)$/.exec(trimmed);
        if (imgMatch) {
            const alt = imgMatch[1].trim();
            const src = imgMatch[2].trim();
            if (/^(https?:\/\/|\/)/i.test(src)) {
                blocks.push(
                    <ZoomableImage key={`${keyPrefix}-img-${i}`} alt={alt} src={src} dark={dark} />,
                );
            }
            i++;
            continue;
        }

        // YouTube Embed: @[youtube](https://...)
        const ytMatch = /^@\[youtube\]\(([^)]+)\)$/i.exec(trimmed);
        if (ytMatch) {
            const ytId = extractYouTubeId(ytMatch[1]);
            if (ytId) {
                blocks.push(
                    <div
                        key={`${keyPrefix}-yt-${i}`}
                        className={`my-5 overflow-hidden rounded-2xl border shadow-xs ${
                            dark ? 'border-white/12 bg-black' : 'border-[#DCE4E0] bg-black'
                        }`}
                    >
                        <div className="aspect-video w-full">
                            <iframe
                                src={`https://www.youtube.com/embed/${ytId}`}
                                title="Video Pembelajaran"
                                allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
                                allowFullScreen
                                className="h-full w-full border-0"
                            />
                        </div>
                    </div>,
                );
            }
            i++;
            continue;
        }

        // Horizontal rule
        if (/^(-{3,}|\*{3,}|_{3,})$/.test(trimmed)) {
            blocks.push(
                <hr
                    key={`${keyPrefix}-hr-${i}`}
                    className={`my-6 border-0 border-t ${dark ? 'border-white/10' : 'border-[#E7ECE9]'}`}
                />,
            );
            i++;
            continue;
        }

        // Blockquotes & Academic Callouts ([!INFO], [!TIP], [!STUDI-KASUS], [!PERHATIAN], [!PENTING])
        if (/^>/.test(trimmed)) {
            const quoteLines: string[] = [];
            while (i < lines.length && /^>/.test(lines[i].trim())) {
                quoteLines.push(lines[i].trim().replace(/^>\s?/, ''));
                i++;
            }
            const callout = quoteLines.length > 0 ? parseCalloutHeader(quoteLines[0]) : null;
            if (callout) {
                blocks.push(
                    <CalloutCard
                        key={`${keyPrefix}-callout-${i}`}
                        kind={callout.kind}
                        title={callout.title}
                        dark={dark}
                    >
                        {renderMarkdownBlocks(quoteLines.slice(1), dark, `${keyPrefix}-callout-${i}`, true, allowCodeCopy)}
                    </CalloutCard>,
                );
                continue;
            }
            blocks.push(
                <blockquote
                    key={`${keyPrefix}-bq-${i}`}
                    className={`my-4 space-y-2 rounded-2xl border-l-4 px-4 py-3 text-sm leading-relaxed ${
                        dark
                            ? 'border-[#F6D87A] bg-[#142925] text-[#D9EBE6]'
                            : 'border-[#0E4D45] bg-[#ECF2F0]/70 text-[#112420]'
                    }`}
                >
                    {renderMarkdownBlocks(quoteLines, dark, `${keyPrefix}-bq-${i}`, true, allowCodeCopy)}
                </blockquote>,
            );
            continue;
        }

        // GFM Markdown Tables
        if (isTableStart(lines, i)) {
            const headers = splitTableRow(lines[i]);
            const alignments = parseTableAlignments(lines[i + 1]);
            i += 2;
            const bodyRows: string[][] = [];
            while (i < lines.length) {
                const rowTrim = lines[i].trim();
                if (rowTrim === '' || !rowTrim.includes('|')) break;
                bodyRows.push(splitTableRow(rowTrim));
                i++;
            }

            const alignClass = (colIdx: number) => {
                const a = alignments[colIdx] ?? 'left';
                if (a === 'center') return 'text-center';
                if (a === 'right') return 'text-right';
                return 'text-left';
            };

            blocks.push(
                <div
                    key={`${keyPrefix}-tbl-${i}`}
                    className={`my-4 overflow-x-auto rounded-2xl border ${
                        dark ? 'border-white/12 bg-[#0F221F]' : 'border-[#DCE4E0] bg-white'
                    }`}
                >
                    <table className="w-full min-w-[420px] border-collapse text-sm">
                        <thead>
                            <tr
                                className={
                                    dark
                                        ? 'divide-x divide-white/12 border-b border-white/12 bg-[#16312C] text-white'
                                        : 'divide-x divide-[#DCE4E0] border-b border-[#DCE4E0] bg-[#ECF2F0]/90 text-[#0E4D45]'
                                }
                            >
                                {headers.map((h, colIdx) => (
                                    <th
                                        key={colIdx}
                                        className={`px-4 py-2.5 text-xs font-semibold tracking-wide ${alignClass(colIdx)}`}
                                    >
                                        {renderInline(h, dark)}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody className={dark ? 'divide-y divide-white/8' : 'divide-y divide-[#E7ECE9]'}>
                            {bodyRows.map((row, rIdx) => (
                                <tr
                                    key={rIdx}
                                    className={
                                        dark
                                            ? 'divide-x divide-white/10 transition-colors hover:bg-white/[0.03]'
                                            : 'divide-x divide-[#E2E8E5] transition-colors hover:bg-[#FAFBF9]'
                                    }
                                >
                                    {headers.map((_, colIdx) => (
                                        <td
                                            key={colIdx}
                                            className={`px-4 py-2.5 align-top text-[13.5px] leading-relaxed ${alignClass(colIdx)} ${
                                                dark ? 'text-[#C6DBD5]' : 'text-slate-700'
                                            }`}
                                        >
                                            {renderInline(row[colIdx] ?? '', dark)}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>,
            );
            continue;
        }

        // Headings (H1 - H4)
        const headingMatch = /^(#{1,4})\s+(.+)$/.exec(trimmed);
        if (headingMatch) {
            const level = headingMatch[1].length;
            const rawText = headingMatch[2].trim();
            const id = slugifyHeading(rawText.replace(/`/g, ''));
            if (level === 1) {
                blocks.push(
                    <h1
                        key={`${keyPrefix}-h1-${i}`}
                        id={id}
                        className={`mt-6 mb-3 scroll-mt-24 text-xl font-bold tracking-tight ${
                            dark ? 'text-white' : 'text-[#112420]'
                        }`}
                    >
                        {renderInline(rawText, dark)}
                    </h1>,
                );
            } else if (level === 2) {
                blocks.push(
                    <h2
                        key={`${keyPrefix}-h2-${i}`}
                        id={id}
                        className={`mt-8 mb-3 scroll-mt-24 text-lg font-semibold tracking-tight ${
                            dark ? 'text-white' : 'text-[#112420]'
                        }`}
                    >
                        {renderInline(rawText, dark)}
                    </h2>,
                );
            } else if (level === 3) {
                blocks.push(
                    <h3
                        key={`${keyPrefix}-h3-${i}`}
                        id={id}
                        className={`mt-6 mb-2 scroll-mt-24 text-base font-semibold ${
                            dark ? 'text-[#D9EBE6]' : 'text-[#112420]'
                        }`}
                    >
                        {renderInline(rawText, dark)}
                    </h3>,
                );
            } else {
                blocks.push(
                    <h4
                        key={`${keyPrefix}-h4-${i}`}
                        className={`mt-4 mb-1.5 text-sm font-semibold ${
                            dark ? 'text-[#9FE0D4]' : 'text-[#0E4D45]'
                        }`}
                    >
                        {renderInline(rawText, dark)}
                    </h4>,
                );
            }
            i++;
            continue;
        }

        // Unordered lists & GFM Task Checklists (- [ ] / - [x])
        if (/^[-*+]\s+/.test(trimmed)) {
            const items: { text: string; task?: boolean }[] = [];
            while (i < lines.length && /^[-*+]\s+/.test(lines[i].trim())) {
                const rawItem = lines[i].trim().replace(/^[-*+]\s+/, '');
                const taskMatch = /^\[( |x|X)\]\s+(.+)$/.exec(rawItem);
                if (taskMatch) {
                    items.push({ text: taskMatch[2], task: taskMatch[1].toLowerCase() === 'x' });
                } else {
                    items.push({ text: rawItem });
                }
                i++;
            }
            const isChecklist = items.every((it) => it.task !== undefined);
            if (isChecklist) {
                blocks.push(
                    <ul
                        key={`${keyPrefix}-cl-${i}`}
                        className={`${compact ? 'my-1.5' : 'my-3'} space-y-2 text-[14.5px] leading-[1.7] ${
                            dark ? 'text-[#C6DBD5]' : 'text-slate-700'
                        }`}
                    >
                        {items.map((item, idx) => (
                            <li key={idx} className="flex items-start gap-2.5">
                                <span
                                    aria-hidden="true"
                                    className={`mt-1 flex h-4 w-4 shrink-0 items-center justify-center rounded border text-[10px] ${
                                        item.task
                                            ? 'border-[#0E4D45] bg-[#0E4D45] text-white'
                                            : dark
                                              ? 'border-white/25 bg-white/5'
                                              : 'border-[#B9C8C3] bg-white'
                                    }`}
                                >
                                    {item.task && <Check className="h-3 w-3" />}
                                </span>
                                <span>{renderInline(item.text, dark)}</span>
                            </li>
                        ))}
                    </ul>,
                );
            } else {
                blocks.push(
                    <ul
                        key={`${keyPrefix}-ul-${i}`}
                        className={`${compact ? 'my-1.5 text-sm' : 'my-3 text-[15px]'} list-disc space-y-2 pl-5 leading-[1.75] ${
                            dark ? 'text-[#C6DBD5]' : 'text-slate-700'
                        }`}
                    >
                        {items.map((item, idx) => (
                            <li key={idx}>{renderInline(item.text, dark)}</li>
                        ))}
                    </ul>,
                );
            }
            continue;
        }

        // Ordered lists
        if (/^\d+\.\s+/.test(trimmed)) {
            const items: string[] = [];
            while (i < lines.length && /^\d+\.\s+/.test(lines[i].trim())) {
                items.push(lines[i].trim().replace(/^\d+\.\s+/, ''));
                i++;
            }
            blocks.push(
                <ol
                    key={`${keyPrefix}-ol-${i}`}
                    className={`${compact ? 'my-1.5 text-sm' : 'my-3 text-[15px]'} list-decimal space-y-2 pl-5 leading-[1.75] ${
                        dark ? 'text-[#C6DBD5]' : 'text-slate-700'
                    }`}
                >
                    {items.map((item, idx) => (
                        <li key={idx}>{renderInline(item, dark)}</li>
                    ))}
                </ol>,
            );
            continue;
        }

        // Paragraph
        const paraLines: string[] = [];
        while (i < lines.length && !isBlockStart(lines, i)) {
            paraLines.push(lines[i].trim());
            i++;
        }
        if (paraLines.length === 0) {
            i++;
            continue;
        }
        blocks.push(
            <p
                key={`${keyPrefix}-p-${i}`}
                className={`${compact ? 'my-1 text-sm leading-relaxed' : 'my-3 text-[15px] leading-[1.75]'} ${
                    compact ? '' : dark ? 'text-[#C6DBD5]' : 'text-slate-700'
                }`}
            >
                {renderInline(paraLines.join(' '), dark)}
            </p>,
        );
    }

    return blocks;
}

export function MarkdownContent({
    content,
    dark = false,
    allowCodeCopy = true,
}: {
    content: string;
    dark?: boolean;
    allowCodeCopy?: boolean;
}) {
    const normalized = content.replace(/\r\n/g, '\n');
    return <div>{renderMarkdownBlocks(normalized.split('\n'), dark, 'root', false, allowCodeCopy)}</div>;
}
