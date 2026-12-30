import { Head } from '@inertiajs/react';
import { search, searchKeymap } from '@codemirror/search';
import {
    SandpackCodeEditor,
    SandpackConsole,
    SandpackLayout,
    SandpackPreview,
    SandpackProvider,
    useSandpack,
} from '@codesandbox/sandpack-react';
import { Code2, Moon, RotateCcw, Sun, Terminal } from 'lucide-react';
import { useEffect, useMemo, useState } from 'react';

type PlaygroundTemplate = 'static' | 'react';

interface ExtractedBlock {
    lang: string;
    filename: string;
    code: string;
}

interface PlaygroundConfig {
    template: PlaygroundTemplate;
    files: Record<string, string>;
    activeFile: string;
    dependencies: Record<string, string>;
    extractedCount: number;
}

interface Props {
    course: {
        id: number;
        title: string;
    };
    classroom: {
        code: string;
        study_program: string;
    };
    lesson: {
        id: number;
        slug: string;
        title: string;
        meeting_number: number;
        chapter_title: string;
        content_md: string;
    };
}

function extractCodeBlocks(md: string): ExtractedBlock[] {
    const blocks: ExtractedBlock[] = [];
    const normalized = md.replace(/\r\n/g, '\n');
    const rx = /```([^\n`]*)\n([\s\S]*?)```/g;
    let match: RegExpExecArray | null;
    while ((match = rx.exec(normalized)) !== null) {
        const header = match[1].trim();
        const code = match[2].trim();
        if (!code) continue;

        let lang = header.toLowerCase();
        let filename = '';
        const colonIdx = header.indexOf(':');
        if (colonIdx >= 0) {
            lang = header.slice(0, colonIdx).trim().toLowerCase();
            filename = header.slice(colonIdx + 1).trim();
        }
        if (
            ['mermaid', 'bash', 'sh', 'shell', 'zsh', 'text', 'txt', 'markdown', 'md', 'sql', 'diff'].includes(
                lang,
            )
        ) {
            continue;
        }
        blocks.push({ lang, filename, code });
    }
    return blocks;
}

function normalizeStaticPath(filename: string, lang: string, idx: number): string {
    if (filename) {
        const parts = filename.replace(/^\.\//, '').split('/').filter(Boolean);
        const clean =
            parts.length > 1 && /^pertemuan-\d+$/i.test(parts[0])
                ? parts.slice(1).join('/')
                : parts.join('/');
        return '/' + clean;
    }
    if (lang === 'html') return '/index.html';
    if (lang === 'css') return '/styles.css';
    if (lang === 'js' || lang === 'javascript') return idx === 0 ? '/app.js' : `/script-${idx}.js`;
    return `/file-${idx}.txt`;
}

function normalizeReactPath(filename: string, lang: string, idx: number): string {
    if (filename) {
        let clean = filename.replace(/^\.\//, '').replace(/^src\//, '');
        if (!clean.startsWith('/')) clean = '/' + clean;
        return clean;
    }
    if (lang === 'css') return '/styles.css';
    if (lang === 'jsx' || lang === 'tsx') return idx === 0 ? '/App.js' : `/Component${idx}.js`;
    if (lang === 'js' || lang === 'javascript') return `/utils-${idx}.js`;
    return `/file-${idx}.js`;
}

function detectExportedComponentName(code: string): { name: string; isDefault: boolean } | null {
    const defFn = /export\s+default\s+function\s+([A-Z][A-Za-z0-9_]*)/.exec(code);
    if (defFn) return { name: defFn[1], isDefault: true };
    if (/export\s+default\s+/.test(code)) return { name: 'MainComponent', isDefault: true };
    const namedFn = /export\s+(?:function|const)\s+([A-Z][A-Za-z0-9_]*)/.exec(code);
    if (namedFn) return { name: namedFn[1], isDefault: false };
    return null;
}

const DEFAULT_STATIC_FILES: Record<string, string> = {
    '/index.html': `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>LabWeb Playground</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="min-h-screen bg-[#F5F6F1] p-6 text-[#112420]">
  <main class="mx-auto max-w-xl rounded-2xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
    <h1 class="text-xl font-bold text-[#0E4D45]">LabWeb Live Playground</h1>
    <p class="mt-2 text-sm text-slate-600">Edit kode HTML, CSS, atau JavaScript di sebelah kiri untuk melihat hasilnya secara langsung.</p>
    <button id="btn-demo" class="mt-4 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white">
      Coba Klik
    </button>
    <p id="output" class="mt-3 text-sm font-medium text-[#0E4D45]"></p>
  </main>
  <script src="app.js"></script>
</body>
</html>`,
    '/app.js': `const btn = document.querySelector('#btn-demo');
const output = document.querySelector('#output');
let count = 0;

btn?.addEventListener('click', () => {
  count += 1;
  output.textContent = \`Tombol diklik \${count}x!\`;
  console.log('Klik ke-', count);
});`,
};

const DEFAULT_REACT_FILES: Record<string, string> = {
    '/App.js': `import { useState } from 'react';

export default function App() {
  const [count, setCount] = useState(0);

  return (
    <main className="min-h-screen bg-[#F5F6F1] p-6 text-[#112420]">
      <div className="mx-auto max-w-xl rounded-2xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
        <h1 className="text-xl font-bold text-[#0E4D45]">LabWeb React Playground</h1>
        <p className="mt-2 text-sm text-slate-600">
          Mulai bereksperimen dengan komponen React, state, hooks, atau fetch REST API langsung di browser.
        </p>
        <button
          type="button"
          onClick={() => setCount((c) => c + 1)}
          className="mt-4 rounded-full bg-[#0E4D45] px-4 py-2 text-xs font-semibold text-white"
        >
          Counter: {count}
        </button>
      </div>
    </main>
  );
}`,
};

function buildPlaygroundConfig(
    contentMD: string,
    forcedTemplate?: PlaygroundTemplate | 'auto',
): PlaygroundConfig {
    const blocks = extractCodeBlocks(contentMD);
    // Prefer named files (e.g. ```html:index.html, ```javascript:app.js) if present so short conceptual snippets don't clutter the workspace
    const namedBlocks = blocks.filter((b) => b.filename !== '');
    const usableBlocks = namedBlocks.length > 0 ? namedBlocks : blocks;

    const hasReactSignals = usableBlocks.some(
        (b) =>
            b.lang === 'jsx' ||
            b.lang === 'tsx' ||
            b.filename.endsWith('.jsx') ||
            b.filename.endsWith('.tsx') ||
            /from\s+['"]react(?:-router-dom)?['"]/.test(b.code),
    );

    const template: PlaygroundTemplate =
        forcedTemplate && forcedTemplate !== 'auto'
            ? forcedTemplate
            : hasReactSignals
              ? 'react'
              : 'static';

    if (forcedTemplate && forcedTemplate !== 'auto') {
        const defaultFiles = forcedTemplate === 'react' ? DEFAULT_REACT_FILES : DEFAULT_STATIC_FILES;
        return {
            template: forcedTemplate,
            files: { ...defaultFiles },
            activeFile: forcedTemplate === 'react' ? '/App.js' : '/index.html',
            dependencies: forcedTemplate === 'react' ? { 'react-router-dom': '^6.28.0' } : {},
            extractedCount: 0,
        };
    }

    if (usableBlocks.length === 0) {
        return {
            template: 'static',
            files: { ...DEFAULT_STATIC_FILES },
            activeFile: '/index.html',
            dependencies: {},
            extractedCount: 0,
        };
    }

    if (template === 'react') {
        const files: Record<string, string> = {};
        const dependencies: Record<string, string> = {};
        let firstComponentPath = '';
        let firstComponentExport: { name: string; isDefault: boolean } | null = null;

        usableBlocks.forEach((b, idx) => {
            if (b.lang === 'json' && b.filename.includes('package.json')) return;
            if (b.lang === 'html') return;
            const path = normalizeReactPath(b.filename, b.lang, idx);
            files[path] = b.code;
            if (/react-router-dom/.test(b.code)) {
                dependencies['react-router-dom'] = '^6.28.0';
            }
            if (!firstComponentPath && (path.endsWith('.jsx') || path.endsWith('.js'))) {
                const exp = detectExportedComponentName(b.code);
                if (exp) {
                    firstComponentPath = path;
                    firstComponentExport = exp;
                }
            }
        });

        const hasApp = Boolean(files['/App.js'] || files['/App.jsx']);
        if (!hasApp) {
            if (firstComponentPath && firstComponentExport) {
                const relImport = '.' + firstComponentPath.replace(/\.(jsx|js)$/, '');
                const exp = firstComponentExport as { name: string; isDefault: boolean };
                const importLine = exp.isDefault
                    ? `import ${exp.name} from '${relImport}';`
                    : `import { ${exp.name} } from '${relImport}';`;
                files['/App.js'] = `${importLine}\n\nexport default function App() {\n  return <${exp.name} />;\n}\n`;
            } else {
                files['/App.js'] = DEFAULT_REACT_FILES['/App.js'];
            }
        }

        const activeFile = firstComponentPath || (files['/App.jsx'] ? '/App.jsx' : '/App.js');
        return {
            template: 'react',
            files,
            activeFile,
            dependencies,
            extractedCount: usableBlocks.length,
        };
    }

    const files: Record<string, string> = {};
    let jsPath = '';
    let cssPath = '';
    usableBlocks.forEach((b, idx) => {
        if (b.lang === 'json') return;
        const path = normalizeStaticPath(b.filename, b.lang, idx);
        files[path] = b.code;
        if (path.endsWith('.js') && !jsPath) jsPath = path;
        if (path.endsWith('.css') && !cssPath) cssPath = path;
    });

    if (!files['/index.html']) {
        const cssLink = cssPath ? `  <link rel="stylesheet" href="${cssPath.slice(1)}" />\n` : '';
        const jsScript = jsPath ? `  <script type="module" src="${jsPath.slice(1)}"></script>\n` : '';
        files['/index.html'] = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>LabWeb Playground</title>
  <script src="https://cdn.tailwindcss.com"></script>
${cssLink}</head>
<body class="min-h-screen bg-[#F5F6F1] p-6 text-[#112420]">
  <main id="app" class="mx-auto max-w-3xl rounded-2xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
    <h1 class="text-lg font-bold text-[#0E4D45]">Output Praktik</h1>
    <p class="mt-1 text-xs text-slate-500">Buka tab Console di kanan bawah jika skrip mencetak output ke console.log.</p>
  </main>
${jsScript}</body>
</html>`;
    }

    const activeFile = jsPath || '/index.html';
    return {
        template: 'static',
        files,
        activeFile,
        dependencies: {},
        extractedCount: usableBlocks.length,
    };
}

function PlaygroundPersistence({
    storageKey,
    onResetReady,
}: {
    storageKey: string;
    onResetReady: (resetFn: () => void) => void;
}) {
    const { sandpack } = useSandpack();

    useEffect(() => {
        onResetReady(() => {
            try {
                localStorage.removeItem(storageKey);
            } catch {
                // ignore
            }
            sandpack.resetAllFiles();
        });
    }, [storageKey, sandpack, onResetReady]);

    useEffect(() => {
        const timer = window.setTimeout(() => {
            try {
                const serialized: Record<string, string> = {};
                for (const [path, fileObj] of Object.entries(sandpack.files)) {
                    serialized[path] = fileObj.code;
                }
                localStorage.setItem(storageKey, JSON.stringify(serialized));
            } catch {
                // ignore
            }
        }, 500);
        return () => window.clearTimeout(timer);
    }, [sandpack.files, storageKey]);

    return null;
}

function hashString(input: string): string {
    let h = 2166136261;
    for (let i = 0; i < input.length; i++) {
        h ^= input.charCodeAt(i);
        h = Math.imul(h, 16777619);
    }
    return (h >>> 0).toString(36);
}

export default function ReaderPlayground({ course, classroom, lesson }: Props) {
    const [mode, setMode] = useState<'auto' | PlaygroundTemplate>('auto');
    const [dark, setDark] = useState(true);
    const [resetHandler, setResetHandler] = useState<(() => void) | null>(null);

    const baseConfig = useMemo(() => buildPlaygroundConfig(lesson.content_md, mode), [lesson.content_md, mode]);
    const [showConsole, setShowConsole] = useState(() => baseConfig.template === 'react');

    const contentHash = useMemo(() => hashString(lesson.content_md), [lesson.content_md]);
    const storageKey = `labweb_pg_${course.id}_${lesson.id}_${mode}_${contentHash}`;

    useEffect(() => {
        setShowConsole(baseConfig.template === 'react');
    }, [baseConfig.template]);

    const initialFiles = useMemo(() => {
        try {
            const raw = localStorage.getItem(storageKey);
            if (raw) {
                const parsed = JSON.parse(raw) as Record<string, string>;
                if (parsed && typeof parsed === 'object' && Object.keys(parsed).length > 0) {
                    return { ...baseConfig.files, ...parsed };
                }
            }
        } catch {
            // ignore
        }
        return baseConfig.files;
    }, [baseConfig.files, storageKey]);

    return (
        <div
            className={`flex h-screen flex-col overflow-hidden ${
                dark ? 'bg-[#091412] text-white' : 'bg-[#F5F6F1] text-[#112420]'
            }`}
        >
            <Head title={`Live Playground · P${lesson.meeting_number} ${lesson.title}`} />
            <header className="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-white/10 bg-gradient-to-r from-[#0E4D45] via-[#0F534A] to-[#0B3F39] px-4 py-2.5 text-white sm:px-5">
                <div className="flex min-w-0 items-center gap-2.5">
                    <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-white/15">
                        <Code2 className="h-4 w-4 text-[#F6D87A]" />
                    </span>
                    <div className="min-w-0">
                        <div className="flex items-center gap-2">
                            <h1 className="truncate text-sm font-semibold">
                                Live Playground · P{lesson.meeting_number} — {lesson.title}
                            </h1>
                            <span className="hidden rounded-full bg-[#F6D87A] px-2 py-0.5 font-mono text-[10px] font-bold text-[#3B2E06] sm:inline">
                                {classroom.code}
                            </span>
                        </div>
                        <p className="truncate text-[11px] text-white/75">
                            {course.title} ·{' '}
                            {mode === 'auto' && baseConfig.extractedCount > 0
                                ? `Memuat ${baseConfig.extractedCount} file praktik dari modul (${baseConfig.template === 'react' ? 'React' : 'HTML/CSS/JS'}) · Auto-save aktif`
                                : `Mode ${baseConfig.template === 'react' ? 'React + Tailwind' : 'HTML/CSS/JS + Tailwind'} · Auto-save aktif`}
                        </p>
                    </div>
                </div>

                <div className="flex flex-wrap items-center gap-1.5">
                    <div className="inline-flex rounded-full bg-white/10 p-0.5 text-[11px] font-semibold">
                        <button
                            type="button"
                            onClick={() => setMode('auto')}
                            className={`rounded-full px-3 py-1 transition-colors ${
                                mode === 'auto'
                                    ? 'bg-white text-[#0E4D45]'
                                    : 'text-white/80 hover:text-white'
                            }`}
                        >
                            Kode Modul
                        </button>
                        <button
                            type="button"
                            onClick={() => setMode('static')}
                            className={`rounded-full px-3 py-1 transition-colors ${
                                mode === 'static'
                                    ? 'bg-white text-[#0E4D45]'
                                    : 'text-white/80 hover:text-white'
                            }`}
                        >
                            HTML/JS
                        </button>
                        <button
                            type="button"
                            onClick={() => setMode('react')}
                            className={`rounded-full px-3 py-1 transition-colors ${
                                mode === 'react'
                                    ? 'bg-white text-[#0E4D45]'
                                    : 'text-white/80 hover:text-white'
                            }`}
                        >
                            React
                        </button>
                    </div>

                    <button
                        type="button"
                        onClick={() => setShowConsole((v) => !v)}
                        className={`inline-flex items-center gap-1 rounded-full border px-3 py-1.5 text-[11px] font-semibold transition-colors ${
                            showConsole
                                ? 'border-[#F6D87A]/50 bg-[#F6D87A]/20 text-[#F6D87A]'
                                : 'border-white/15 bg-white/10 text-white/85 hover:bg-white/20'
                        }`}
                    >
                        <Terminal className="h-3.5 w-3.5" />
                        <span className="hidden sm:inline">Console</span>
                    </button>

                    <button
                        type="button"
                        onClick={() => resetHandler?.()}
                        title="Reset kode ke awal modul"
                        className="inline-flex items-center gap-1 rounded-full border border-white/15 bg-white/10 px-3 py-1.5 text-[11px] font-semibold text-white/90 hover:bg-white/20"
                    >
                        <RotateCcw className="h-3.5 w-3.5" />
                        <span className="hidden sm:inline">Reset</span>
                    </button>

                    <button
                        type="button"
                        onClick={() => setDark((v) => !v)}
                        title="Ganti tema editor"
                        className="flex h-8 w-8 items-center justify-center rounded-full border border-white/15 bg-white/10 text-white hover:bg-white/20"
                    >
                        {dark ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
                    </button>
                </div>
            </header>

            <div className="min-h-0 flex-1 overflow-hidden">
                <SandpackProvider
                    key={`${lesson.id}-${mode}-${baseConfig.template}`}
                    template={baseConfig.template}
                    theme={dark ? 'dark' : 'light'}
                    files={initialFiles}
                    customSetup={
                        Object.keys(baseConfig.dependencies).length > 0
                            ? { dependencies: baseConfig.dependencies }
                            : undefined
                    }
                    options={{
                        activeFile: baseConfig.activeFile,
                        externalResources: ['https://cdn.tailwindcss.com'],
                        recompileMode: 'delayed',
                        recompileDelay: 400,
                    }}
                    style={{ height: '100%' }}
                >
                    <PlaygroundPersistence
                        storageKey={storageKey}
                        onResetReady={(fn) => setResetHandler(() => fn)}
                    />
                    <SandpackLayout
                        style={{
                            height: '100%',
                            borderRadius: 0,
                            border: 'none',
                        }}
                    >
                        <SandpackCodeEditor
                            showTabs
                            showLineNumbers
                            showInlineErrors
                            wrapContent
                            extensions={[search({ top: true })]}
                            extensionsKeymap={[...searchKeymap]}
                            style={{ height: '100%', minHeight: 0 }}
                        />
                        <div className="flex h-full min-h-0 flex-1 flex-col">
                            <SandpackPreview
                                showOpenInCodeSandbox={false}
                                showRefreshButton
                                style={{
                                    flex: showConsole ? '1 1 68%' : '1 1 100%',
                                    minHeight: 0,
                                }}
                            />
                            {showConsole && (
                                <SandpackConsole
                                    style={{
                                        flex: '0 0 32%',
                                        minHeight: '140px',
                                        borderTop: dark
                                            ? '1px solid #1B342F'
                                            : '1px solid #E7ECE9',
                                    }}
                                />
                            )}
                        </div>
                    </SandpackLayout>
                </SandpackProvider>
            </div>
        </div>
    );
}
