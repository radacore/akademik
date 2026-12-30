import { AlertTriangle, Trash2 } from 'lucide-react';

import { Modal } from './Modal';

interface ConfirmModalProps {
    open: boolean;
    onClose: () => void;
    onConfirm: () => void;
    title: string;
    description: string;
    confirmLabel?: string;
    cancelLabel?: string;
    variant?: 'danger' | 'warning';
    processing?: boolean;
}

export function ConfirmModal({
    open,
    onClose,
    onConfirm,
    title,
    description,
    confirmLabel = 'Ya, Hapus',
    cancelLabel = 'Batal',
    variant = 'danger',
    processing = false,
}: ConfirmModalProps) {
    const isDanger = variant === 'danger';

    return (
        <Modal
            open={open}
            onClose={onClose}
            title={title}
            maxWidth="sm"
            icon={
                <span
                    className={`flex h-10 w-10 items-center justify-center rounded-xl ${
                        isDanger ? 'bg-red-50 text-red-600' : 'bg-[#FDF6DC] text-[#8A6D10]'
                    }`}
                >
                    {isDanger ? <Trash2 className="h-5 w-5" /> : <AlertTriangle className="h-5 w-5" />}
                </span>
            }
        >
            <p className="text-sm leading-relaxed text-slate-600">{description}</p>
            <div className="mt-6 flex items-center justify-end gap-2.5">
                <button
                    type="button"
                    disabled={processing}
                    onClick={onClose}
                    className="rounded-full border border-[#DCE4E0] bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                >
                    {cancelLabel}
                </button>
                <button
                    type="button"
                    disabled={processing}
                    onClick={onConfirm}
                    className={`rounded-full px-5 py-2 text-xs font-semibold text-white shadow-sm transition-colors disabled:opacity-50 ${
                        isDanger
                            ? 'bg-red-600 hover:bg-red-700'
                            : 'bg-[#0E4D45] hover:bg-[#0B3E38]'
                    }`}
                >
                    {processing ? 'Memproses...' : confirmLabel}
                </button>
            </div>
        </Modal>
    );
}
