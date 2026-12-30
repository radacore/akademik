package seeders

import "app/models"

func chaptersP13ToP16() []chapterSeed {
	return []chapterSeed{
		{
			MeetingNumber: 13,
			Title:         "Integrasi API & Siklus Efek (`useEffect`)",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p13-react-useeffect-api",
					Title:            "Menguasai useEffect, Dependency Array, Cleanup & Integrasi REST API",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 50,
					ContentMD: `Komponen React seharusnya tetap murni saat menghitung tampilan JSX. Segala aktivitas yang berhubungan dengan dunia luar—seperti **mengambil data dari REST API**, **menyimpan ke ` + "`localStorage`" + `**, atau **memasang timer**—disebut **Side Effects** dan dikelola melalui hook ` + "`useEffect`" + `.

## Langkah 1 - Memahami 3 Pola Dependency Array pada ` + "`useEffect`" + `

1. **Tanpa array dependensi** (` + "`useEffect(() => { ... })`" + `): Berjalan **di setiap render**. Sangat berbahaya jika di dalamnya ada ` + "`setState`" + ` karena akan memicu *infinite loop*!
2. **Array kosong** (` + "`useEffect(() => { ... }, [])`" + `): Berjalan **hanya satu kali** setelah komponen pertama kali muncul (*mount*). Cocok untuk pengambilan data awal halaman.
3. **Dengan dependensi** (` + "`useEffect(() => { ... }, [search])`" + `): Berjalan saat mount **dan setiap kali nilai ` + "`search`" + ` berubah**.

## Langkah 2 - Praktik Lengkap: Katalog API + Simpan Favorit ke LocalStorage

Perhatikan bagaimana kita menggabungkan **cleanup ` + "`AbortController`" + `**, tiga state jaringan (` + "`products`" + `, ` + "`loading`" + `, ` + "`error`" + `), dan sinkronisasi ` + "`favorites`" + ` ke ` + "`localStorage`" + `:

` + "```jsx:src/pages/CatalogPage.jsx" + `
import { useEffect, useState } from 'react';

export function CatalogPage() {
  const [products, setProducts] = useState([]);
  const [category, setCategory] = useState('smartphones');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [favorites, setFavorites] = useState(() => {
    try {
      return JSON.parse(localStorage.getItem('fav_products') || '[]');
    } catch {
      return [];
    }
  });

  // Effect 1: Fetch API setiap kali 'category' berubah + cleanup AbortController
  useEffect(() => {
    const controller = new AbortController();

    async function loadData() {
      setLoading(true);
      setError('');
      try {
        const res = await fetch(
          ` + "`https://dummyjson.com/products/category/${category}`" + `,
          { signal: controller.signal },
        );
        if (!res.ok) throw new Error(` + "`HTTP ${res.status}`" + `);
        const json = await res.json();
        setProducts(json.products);
      } catch (err) {
        if (err.name !== 'AbortError') {
          setError('Gagal memuat data kategori: ' + err.message);
        }
      } finally {
        setLoading(false);
      }
    }

    loadData();
    return () => controller.abort();
  }, [category]);

  // Effect 2: Sinkronkan daftar favorit ke localStorage setiap kali berubah
  useEffect(() => {
    localStorage.setItem('fav_products', JSON.stringify(favorites));
  }, [favorites]);

  function toggleFavorite(id) {
    setFavorites((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id],
    );
  }

  return (
    <section className="mx-auto max-w-5xl p-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-bold">Katalog Dinamis ({favorites.length} Favorit)</h1>
        <select
          value={category}
          onChange={(e) => setCategory(e.target.value)}
          className="rounded-xl border bg-white px-3.5 py-2 text-sm"
        >
          <option value="smartphones">Smartphones</option>
          <option value="laptops">Laptops</option>
          <option value="groceries">Groceries</option>
        </select>
      </div>

      {loading && <p className="mt-6 text-sm text-slate-500">Memuat produk kategori {category}...</p>}
      {error && <p className="mt-6 rounded-xl bg-red-50 p-4 text-sm text-red-700">{error}</p>}

      {!loading && !error && (
        <div className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {products.map((p) => {
            const isFav = favorites.includes(p.id);
            return (
              <article key={p.id} className="rounded-2xl border bg-white p-5">
                <h2 className="font-semibold">{p.title}</h2>
                <p className="mt-1 font-mono text-sm font-bold text-[#0E4D45]">${p.price}</p>
                <button
                  type="button"
                  onClick={() => toggleFavorite(p.id)}
                  className={
                    isFav
                      ? 'mt-4 rounded-full bg-[#0E4D45] px-4 py-1.5 text-xs font-semibold text-white'
                      : 'mt-4 rounded-full border px-4 py-1.5 text-xs font-semibold'
                  }
                >
                  {isFav ? '★ Tersimpan di Favorit' : '☆ Simpan Favorit'}
                </button>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
` + "```",
					Questions: []quizSeed{
						{
							QuestionText: "Kapan fungsi cleanup `return () => controller.abort()` di dalam `useEffect(..., [category])` dijalankan oleh React?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Sebelum effect dijalankan ulang saat `category` berubah, dan ketika komponen di-unmount dari halaman"},
								{Key: "b", Text: "Hanya saat pengguna menutup browser"},
								{Key: "c", Text: "Sebelum komponen pertama kali dirender"},
								{Key: "d", Text: "Tidak pernah dijalankan jika tidak ada error"},
							},
							CorrectKey:  "a",
							Explanation: "Cleanup membatalkan request kategori lama bila pengguna cepat berpindah kategori, sehingga mencegah race condition dan kebocoran memori.",
						},
						{
							QuestionText: "Apa yang terjadi jika Anda menulis `useEffect(() => { fetch(...).then(setData); })` TANPA dependency array?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Fetch hanya berjalan sekali saja"},
								{Key: "b", Text: "Terjadi infinite loop: fetch selesai → setData memicu render ulang → effect berjalan lagi tanpa henti"},
								{Key: "c", Text: "React otomatis menyisipkan `[]`"},
								{Key: "d", Text: "Data otomatis disimpan di session"},
							},
							CorrectKey:  "b",
							Explanation: "Tanpa dependency array, effect selalu berjalan setiap kali komponen selesai render sehingga setData memicu siklus tak berujung.",
						},
						{
							QuestionText: "Jika sebuah `useEffect` membaca state `category` untuk membentuk URL API, apa yang wajib dimasukkan ke dalam dependency array?",
							Options: []models.QuizOption{
								{Key: "a", Text: "[category]"},
								{Key: "b", Text: "[]"},
								{Key: "c", Text: "[document]"},
								{Key: "d", Text: "[true]"},
							},
							CorrectKey:  "a",
							Explanation: "Semua nilai reaktif (props/state) yang digunakan di dalam effect harus dicantumkan di dependency array agar effect berjalan ulang saat nilainya berubah.",
						},
					},
				},
				{
					Slug:             "p13-ekstensi-custom-hook",
					Title:            "Ekstensi: Membuat Custom Hook `useFetch` & `useLocalStorage`",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Buat 2 file Custom Hook (src/hooks/useFetch.js dan src/hooks/useLocalStorage.js) lalu gunakan keduanya pada halaman React Anda. Tempelkan tautan GitHub commit atau ringkasan kode hook Anda.",
					MinQuizScore:     100,
					EstimatedMinutes: 35,
					ContentMD: `**Custom Hook** adalah fungsi JavaScript biasa yang namanya diawali ` + "`use`" + ` dan memanggil hook React lain di dalamnya agar logika status bisa dipakai ulang di banyak halaman tanpa duplikasi.

## Langkah 1 - Custom Hook ` + "`useFetch`" + `

` + "```js:src/hooks/useFetch.js" + `
import { useEffect, useState } from 'react';

export function useFetch(url) {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);

    fetch(url, { signal: controller.signal })
      .then((res) => {
        if (!res.ok) throw new Error(` + "`HTTP ${res.status}`" + `);
        return res.json();
      })
      .then(setData)
      .catch((err) => {
        if (err.name !== 'AbortError') setError(err.message);
      })
      .finally(() => setLoading(false));

    return () => controller.abort();
  }, [url]);

  return { data, loading, error };
}
` + "```" + `

## Langkah 2 - Custom Hook ` + "`useLocalStorage`" + `

` + "```js:src/hooks/useLocalStorage.js" + `
import { useEffect, useState } from 'react';

export function useLocalStorage(key, initialValue) {
  const [value, setValue] = useState(() => {
    try {
      const saved = localStorage.getItem(key);
      return saved ? JSON.parse(saved) : initialValue;
    } catch {
      return initialValue;
    }
  });

  useEffect(() => {
    localStorage.setItem(key, JSON.stringify(value));
  }, [key, value]);

  return [value, setValue];
}
` + "```",
				},
			},
		},
		{
			MeetingNumber: 14,
			Title:         "Navigasi Multi-Halaman & Deployment Online",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p14-routing-deployment",
					Title:            "Client-Side Routing (React Router), Production Build & Deploy Vercel/Netlify",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 50,
					ContentMD: `Aplikasi web lengkap selalu memiliki lebih dari satu halaman (Beranda, Katalog, Detail Item, Tentang, dan Halaman 404). Setelah selesai dibangun, aplikasi harus **dipublikasikan ke internet** agar bisa dibuka dari laptop penguji maupun smartphone.

## Langkah 1 - Instalasi & Konfigurasi React Router

Pasang pustaka ` + "`react-router-dom`" + ` pada proyek React + Vite Anda:

` + "```bash:terminal" + `
npm install react-router-dom
` + "```" + `

Susun rute statis, rute dinamis (` + "`/produk/:id`" + `), dan rute fallback ` + "`*`" + ` (404 Not Found):

` + "```jsx:src/App.jsx" + `
import { BrowserRouter, Link, Route, Routes, useParams } from 'react-router-dom';

function HomePage() {
  return <h1 className="text-2xl font-bold">Beranda Portal</h1>;
}

function ProductDetailPage() {
  const { id } = useParams();
  return (
    <div>
      <h1 className="text-xl font-bold">Detail Produk #{id}</h1>
      <Link to="/" className="mt-3 inline-block text-sm font-semibold text-[#0E4D45] underline">
        ← Kembali ke Beranda
      </Link>
    </div>
  );
}

function NotFoundPage() {
  return <h1 className="text-xl font-bold text-red-700">404 — Halaman Tidak Ditemukan</h1>;
}

export default function App() {
  return (
    <BrowserRouter>
      <nav className="flex gap-4 bg-[#0E4D45] px-6 py-4 text-sm text-white">
        <Link to="/">Beranda</Link>
        <Link to="/produk/1">Contoh Detail #1</Link>
      </nav>
      <main className="mx-auto max-w-4xl p-6">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/produk/:id" element={<ProductDetailPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </main>
    </BrowserRouter>
  );
}
` + "```" + `

## Langkah 2 - Menangani 404 Saat Refresh Halaman SPA di Produksi

Saat pengguna menekan Refresh di alamat ` + "`https://proyek-anda.vercel.app/produk/1`" + `, server statis akan mencari file fisik ` + "`/produk/1`" + ` dan gagal (404) bila tidak diberi aturan *rewrite* ke ` + "`index.html`" + `. Tambahkan salah satu berkas konfigurasi berikut di root proyek Anda:

` + "```json:vercel.json" + `
{
  "rewrites": [{ "source": "/(.*)", "destination": "/index.html" }]
}
` + "```" + `

` + "```text:public/_redirects (untuk Netlify)" + `
/*  /index.html  200
` + "```" + `

## Langkah 3 - Uji Build Lokal & Deploy Gratis ke Vercel

1. Pastikan build produksi lokal bersih tanpa error:

` + "```bash:terminal" + `
npm run build
npm run preview
` + "```" + `

2. Push seluruh perubahan terbaru (termasuk ` + "`vercel.json`" + `) ke GitHub.
3. Login ke [vercel.com](https://vercel.com) menggunakan akun GitHub → klik **Add New Project** → pilih repositori proyek Anda → biarkan preset **Vite** (` + "`Build Command: npm run build`" + `, ` + "`Output Directory: dist`" + `) → klik **Deploy**.
4. Dalam ±30 detik Anda akan memperoleh URL HTTPS aktif (` + "`https://nama-proyek.vercel.app`" + `). Buka URL tersebut langsung dari smartphone Anda dan coba refresh pada halaman ` + "`/produk/1`" + `!`,
					Questions: []quizSeed{
						{
							QuestionText: "Mengapa pada aplikasi React Router kita menggunakan `<Link to=\"/produk/1\">` bukan tag HTML biasa `<a href=\"/produk/1\">`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Agar perpindahan halaman ditangani di sisi client tanpa me-reload seluruh halaman dan tanpa menghapus state aplikasi"},
								{Key: "b", Text: "Karena tag `<a>` tidak berfungsi di Chrome"},
								{Key: "c", Text: "Karena `<Link>` otomatis menerjemahkan bahasa"},
								{Key: "d", Text: "Agar URL berubah menjadi HTTP biasa"},
							},
							CorrectKey:  "a",
							Explanation: "Komponen <Link> mencegah full page reload browser dan memperbarui URL serta komponen halaman secara instan via History API.",
						},
						{
							QuestionText: "Hook React Router manakah yang digunakan di dalam `ProductDetailPage` untuk membaca angka `1` dari rute `/produk/:id`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "useParams()"},
								{Key: "b", Text: "useEffect()"},
								{Key: "c", Text: "useMemo()"},
								{Key: "d", Text: "useRef()"},
							},
							CorrectKey:  "a",
							Explanation: "useParams() mengembalikan objek berisi pasangan key-value dari segmen parameter dinamis pada rute aktif.",
						},
						{
							QuestionText: "Apa tujuan menambahkan aturan rewrite ke `/index.html` di `vercel.json` atau `public/_redirects`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Mencegah error 404 ketika pengguna membuka atau me-refresh langsung sub-rute SPA seperti `/produk/1`"},
								{Key: "b", Text: "Menghapus folder `dist/` setelah build"},
								{Key: "c", Text: "Mengaktifkan database PostgreSQL otomatis"},
								{Key: "d", Text: "Mengubah port server menjadi 3000"},
							},
							CorrectKey:  "a",
							Explanation: "Server statis meneruskan semua path ke index.html agar React Router di browser dapat menentukan komponen halaman yang cocok.",
						},
					},
				},
			},
		},
		{
			MeetingNumber: 15,
			Title:         "Audit Kualitas (Lighthouse) & Finalisasi Proyek",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p15-audit-lighthouse-gladi-resik",
					Title:            "Audit Chrome Lighthouse, Dokumentasi README & Checklist Pra-UAS",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Jalankan audit Chrome Lighthouse pada URL live proyek Anda (mode Incognito), lalu tuliskan URL Live Demo, skor Performance & Accessibility yang diperoleh, serta 2 perbaikan yang telah Anda lakukan.",
					MinQuizScore:     100,
					EstimatedMinutes: 45,
					ContentMD: `Sebelum maju ke sesi presentasi dan demo UAS di Pertemuan 16, pastikan proyek akhir tim Anda lulus standar kualitas profesional melalui **Audit Chrome Lighthouse** dan kelengkapan dokumentasi GitHub.

## Langkah 1 - Menjalankan Audit Chrome Lighthouse Secara Akurat

1. Buka URL produksi proyek Anda (` + "`https://...vercel.app`" + ` atau Netlify) di **jendela Incognito** (agar ekstensi browser tidak menurunkan skor).
2. Buka DevTools (` + "`F12`" + `) → pindah ke tab **Lighthouse**.
3. Pilih mode **Navigation**, perangkat **Mobile**, dan centang 4 kategori: **Performance**, **Accessibility**, **Best Practices**, **SEO**.
4. Klik **Analyze page load** dan tunggu laporan skor (0–100) muncul.

## Langkah 2 - Daftar Perbaikan Cepat Paling Berdampak

- **Performance**: Ubah gambar berukuran > 500 KB ke format **WebP**, tambahkan atribut ` + "`loading=\"lazy\"`" + ` pada gambar di bawah layar, dan cantumkan ` + "`width`" + `/` + "`height`" + ` agar layout tidak meloncat (*CLS*).
- **Accessibility**: Pastikan setiap gambar punya ` + "`alt`" + `, setiap tombol ikon punya ` + "`aria-label`" + `, dan kontras warna teks minimal **4.5:1**.
- **Best Practices**: Pastikan **0 error merah** di tab Console, tidak ada *mixed content* HTTP di halaman HTTPS, dan hapus seluruh sisa ` + "`console.log`" + ` debugging.
- **SEO**: Tambahkan ` + "`<title>`" + ` yang deskriptif dan ` + "`<meta name=\"description\" content=\"...\">`" + ` di ` + "`index.html`" + `.

## Langkah 3 - Template Standar ` + "`README.md`" + ` Portofolio GitHub

Pastikan repositori GitHub proyek akhir Anda memiliki ` + "`README.md`" + ` yang informatif seperti kerangka berikut:

` + "```markdown:README.md" + `
# Nama Proyek Web Anda

Deskripsi singkat 2–3 kalimat mengenai permasalahan bisnis/kampus yang diselesaikan.

## Tautan Live Demo
- URL Aplikasi: https://proyek-anda.vercel.app

## Fitur Utama
- Pencarian dan filter data real-time dari REST API
- Manajemen formulir tervalidasi & penyimpanan lokal
- Tampilan responsif Mobile & Desktop

## Teknologi yang Digunakan
- React + Vite + Tailwind CSS + React Router

## Anggota Tim & Pembagian Tugas
1. Nama (NIM) — Arsitektur komponen & integrasi API
2. Nama (NIM) — Desain UI responsif & formulir
3. Nama (NIM) — Routing, pengujian & deployment

## Cara Menjalankan Secara Lokal
npm install
npm run dev
` + "```" + `

## Langkah 4 - Submit Proyek ke Menu Showcase Portal Ini

Buka menu **Showcase → Kirim Proyek Baru** di bilah navigasi atas portal ini, unggah screenshot terbaik tampilan aplikasi Anda, masukkan URL Live Demo & URL GitHub, dan pastikan proyek tampil rapi di Galeri Showcase kelas Anda.`,
				},
			},
		},
		{
			MeetingNumber: 16,
			Title:         "UJIAN AKHIR SEMESTER (UAS)",
			ChapterType:   models.ChapterUAS,
			Lessons: []lessonSeed{
				{
					Slug:             "p16-presentasi-demo-uas",
					Title:            "Panduan Presentasi, Live Demo Online & Uji Lisan Individual UAS",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Konfirmasikan bahwa proyek akhir Anda sudah masuk di menu Showcase. Tuliskan Judul Proyek Final, Nama Anggota Tim, serta URL Live Demo & GitHub yang akan didemokan saat UAS.",
					MinQuizScore:     100,
					EstimatedMinutes: 45,
					ContentMD: `**Ujian Akhir Semester (Bobot 25% dari Nilai Akhir — Nilai Individual)** dilaksanakan dalam bentuk **Presentasi Kelompok, Live Demo URL Produksi, dan Tanya Jawab Teknis Individual**.

## Langkah 1 - Susunan Presentasi & Demo (10–15 Menit per Kelompok)

1. **Pembukaan & Latar Belakang (2 Menit)**: Masalah nyata yang diselesaikan, profil pengguna, dan ruang lingkup fitur.
2. **Live Demo dari URL Online (5 Menit)**:
   - Demo **wajib dari URL publik** (Vercel / Netlify / GitHub Pages), bukan hanya ` + "`localhost`" + `.
   - Tunjukkan alur lengkap: navigasi halaman, pencarian/filter, pengisian form + validasi error, pemuatan data API (*loading/error state*), dan uji responsivitas di layar smartphone.
3. **Bedah Singkat Kode & GitHub (3 Menit)**: Tunjukkan struktur folder, salah satu komponen kunci / hook, dan grafik riwayat commit anggota tim di GitHub.
4. **Tanya Jawab Teknis Individual (5 Menit)**: Dosen menunjuk langsung tiap anggota secara acak untuk menjelaskan kode yang ditulisnya.

## Langkah 2 - Rubrik Penilaian Individual UAS (25%)

- **Presentasi & Live Demo (35%)**: Alur jelas, demo lancar di desktop & mobile, seluruh tautan dan fitur aktif.
- **Penguasaan Kode & Konsep (45%)**: Mampu menjelaskan alur data (` + "`props`" + `, ` + "`state`" + `, ` + "`useEffect`" + `, ` + "`fetch`" + `, CSS responsif) dan menunjukkan baris kodenya secara mandiri.
- **Kontribusi Individual dalam Tim (20%)**: Terbukti dari riwayat commit GitHub dan penguasaan modul yang menjadi tanggung jawabnya.

## Langkah 3 - Contoh Pertanyaan Uji Lisan untuk Latihan

- *"Di baris mana validasi formulir ini berjalan, dan apa yang terjadi jika input dikosongkan?"*
- *"Bagaimana cara aplikasi menangani situasi jika API sedang lambat atau gagal diakses?"*
- *"Mengapa Anda memakai ` + "`useEffect`" + ` dengan dependency array ini—apa dampaknya jika array-nya dihapus?"*
- *"Tunjukkan bagian kode mana yang Anda tulis sendiri pada riwayat commit GitHub!"*`,
				},
			},
		},
	}
}
