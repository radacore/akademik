import { ChevronDown, ChevronUp, Download, ExternalLink, FileText } from 'lucide-react';
import { useState } from 'react';

export function LessonAttachmentViewer({
    lessonId,
    attachmentName,
    dark = false,
    defaultExpanded = true,
}: {
    lessonId: number;
    attachmentName?: string | null;
    dark?: boolean;
    defaultExpanded?: boolean;
}) {
    const [expanded, setExpanded] = useState(defaultExpanded);
    const inlineUrl = `/lessons/${lessonId}/attachment`;
    const downloadUrl = `/lessons/${lessonId}/attachment?download=1`;
    const label = attachmentName?.trim() || 'Slide & Dokumen Materi.pdf';

    return (
        <section
            className={`my-5 overflow-hidden rounded-2xl border shadow-xs ${
                dark ? 'border-white/12 bg-[#0F221F]' : 'border-[#DCE4E0] bg-white'
            }`}
        >
            <div
                className={`flex flex-wrap items-center justify-between gap-3 px-4 py-3 ${
                    expanded ? (dark ? 'border-b border-white/10' : 'border-b border-[#E7ECE9]') : ''
                } ${dark ? 'bg-[#142925]' : 'bg-[#FAFBF9]'}`}
            >
                <div className="flex min-w-0 items-center gap-3">
                    <span
                        className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ${
                            dark ? 'bg-[#1D3E37] text-[#F6D87A]' : 'bg-[#ECF2F0] text-[#0E4D45]'
                        }`}
                    >
                        <FileText className="h-4.5 w-4.5" />
                    </span>
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                            <p
                                className={`truncate text-xs font-semibold sm:text-sm ${
                                    dark ? 'text-white' : 'text-[#112420]'
                                }`}
                            >
                                {label}
                            </p>
                            <span
                                className={`rounded-full px-2 py-0.5 text-[10px] font-semibold uppercase ${
                                    dark ? 'bg-white/10 text-[#9FE0D4]' : 'bg-[#ECF2F0] text-[#0E4D45]'
                                }`}
                            >
                                Slide / PDF
                            </span>
                        </div>
                        <p className={`text-[11px] ${dark ? 'text-[#89A9A1]' : 'text-slate-500'}`}>
                            Materi presentasi / modul PDF pendukung pertemuan ini.
                        </p>
                    </div>
                </div>

                <div className="flex flex-wrap items-center gap-1.5">
                    <a
                        href={inlineUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                        className={`inline-flex items-center gap-1 rounded-full px-3 py-1.5 text-[11px] font-semibold transition-colors ${
                            dark
                                ? 'bg-white/10 text-[#D9EBE6] hover:bg-white/18 hover:text-white'
                                : 'border border-[#DCE4E0] bg-white text-slate-700 hover:border-[#0E4D45] hover:text-[#0E4D45]'
                        }`}
                    >
                        <span>Tab Baru</span>
                        <ExternalLink className="h-3 w-3" />
                    </a>
                    <a
                        href={downloadUrl}
                        className="inline-flex items-center gap-1 rounded-full bg-[#0E4D45] px-3 py-1.5 text-[11px] font-semibold text-white hover:bg-[#0B3E38]"
                    >
                        <Download className="h-3 w-3" />
                        <span>Unduh PDF</span>
                    </a>
                    <button
                        type="button"
                        onClick={() => setExpanded((v) => !v)}
                        className={`inline-flex items-center gap-1 rounded-full px-2.5 py-1.5 text-[11px] font-semibold transition-colors ${
                            dark
                                ? 'bg-white/8 text-[#C6DBD5] hover:bg-white/15'
                                : 'bg-[#ECF2F0] text-[#0E4D45] hover:bg-[#DCEBE6]'
                        }`}
                    >
                        {expanded ? (
                            <>
                                <ChevronUp className="h-3.5 w-3.5" />
                                <span className="hidden sm:inline">Tutup</span>
                            </>
                        ) : (
                            <>
                                <ChevronDown className="h-3.5 w-3.5" />
                                <span className="hidden sm:inline">Buka Slide</span>
                            </>
                        )}
                    </button>
                </div>
            </div>

            {expanded && (
                <div className={dark ? 'bg-[#0A1614]' : 'bg-[#EEF1EE]'}>
                    <iframe
                        src={`${inlineUrl}#view=FitH`}
                        title={label}
                        className="h-[520px] w-full border-0 lg:h-[620px]"
                    />
                </div>
            )}
        </section>
    );
}
