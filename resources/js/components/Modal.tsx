import { X } from 'lucide-react';
import { type ReactNode, useEffect } from 'react';
import { createPortal } from 'react-dom';

interface ModalProps {
    open: boolean;
    onClose: () => void;
    title: string;
    subtitle?: string;
    icon?: ReactNode;
    maxWidth?: 'sm' | 'md' | 'lg' | 'xl';
    children: ReactNode;
}

const WIDTH_CLASS: Record<NonNullable<ModalProps['maxWidth']>, string> = {
    sm: 'max-w-md',
    md: 'max-w-lg',
    lg: 'max-w-2xl',
    xl: 'max-w-3xl',
};

export function Modal({
    open,
    onClose,
    title,
    subtitle,
    icon,
    maxWidth = 'lg',
    children,
}: ModalProps) {
    useEffect(() => {
        if (!open) return;
        function handleKeyDown(e: KeyboardEvent) {
            if (e.key === 'Escape') {
                onClose();
            }
        }
        document.addEventListener('keydown', handleKeyDown);
        const prevOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        return () => {
            document.removeEventListener('keydown', handleKeyDown);
            document.body.style.overflow = prevOverflow;
        };
    }, [open, onClose]);

    if (!open) return null;

    return createPortal(
        <div
            className="fixed inset-0 z-[70] flex items-center justify-center p-4 sm:p-6"
            role="dialog"
            aria-modal="true"
            aria-label={title}
        >
            <div
                className="fixed inset-0 bg-[#091A17]/55 backdrop-blur-xs transition-opacity"
                onClick={onClose}
            />
            <div
                className={`relative z-10 w-full ${WIDTH_CLASS[maxWidth]} max-h-[90vh] overflow-y-auto rounded-[22px] border border-[#DCE4E0] bg-white shadow-2xl`}
            >
                <div className="sticky top-0 z-10 flex items-start justify-between gap-3 border-b border-[#EEF2EF] bg-white/95 px-6 py-4 backdrop-blur-sm">
                    <div className="flex items-start gap-3">
                        {icon && <div className="shrink-0">{icon}</div>}
                        <div>
                            <h2 className="text-base font-semibold text-[#112420]">{title}</h2>
                            {subtitle && <p className="mt-0.5 text-xs text-slate-500">{subtitle}</p>}
                        </div>
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Tutup modal"
                        className="rounded-full p-1.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-700"
                    >
                        <X className="h-4 w-4" />
                    </button>
                </div>
                <div className="p-6">{children}</div>
            </div>
        </div>,
        document.body,
    );
}
