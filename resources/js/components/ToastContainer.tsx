import { AlertCircle, CheckCircle2, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

interface ToastItem {
    id: number;
    type: 'success' | 'error';
    message: string;
}

interface ToastContainerProps {
    flash: Record<string, unknown>;
}

export function ToastContainer({ flash }: ToastContainerProps) {
    const [toasts, setToasts] = useState<ToastItem[]>([]);
    const nextIdRef = useRef(1);
    const lastFlashRef = useRef<Record<string, unknown> | null>(null);

    useEffect(() => {
        if (!flash || flash === lastFlashRef.current) return;
        lastFlashRef.current = flash;

        const incoming: ToastItem[] = [];
        if (typeof flash.success === 'string' && flash.success.trim() !== '') {
            incoming.push({
                id: nextIdRef.current++,
                type: 'success',
                message: flash.success,
            });
        }
        if (typeof flash.error === 'string' && flash.error.trim() !== '') {
            incoming.push({
                id: nextIdRef.current++,
                type: 'error',
                message: flash.error,
            });
        }
        if (incoming.length === 0) return;

        setToasts((prev) => [...prev, ...incoming]);

        const timers = incoming.map((item) =>
            window.setTimeout(() => {
                setToasts((prev) => prev.filter((t) => t.id !== item.id));
            }, 5200),
        );

        return () => {
            timers.forEach((t) => window.clearTimeout(t));
        };
    }, [flash]);

    if (toasts.length === 0) return null;

    return createPortal(
        <div
            aria-live="polite"
            className="pointer-events-none fixed top-5 right-5 z-[80] flex w-full max-w-sm flex-col gap-2.5 px-4 sm:px-0"
        >
            {toasts.map((toast) => {
                const isSuccess = toast.type === 'success';
                return (
                    <div
                        key={toast.id}
                        role={isSuccess ? 'status' : 'alert'}
                        className={`pointer-events-auto flex items-start gap-3 rounded-2xl border bg-white p-4 shadow-xl ring-1 ${
                            isSuccess
                                ? 'border-emerald-200 ring-emerald-900/5'
                                : 'border-red-200 ring-red-900/5'
                        }`}
                    >
                        <span
                            className={`mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-xl ${
                                isSuccess
                                    ? 'bg-[#ECF2F0] text-[#0E4D45]'
                                    : 'bg-red-50 text-red-600'
                            }`}
                        >
                            {isSuccess ? (
                                <CheckCircle2 className="h-4 w-4" />
                            ) : (
                                <AlertCircle className="h-4 w-4" />
                            )}
                        </span>
                        <div className="min-w-0 flex-1">
                            <p
                                className={`text-xs font-bold ${
                                    isSuccess ? 'text-[#0E4D45]' : 'text-red-700'
                                }`}
                            >
                                {isSuccess ? 'Berhasil' : 'Perhatian'}
                            </p>
                            <p className="mt-0.5 text-xs leading-relaxed text-slate-700">
                                {toast.message}
                            </p>
                        </div>
                        <button
                            type="button"
                            onClick={() => setToasts((prev) => prev.filter((t) => t.id !== toast.id))}
                            aria-label="Tutup notifikasi"
                            className="rounded-full p-1 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-700"
                        >
                            <X className="h-3.5 w-3.5" />
                        </button>
                    </div>
                );
            })}
        </div>,
        document.body,
    );
}
