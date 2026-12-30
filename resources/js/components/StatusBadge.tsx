import { useRef, useState } from 'react';
import { createPortal } from 'react-dom';

const STATUS_STYLES: Record<string, string> = {
    Aktif: 'bg-[#0E4D45] text-white',
    Selesai: 'bg-[#0E4D45] text-white',
    Lulus: 'bg-[#0E4D45] text-white',
    approved: 'bg-[#0E4D45] text-white',
    featured: 'bg-[#F6D87A] text-[#3B2E06]',
    submitted: 'bg-[#DCEBE6] text-[#0E4D45]',
    revision: 'bg-[#F6D87A] text-[#3B2E06]',
    core: 'bg-[#ECF2F0] text-[#0E4D45]',
    full: 'bg-[#0E4D45] text-white',
    extension: 'bg-[#F6D87A] text-[#3B2E06]',
    uts: 'bg-[#F6D87A] text-[#3B2E06]',
    uas: 'bg-[#0E4D45] text-white',
    Terkunci: 'bg-[#F0F4F2] text-slate-500',
    Arsip: 'bg-[#F0F4F2] text-slate-500',
};

const STATUS_LABELS: Record<string, string> = {
    approved: 'Disetujui',
    featured: 'Pilihan Terbaik',
    submitted: 'Menunggu Review',
    revision: 'Perlu Revisi',
    core: 'Jalur Inti',
    full: 'Lengkap (+Ekstensi)',
    extension: 'Ekstensi',
    uts: 'UTS',
    uas: 'UAS',
};

const STATUS_TOOLTIPS: Record<string, string> = {
    core: 'Cukup menuntaskan Modul Inti saja',
    full: 'Wajib menuntaskan Modul Inti + Modul Ekstensi',
};

export function StatusBadge({
    status,
    label,
    tooltip,
}: {
    status: string;
    label?: string;
    tooltip?: string;
}) {
    const cls = STATUS_STYLES[status] ?? 'bg-[#ECF2F0] text-[#0E4D45]';
    const text = label ?? STATUS_LABELS[status] ?? status;
    const tipText = tooltip ?? STATUS_TOOLTIPS[status];

    const ref = useRef<HTMLSpanElement>(null);
    const [pos, setPos] = useState<{ top: number; left: number } | null>(null);

    function showTooltip() {
        if (!tipText || !ref.current) return;
        const rect = ref.current.getBoundingClientRect();
        setPos({
            top: rect.top - 8,
            left: rect.left + rect.width / 2,
        });
    }

    function hideTooltip() {
        setPos(null);
    }

    return (
        <>
            <span
                ref={ref}
                tabIndex={tipText ? 0 : undefined}
                onMouseEnter={showTooltip}
                onMouseLeave={hideTooltip}
                onFocus={showTooltip}
                onBlur={hideTooltip}
                aria-label={tipText ? `${text}: ${tipText}` : undefined}
                className={`inline-flex items-center rounded-full px-3 py-1 text-[11px] font-semibold whitespace-nowrap ${cls} ${
                    tipText ? 'cursor-help' : ''
                }`}
            >
                {text}
            </span>

            {tipText &&
                pos &&
                typeof document !== 'undefined' &&
                createPortal(
                    <div
                        role="tooltip"
                        style={{ top: pos.top, left: pos.left }}
                        className="pointer-events-none fixed z-[9999] -translate-x-1/2 -translate-y-full rounded-xl bg-[#112420] px-3 py-1.5 text-[11px] font-medium whitespace-nowrap text-white shadow-lg"
                    >
                        {tipText}
                        <span className="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-[#112420]" />
                    </div>,
                    document.body,
                )}
        </>
    );
}
