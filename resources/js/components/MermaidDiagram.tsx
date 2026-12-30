import { Check, Code2, Copy, Maximize2, Minus, Network, Plus, X } from 'lucide-react';
import { useEffect, useId, useState } from 'react';

let mermaidCounter = 0;

export function MermaidDiagram({
    code,
    title,
    dark = false,
}: {
    code: string;
    title?: string;
    dark?: boolean;
}) {
    const reactId = useId().replace(/[^a-zA-Z0-9]/g, '');
    const [svg, setSvg] = useState<string>('');
    const [error, setError] = useState<string | null>(null);
    const [loading, setLoading] = useState(true);
    const [showSource, setShowSource] = useState(false);
    const [copied, setCopied] = useState(false);
    const [maximized, setMaximized] = useState(false);
    const [zoom, setZoom] = useState(100);

    useEffect(() => {
        let cancelled = false;
        setLoading(true);
        setError(null);

        async function renderDiagram() {
            try {
                const mod = await import('mermaid');
                const mermaid = mod.default;

                mermaid.initialize({
                    startOnLoad: false,
                    securityLevel: 'loose',
                    fontFamily: '"Plus Jakarta Sans", ui-sans-serif, system-ui, sans-serif',
                    theme: dark ? 'dark' : 'base',
                    themeVariables: dark
                        ? {
                              primaryColor: '#16312C',
                              primaryTextColor: '#EAF4F1',
                              primaryBorderColor: '#4BA594',
                              lineColor: '#86E0CE',
                              secondaryColor: '#1C3B35',
                              tertiaryColor: '#122623',
                              background: '#10221F',
                              mainBkg: '#16312C',
                              nodeBorder: '#4BA594',
                              clusterBkg: '#122623',
                              clusterBorder: '#2C5C53',
                              edgeLabelBackground: '#10221F',
                          }
                        : {
                              primaryColor: '#ECF2F0',
                              primaryTextColor: '#112420',
                              primaryBorderColor: '#0E4D45',
                              lineColor: '#0E4D45',
                              secondaryColor: '#FFF8E1',
                              secondaryBorderColor: '#D4A537',
                              tertiaryColor: '#FAFBF9',
                              background: '#FFFFFF',
                              mainBkg: '#ECF2F0',
                              nodeBorder: '#0E4D45',
                              clusterBkg: '#FAFBF9',
                              clusterBorder: '#B9C8C3',
                              edgeLabelBackground: '#FFFFFF',
                          },
                });

                const id = `labweb-mermaid-${reactId}-${++mermaidCounter}`;
                const { svg: renderedSvg } = await mermaid.render(id, code.trim());
                if (!cancelled) {
                    setSvg(renderedSvg);
                    setError(null);
                    setLoading(false);
                }
            } catch (err) {
                if (!cancelled) {
                    const msg = err instanceof Error ? err.message : 'Sintaks diagram Mermaid tidak valid.';
                    setError(msg);
                    setSvg('');
                    setLoading(false);
                }
            }
        }

        void renderDiagram();
        return () => {
            cancelled = true;
        };
    }, [code, dark, reactId]);

    useEffect(() => {
        if (!maximized) return;
        function onKey(e: KeyboardEvent) {
            if (e.key === 'Escape') setMaximized(false);
        }
        const prev = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        window.addEventListener('keydown', onKey);
        return () => {
            document.body.style.overflow = prev;
            window.removeEventListener('keydown', onKey);
        };
    }, [maximized]);

    function handleCopy() {
        void navigator.clipboard.writeText(code).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1800);
        });
    }

    const displayTitle = title
        ? title.replace(/[-_]+/g, ' ').replace(/\.mmd$/i, '')
        : 'Diagram Visual';

    return (
        <>
            <figure
                className={`my-5 overflow-hidden rounded-2xl border shadow-xs ${
                    dark ? 'border-white/12 bg-[#0F221F]' : 'border-[#DCE4E0] bg-white'
                }`}
            >
                <div
                    className={`flex flex-wrap items-center justify-between gap-2 border-b px-4 py-2.5 ${
                        dark ? 'border-white/10 bg-[#142925]' : 'border-[#E7ECE9] bg-[#FAFBF9]'
                    }`}
                >
                    <div className="flex min-w-0 items-center gap-2">
                        <span
                            className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-lg ${
                                dark ? 'bg-[#1D3E37] text-[#9FE0D4]' : 'bg-[#ECF2F0] text-[#0E4D45]'
                            }`}
                        >
                            <Network className="h-3.5 w-3.5" />
                        </span>
                        <span
                            className={`truncate text-xs font-semibold capitalize ${
                                dark ? 'text-white' : 'text-[#112420]'
                            }`}
                        >
                            {displayTitle}
                        </span>
                        <span
                            className={`rounded-full px-2 py-0.5 font-mono text-[10px] font-semibold uppercase ${
                                dark ? 'bg-white/10 text-[#F6D87A]' : 'bg-[#ECF2F0] text-[#0E4D45]'
                            }`}
                        >
                            Diagram
                        </span>
                    </div>

                    <div className="flex items-center gap-1.5">
                        <button
                            type="button"
                            onClick={() => setShowSource((s) => !s)}
                            className={`inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-[11px] font-medium transition-colors ${
                                dark
                                    ? 'bg-white/8 text-[#C6DBD5] hover:bg-white/15 hover:text-white'
                                    : 'border border-[#DCE4E0] bg-white text-slate-600 hover:border-[#0E4D45] hover:text-[#0E4D45]'
                            }`}
                        >
                            <Code2 className="h-3 w-3" />
                            <span>{showSource ? 'Tutup Kode' : 'Kode'}</span>
                        </button>
                        {svg && (
                            <button
                                type="button"
                                onClick={() => {
                                    setZoom(100);
                                    setMaximized(true);
                                }}
                                className={`inline-flex items-center gap-1 rounded-full px-3 py-1 text-[11px] font-semibold transition-colors ${
                                    dark
                                        ? 'bg-[#0E4D45] text-white hover:bg-[#156157]'
                                        : 'bg-[#0E4D45] text-white hover:bg-[#0B3E38]'
                                }`}
                            >
                                <Maximize2 className="h-3 w-3" />
                                <span>Perbesar</span>
                            </button>
                        )}
                    </div>
                </div>

                <div className="overflow-x-auto p-5">
                    {loading && (
                        <div className="flex items-center justify-center py-8 text-xs text-slate-400">
                            Merender diagram visual...
                        </div>
                    )}
                    {!loading && error && (
                        <div className="space-y-2 rounded-xl border border-amber-300/60 bg-amber-50 p-4 text-xs text-amber-900">
                            <p className="font-semibold">Diagram Mermaid belum dapat dirender (cek sintaks):</p>
                            <p className="font-mono text-[11px] opacity-85">{error}</p>
                            <pre className="mt-2 overflow-x-auto rounded-lg bg-[#1E1E1E] p-3 font-mono text-[11px] text-[#E2ECE9]">
                                {code}
                            </pre>
                        </div>
                    )}
                    {!loading && !error && svg && (
                        <div
                            className="flex justify-center [&_svg]:h-auto [&_svg]:max-w-full"
                            dangerouslySetInnerHTML={{ __html: svg }}
                        />
                    )}
                </div>

                {showSource && (
                    <div className="border-t border-white/10 bg-[#1E1E1E] p-4">
                        <div className="mb-2 flex items-center justify-between">
                            <span className="font-mono text-[11px] text-[#9CDCFE]">Sumber Mermaid</span>
                            <button
                                type="button"
                                onClick={handleCopy}
                                className="inline-flex items-center gap-1 rounded-full bg-white/10 px-2.5 py-1 text-[11px] text-[#D4D4D4] hover:bg-white/18 hover:text-white"
                            >
                                {copied ? (
                                    <>
                                        <Check className="h-3 w-3 text-[#38D399]" />
                                        <span className="text-[#38D399]">Tersalin</span>
                                    </>
                                ) : (
                                    <>
                                        <Copy className="h-3 w-3" />
                                        <span>Salin</span>
                                    </>
                                )}
                            </button>
                        </div>
                        <pre className="m-0 overflow-x-auto font-mono text-xs leading-relaxed text-[#E2ECE9]">
                            <code>{code}</code>
                        </pre>
                    </div>
                )}
            </figure>

            {maximized && svg && (
                <div
                    role="dialog"
                    aria-modal="true"
                    aria-label={`Tampilan penuh ${displayTitle}`}
                    className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-3 backdrop-blur-xs sm:p-6"
                    onClick={() => setMaximized(false)}
                >
                    <div
                        className={`flex h-[90vh] w-[96vw] max-w-6xl flex-col overflow-hidden rounded-2xl border shadow-2xl ${
                            dark ? 'border-white/15 bg-[#0F221F]' : 'border-[#DCE4E0] bg-white'
                        }`}
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div
                            className={`flex flex-wrap items-center justify-between gap-3 border-b px-5 py-3 ${
                                dark ? 'border-white/10 bg-[#142925]' : 'border-[#E7ECE9] bg-[#FAFBF9]'
                            }`}
                        >
                            <div className="flex items-center gap-2">
                                <Network className={`h-4 w-4 ${dark ? 'text-[#9FE0D4]' : 'text-[#0E4D45]'}`} />
                                <span
                                    className={`text-sm font-semibold capitalize ${
                                        dark ? 'text-white' : 'text-[#112420]'
                                    }`}
                                >
                                    {displayTitle}
                                </span>
                            </div>
                            <div className="flex items-center gap-2">
                                <div
                                    className={`inline-flex items-center overflow-hidden rounded-full border ${
                                        dark ? 'border-white/15 bg-white/8' : 'border-[#DCE4E0] bg-white'
                                    }`}
                                >
                                    <button
                                        type="button"
                                        onClick={() => setZoom((z) => Math.max(50, z - 15))}
                                        className="px-2.5 py-1.5 hover:opacity-75"
                                        title="Perkecil"
                                    >
                                        <Minus className="h-3.5 w-3.5" />
                                    </button>
                                    <span className="px-2 font-mono text-[11px] tabular-nums">{zoom}%</span>
                                    <button
                                        type="button"
                                        onClick={() => setZoom((z) => Math.min(220, z + 15))}
                                        className="px-2.5 py-1.5 hover:opacity-75"
                                        title="Perbesar"
                                    >
                                        <Plus className="h-3.5 w-3.5" />
                                    </button>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => setMaximized(false)}
                                    className="inline-flex items-center gap-1 rounded-full bg-[#0E4D45] px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
                                >
                                    <X className="h-3.5 w-3.5" />
                                    <span>Tutup</span>
                                </button>
                            </div>
                        </div>

                        <div className="flex flex-1 items-center justify-center overflow-auto p-6">
                            <div
                                style={{
                                    transform: `scale(${zoom / 100})`,
                                    transformOrigin: 'center center',
                                }}
                                className="transition-transform duration-150"
                                dangerouslySetInnerHTML={{ __html: svg }}
                            />
                        </div>
                    </div>
                </div>
            )}
        </>
    );
}
