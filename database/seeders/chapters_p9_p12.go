package seeders

import "app/models"

func chaptersP9ToP12() []chapterSeed {
	return []chapterSeed{
		{
			MeetingNumber: 9,
			Title:         "JavaScript Asinkron & Konsumsi REST API",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p9-async-await-fetch",
					Title:            "Event Loop, Promise, Async/Await & Fetch Data JSON dari REST API",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `Sampai Pertemuan 7, semua data kita masih berasal dari array statis atau ` + "`localStorage`" + ` di browser sendiri. Di aplikasi dunia nyata, data hidup di **server backend** dan diakses melalui **REST API** dalam format **JSON**.

## Langkah 1 - Mengapa Harus Asinkron?

JavaScript di browser berjalan pada **satu utas utama (*single-threaded*)**. Jika permintaan jaringan ke server (yang bisa memakan waktu 200ms–2 detik) dijalankan secara sinkron (memblokir), maka seluruh tab browser akan **membeku**—pengguna tidak bisa menggulir halaman maupun mengklik tombol apa pun.

Solusinya adalah **Asynchronous JavaScript**:
- Browser menyerahkan pekerjaan jaringan (` + "`fetch`" + `) ke *Web APIs* di latar belakang.
- Fungsi ` + "`fetch()`" + ` langsung mengembalikan sebuah **Promise** yang memiliki 3 status:
  1. ` + "`pending`" + ` — sedang menunggu jawaban server.
  2. ` + "`fulfilled`" + ` — permintaan berhasil dan data tersedia.
  3. ` + "`rejected`" + ` — terjadi kegagalan jaringan (misal offline atau DNS gagal).
- Dengan ` + "`async / await`" + `, kita dapat menulis kode asinkron yang terbaca rapi dari atas ke bawah seperti kode sinkron, lengkap dengan blok ` + "`try ... catch ... finally`" + `.

## Langkah 2 - Jebakan Klasik ` + "`fetch()`" + ` yang Sering Dilewatkan

**Wajib diingat:** ` + "`fetch()`" + ` **tidak** otomatis masuk ke blok ` + "`catch`" + ` ketika server membalas status ` + "`404 Not Found`" + ` atau ` + "`500 Internal Server Error`" + `! Ia hanya melempar error jika jaringan terputus. Karena itu, **selalu periksa ` + "`if (!response.ok)`" + `** secara eksplisit sebelum memanggil ` + "`response.json()`" + `.

## Langkah 3 - Praktik Lengkap: Katalog Produk Live dari DummyJSON REST API

Buat folder ` + "`pertemuan-09`" + ` dengan dua berkas berikut (` + "`index.html`" + ` dan ` + "`app.js`" + `) untuk mengambil dan mencari produk nyata secara langsung dari REST API publik:

` + "```html:pertemuan-09/index.html" + `
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Katalog Live REST API — Pertemuan 9</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="min-h-screen bg-[#F5F6F1] text-[#112420] p-6">
  <main class="mx-auto max-w-5xl">
    <div class="flex flex-col gap-4 rounded-3xl bg-[#0E4D45] p-7 text-white sm:flex-row sm:items-end sm:justify-between">
      <div>
        <p class="text-xs text-white/75">Pertemuan 9 · Fetch API &amp; Async/Await</p>
        <h1 class="mt-1 text-2xl font-bold">Katalog Produk Live (DummyJSON)</h1>
      </div>
      <form id="search-form" class="flex gap-2">
        <input
          id="search-input"
          type="text"
          placeholder="Cari produk (mis. phone, laptop)..."
          class="rounded-full bg-white px-4 py-2 text-xs text-[#112420] focus:outline-none"
        />
        <button type="submit" class="rounded-full bg-[#F6D87A] px-4 py-2 text-xs font-bold text-[#3B2E06]">
          Cari
        </button>
      </form>
    </div>

    <div id="status-box" class="mt-5 hidden rounded-2xl border border-[#E7ECE9] bg-white p-5 text-center text-sm"></div>
    <section id="product-grid" class="mt-5 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3"></section>
  </main>

  <script src="app.js"></script>
</body>
</html>
` + "```" + `

` + "```javascript:pertemuan-09/app.js" + `
const gridEl = document.querySelector('#product-grid');
const statusEl = document.querySelector('#status-box');
const searchForm = document.querySelector('#search-form');
const searchInput = document.querySelector('#search-input');

function setStatus(pesan, isError = false) {
  if (!pesan) {
    statusEl.classList.add('hidden');
    return;
  }
  statusEl.textContent = pesan;
  statusEl.className = isError
    ? 'mt-5 rounded-2xl border border-red-200 bg-red-50 p-5 text-center text-sm font-medium text-red-700'
    : 'mt-5 rounded-2xl border border-[#E7ECE9] bg-white p-5 text-center text-sm text-slate-600';
}

function renderProducts(products) {
  gridEl.innerHTML = '';
  if (products.length === 0) {
    setStatus('Tidak ada produk yang cocok dengan kata kunci tersebut.');
    return;
  }
  setStatus('');

  products.forEach((p) => {
    const card = document.createElement('article');
    card.className = 'flex flex-col overflow-hidden rounded-2xl border border-[#E7ECE9] bg-white shadow-sm';

    const img = document.createElement('img');
    img.src = p.thumbnail;
    img.alt = p.title;
    img.loading = 'lazy';
    img.className = 'h-44 w-full bg-[#FAFBF9] object-contain p-3';

    const body = document.createElement('div');
    body.className = 'flex flex-1 flex-col p-5';

    const cat = document.createElement('span');
    cat.className = 'self-start rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-[11px] font-semibold text-[#0E4D45]';
    cat.textContent = p.category;

    const title = document.createElement('h2');
    title.className = 'mt-2 text-base font-semibold text-[#112420]';
    title.textContent = p.title;

    const desc = document.createElement('p');
    desc.className = 'mt-1 line-clamp-2 text-xs text-slate-500';
    desc.textContent = p.description;

    const footer = document.createElement('div');
    footer.className = 'mt-auto flex items-center justify-between border-t border-slate-100 pt-3 text-sm';

    const price = document.createElement('span');
    price.className = 'font-mono font-bold text-[#0E4D45]';
    price.textContent = '$' + p.price;

    const rating = document.createElement('span');
    rating.className = 'text-xs font-semibold text-amber-700';
    rating.textContent = '★ ' + p.rating;

    footer.append(price, rating);
    body.append(cat, title, desc, footer);
    card.append(img, body);
    gridEl.appendChild(card);
  });
}

async function muatProduk(query = '') {
  setStatus('Memuat data produk dari REST API...');
  gridEl.innerHTML = '';

  const endpoint = query
    ? ` + "`https://dummyjson.com/products/search?q=${encodeURIComponent(query)}&limit=9`" + `
    : 'https://dummyjson.com/products?limit=9';

  try {
    const response = await fetch(endpoint);
    if (!response.ok) {
      throw new Error(` + "`Server mengembalikan status HTTP ${response.status}`" + `);
    }
    const data = await response.json();
    renderProducts(data.products);
  } catch (err) {
    setStatus('Gagal memuat katalog: ' + err.message, true);
  }
}

searchForm.addEventListener('submit', (e) => {
  e.preventDefault();
  muatProduk(searchInput.value.trim());
});

muatProduk();
` + "```" + `

## Langkah 4 - Inspeksi Request API di DevTools

1. Buka tab **Network** → klik filter **Fetch/XHR**.
2. Ketik ` + "`laptop`" + ` di kotak pencarian lalu tekan Enter.
3. Klik request ` + "`search?q=laptop&limit=9`" + ` dan buka tab **Preview** untuk melihat struktur JSON aslinya.`,
					Questions: []quizSeed{
						{
							QuestionText: "Mengapa kita wajib memeriksa `if (!response.ok)` setelah `const response = await fetch(url)`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Karena fetch() tidak melempar error ke blok catch untuk status HTTP 404 atau 500; ia hanya reject jika jaringan terputus"},
								{Key: "b", Text: "Karena tanpa itu JSON berubah menjadi XML"},
								{Key: "c", Text: "Agar browser mematikan tab Network"},
								{Key: "d", Text: "Karena await tidak bekerja pada GET"},
							},
							CorrectKey:  "a",
							Explanation: "fetch() menganggap setiap respon HTTP yang diterima (termasuk 404/500) sebagai Promise terpenuhi dengan properti response.ok bernilai false.",
						},
						{
							QuestionText: "Apa fungsi `encodeURIComponent(query)` saat menyisipkan kata kunci pencarian ke dalam URL endpoint?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Mengenkripsi kata kunci dengan bcrypt"},
								{Key: "b", Text: "Mengamankan karakter khusus seperti spasi, &, dan ? agar struktur query string URL tidak rusak"},
								{Key: "c", Text: "Mengubah teks menjadi huruf kapital semua"},
								{Key: "d", Text: "Menghapus angka dari pencarian"},
							},
							CorrectKey:  "b",
							Explanation: "encodeURIComponent mengubah karakter spesial (seperti spasi menjadi %20 atau & menjadi %26) agar parameter URL tetap valid.",
						},
						{
							QuestionText: "Apa 3 status siklus hidup sebuah objek `Promise` di JavaScript?",
							Options: []models.QuizOption{
								{Key: "a", Text: "start, pause, stop"},
								{Key: "b", Text: "pending, fulfilled, rejected"},
								{Key: "c", Text: "open, read, close"},
								{Key: "d", Text: "create, update, delete"},
							},
							CorrectKey:  "b",
							Explanation: "Promise dimulai dalam status pending lalu menetap (settled) menjadi fulfilled (berhasil) atau rejected (gagal).",
						},
					},
				},
			},
		},
		{
			MeetingNumber: 10,
			Title:         "Pola Aplikasi Berbasis API & UX State",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p10-crud-api-ux-state",
					Title:            "Operasi POST/PUT/DELETE, Service Layer & 4 Kondisi Wajib UX State",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `Aplikasi web kelas industri tidak hanya menampilkan daftar saat semuanya berjalan normal—ia dirancang rapi menghadapi **jaringan lambat, data kosong, dan kegagalan server**.

## Langkah 1 - Empat Kondisi Wajib UI Berbasis Data

Setiap tampilan yang mengambil data dari API wajib menangani keempat kondisi berikut:
1. **Loading State**: Tampilkan *skeleton* atau spinner dan nonaktifkan tombol submit agar pengguna tidak mengklik 5 kali berturut-turut (*double submit*).
2. **Success State**: Tampilkan data terformat rapi dan notifikasi umpan balik singkat.
3. **Empty State**: Ketika array hasil ` + "`[]`" + ` kosong, tampilkan pesan ramah + ajakan aksi (jangan biarkan layar putih kosong membingungkan pengguna).
4. **Error State**: Tampilkan pesan kesalahan yang mudah dipahami manusia beserta tombol **Coba Lagi**.

## Langkah 2 - Memisahkan Panggilan API ke Service Layer (` + "`api.js`" + `)

Jangan mencampur URL endpoint dan konfigurasi header di dalam handler DOM. Bungkus dalam modul layanan tersendiri agar mudah diuji dan diubah bila alamat backend berpindah:

` + "```javascript:pertemuan-10/api.js" + `
const BASE_URL = 'https://dummyjson.com';

async function request(path, options = {}) {
  const response = await fetch(BASE_URL + path, {
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers || {}),
    },
    ...options,
  });

  if (!response.ok) {
    throw new Error(` + "`Request gagal (HTTP ${response.status})`" + `);
  }
  return response.json();
}

export function listProducts(limit = 6) {
  return request(` + "`/products?limit=${limit}`" + `);
}

export function createProduct(payload) {
  return request('/products/add', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function deleteProduct(id) {
  return request(` + "`/products/${id}`" + `, {
    method: 'DELETE',
  });
}
` + "```" + `

## Langkah 3 - Memakai Service Layer + Disable Tombol Saat Submit

` + "```javascript:pertemuan-10/main.js" + `
import { createProduct, listProducts } from './api.js';

async function handleTambahProduk(event) {
  event.preventDefault();
  const btn = event.target.querySelector('button[type="submit"]');
  btn.disabled = true;
  btn.textContent = 'Menyimpan...';

  try {
    const baru = await createProduct({
      title: 'Mouse Wireless Ergonomis',
      price: 185000,
      category: 'accessories',
    });
    alert(` + "`Berhasil ditambahkan! ID dari server: ${baru.id}`" + `);
  } catch (err) {
    alert('Gagal menyimpan: ' + err.message);
  } finally {
    btn.disabled = false;
    btn.textContent = 'Simpan Produk';
  }
}
` + "```" + `

Perhatikan blok **` + "`finally`" + `**: di sinilah tempat paling aman untuk mengembalikan tombol ke keadaan aktif, baik request berhasil maupun gagal!`,
					Questions: []quizSeed{
						{
							QuestionText: "Header HTTP apa yang wajib dikirim pada request `POST` dengan `body: JSON.stringify(payload)` agar server mengenali isinya sebagai JSON?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Content-Type: application/json"},
								{Key: "b", Text: "Accept-Encoding: gzip"},
								{Key: "c", Text: "Content-Type: text/css"},
								{Key: "d", Text: "Cache-Control: max-age=3600"},
							},
							CorrectKey:  "a",
							Explanation: "Server membaca header Content-Type: application/json untuk memicu parser body JSON.",
						},
						{
							QuestionText: "Mengapa pengembalian status tombol (`btn.disabled = false`) sebaiknya diletakkan di dalam blok `finally`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Karena blok finally selalu dijalankan baik ketika request sukses maupun saat terjadi error"},
								{Key: "b", Text: "Karena blok finally hanya berjalan jika terjadi error"},
								{Key: "c", Text: "Agar tombol menghilang permanen"},
								{Key: "d", Text: "Untuk mempercepat respon server"},
							},
							CorrectKey:  "a",
							Explanation: "Menaruh pemulihan state loading di finally menjamin tombol tidak pernah terjebak terkunci (stuck disabled) jika jaringan error.",
						},
						{
							QuestionText: "Apa manfaat utama memisahkan semua fungsi `fetch` ke dalam file layanan tersendiri seperti `api.js`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Menghilangkan kebutuhan koneksi internet"},
								{Key: "b", Text: "Base URL, header, dan penanganan error terpusat di satu tempat sehingga mudah dirawat jika backend berubah"},
								{Key: "c", Text: "Otomatis menambahkan animasi CSS"},
								{Key: "d", Text: "Mengubah metode GET menjadi POST"},
							},
							CorrectKey:  "b",
							Explanation: "Service layer memisahkan urusan komunikasi jaringan dari kode antarmuka (separation of concerns).",
						},
					},
				},
				{
					Slug:             "p10-ekstensi-debounce-service",
					Title:            "Ekstensi: Debounce Pencarian & Pembatalan Request dengan AbortController",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Terapkan fungsi debounce (400ms) dan AbortController pada input pencarian API Pertemuan 10 Anda. Uji di tab Network DevTools bahwa mengetik cepat 1 kata hanya mengirim 1 request, lalu tuliskan hasil pengamatan atau tautan GitHub Anda.",
					MinQuizScore:     100,
					EstimatedMinutes: 35,
					ContentMD: `Jika Anda langsung memanggil ` + "`fetch()`" + ` di setiap ketikan huruf pada event ` + "`input`" + `, mengetik kata ` + "`laptop`" + ` akan menembak **6 request beruntun** ke server dan bisa memicu *race condition* (respon lama datang lebih lambat lalu menimpa hasil terbaru).

## Solusi Profesional: Debounce + AbortController

` + "```javascript:pertemuan-10/search-pro.js" + `
let debounceTimer = null;
let activeController = null;

function cariDenganDebounce(keyword) {
  clearTimeout(debounceTimer);

  debounceTimer = setTimeout(async () => {
    if (activeController) {
      activeController.abort(); // Batalkan request sebelumnya yang belum selesai
    }
    activeController = new AbortController();

    try {
      const res = await fetch(
        ` + "`https://dummyjson.com/products/search?q=${encodeURIComponent(keyword)}`" + `,
        { signal: activeController.signal },
      );
      const data = await res.json();
      console.log('Hasil terbaru:', data.products.length);
    } catch (err) {
      if (err.name !== 'AbortError') {
        console.error(err);
      }
    }
  }, 400);
}
` + "```",
				},
			},
		},
		{
			MeetingNumber: 11,
			Title:         "Arsitektur Komponen Modern (React + Vite)",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p11-react-vite-props",
					Title:            "Setup Proyek React + Vite, Aturan JSX, Komponen & Props",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 50,
					ContentMD: `Pada aplikasi yang makin besar, memanipulasi DOM manual dengan puluhan ` + "`document.createElement`" + ` cepat menjadi rumit dan rawan bug sinkronisasi. **React** mengubah cara berpikir kita menjadi **deklaratif**: Anda cukup mendeskripsikan seperti apa tampilan UI berdasarkan data (` + "`UI = f(data)`" + `), dan React yang mengurus pembaruan DOM secara optimal.

## Langkah 1 - Inisialisasi Proyek Ringan dengan Vite

Pastikan **Node.js LTS** (` + "`node -v`" + `) sudah terpasang, lalu buat proyek React menggunakan **Vite** (sangat ringan, berjalan mulus bahkan di laptop RAM 4 GB):

` + "```bash:terminal" + `
npm create vite@latest katalog-react -- --template react
cd katalog-react
npm install
npm run dev
` + "```" + `

### Bedah Struktur Folder Penting
- ` + "`index.html`" + ` — Satu-satunya file HTML dengan ` + "`<div id=\"root\"></div>`" + `.
- ` + "`src/main.jsx`" + ` — Titik masuk yang menempelkan komponen ` + "`<App />`" + ` ke ` + "`#root`" + `.
- ` + "`src/App.jsx`" + ` — Komponen akar aplikasi Anda.
- ` + "`src/components/`" + ` — Folder tempat Anda menyimpan komponen UI yang dapat dipakai ulang.

## Langkah 2 - Empat Aturan Emas Sintaks JSX

1. **Satu Elemen Pembungkus**: Setiap komponen mengembalikan 1 root element (atau gunakan Fragment ` + "`<> ... </>`" + `).
2. **Atribut CamelCase**: Gunakan ` + "`className`" + ` (bukan ` + "`class`" + `) dan ` + "`htmlFor`" + ` (bukan ` + "`for`" + `).
3. **Semua Tag Harus Ditutup**: Termasuk tag tunggal seperti ` + "`<img />`" + ` dan ` + "`<input />`" + `.
4. **Ekspresi JavaScript di Dalam ` + "`{ ... }`" + `**: Gunakan kurung kurawal untuk menyisipkan variabel, perhitungan, atau ` + "`.map()`" + `.

## Langkah 3 - Praktik Lengkap: Membangun Komponen Reusable & Props

Buat berkas komponen kartu produk terpisah lalu panggil berulang kali di ` + "`App.jsx`" + `:

` + "```jsx:src/components/ProductCard.jsx" + `
export function ProductCard({ title, category, price, inStock }) {
  return (
    <article className="flex flex-col rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
      <div className="flex items-center justify-between gap-2">
        <span className="rounded-full bg-teal-50 px-3 py-0.5 text-xs font-semibold text-teal-900">
          {category}
        </span>
        <span
          className={
            inStock
              ? 'text-xs font-semibold text-emerald-700'
              : 'text-xs font-semibold text-red-600'
          }
        >
          {inStock ? 'Tersedia' : 'Habis'}
        </span>
      </div>

      <h3 className="mt-3 text-base font-semibold text-slate-900">{title}</h3>
      <p className="mt-2 font-mono text-sm font-bold text-teal-900">
        Rp{price.toLocaleString('id-ID')}
      </p>
    </article>
  );
}
` + "```" + `

` + "```jsx:src/App.jsx" + `
import { ProductCard } from './components/ProductCard';

const PRODUCTS = [
  { id: 1, title: 'Kopi Arabika Toraja', category: 'Kopi', price: 65000, inStock: true },
  { id: 2, title: 'Pouch Tenun Sengkang', category: 'Kriya', price: 55000, inStock: true },
  { id: 3, title: 'Sirup Markisa Malino', category: 'Minuman', price: 42000, inStock: false },
];

export default function App() {
  return (
    <main className="mx-auto max-w-4xl p-6">
      <h1 className="text-2xl font-bold">Katalog Komponen React</h1>
      <section className="mt-5 grid grid-cols-1 gap-4 md:grid-cols-3">
        {PRODUCTS.map((item) => (
          <ProductCard
            key={item.id}
            title={item.title}
            category={item.category}
            price={item.price}
            inStock={item.inStock}
          />
        ))}
      </section>
    </main>
  );
}
` + "```",
					Questions: []quizSeed{
						{
							QuestionText: "Bagaimana aturan aliran data `props` di dalam React?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Satu arah (top-down) dari komponen induk ke komponen anak dan bersifat read-only"},
								{Key: "b", Text: "Komponen anak bebas mengubah langsung nilai props yang dikirim induk"},
								{Key: "c", Text: "Props hanya boleh bertipe string"},
								{Key: "d", Text: "Props otomatis tersimpan ke localStorage"},
							},
							CorrectKey:  "a",
							Explanation: "React memakai one-way data flow; props dibaca saja oleh komponen anak agar aliran data tetap mudah dilacak.",
						},
						{
							QuestionText: "Mengapa di dalam JSX kita menulis `className` dan `htmlFor` alih-alih `class` dan `for`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Karena `class` dan `for` merupakan reserved keyword di JavaScript"},
								{Key: "b", Text: "Karena Vite tidak membaca file CSS"},
								{Key: "c", Text: "Karena HTML5 sudah menghapus atribut class"},
								{Key: "d", Text: "Untuk memperkecil ukuran font"},
							},
							CorrectKey:  "a",
							Explanation: "JSX ditranspilasi menjadi panggilan fungsi JavaScript sehingga menghindari konflik dengan keyword bahasa JavaScript.",
						},
						{
							QuestionText: "Apa syarat nama fungsi komponen React agar JSX mengenalnya sebagai komponen buatan Anda (bukan tag HTML biasa)?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Harus diawali huruf kapital (PascalCase, misal ProductCard)"},
								{Key: "b", Text: "Harus diawali tanda garis bawah (_)"},
								{Key: "c", Text: "Harus huruf kecil semua"},
								{Key: "d", Text: "Harus mengandung angka di belakangnya"},
							},
							CorrectKey:  "a",
							Explanation: "React membedakan tag HTML bawaan (huruf kecil seperti <div>) dengan komponen kustom melalui huruf kapital awal (PascalCase).",
						},
					},
				},
				{
					Slug:             "p11-ekstensi-komposisi-children",
					Title:            "Ekstensi: Pola Komposisi Komponen dengan Prop `children`",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Buat komponen pembungkus PageLayout({ title, children }) dan EmptyState({ title, children }) di proyek React + Vite Anda, lalu tempelkan ringkasan pemakaiannya atau tautan commit GitHub Anda.",
					MinQuizScore:     100,
					EstimatedMinutes: 30,
					ContentMD: `Prop spesial ` + "`children`" + ` memungkinkan Anda membuat komponen kerangka (*wrapper*) yang fleksibel seperti ` + "`AppLayout`" + `, ` + "`Modal`" + `, atau ` + "`Card`" + ` tanpa mengulang kode header dan footer di setiap halaman.

` + "```jsx:src/components/PageLayout.jsx" + `
export function PageLayout({ title, subtitle, children }) {
  return (
    <div className="min-h-screen bg-[#F5F6F1]">
      <header className="bg-[#0E4D45] px-6 py-8 text-white">
        <div className="mx-auto max-w-5xl">
          <h1 className="text-2xl font-bold">{title}</h1>
          {subtitle && <p className="mt-1 text-sm text-white/75">{subtitle}</p>}
        </div>
      </header>
      <main className="mx-auto max-w-5xl p-6">{children}</main>
    </div>
  );
}
` + "```",
				},
			},
		},
		{
			MeetingNumber: 12,
			Title:         "Manajemen State & Interaktivitas (`useState`)",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p12-react-usestate-form",
					Title:            "Hook useState, Controlled Form, Immutability & Derived State",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 50,
					ContentMD: `Jika ` + "`props`" + ` adalah data kiriman dari luar komponen, maka **` + "`state`" + `** adalah memori internal komponen yang dapat berubah seiring interaksi pengguna (ketikan form, klik tombol, filter kategori, isi keranjang).

## Langkah 1 - Aturan Immutability pada Array & Object State

Di React, **jangan pernah memutasi state secara langsung** (` + "`items.push(baru)`" + ` atau ` + "`items[0].qty = 2`" + `). Selalu hasilkan referensi baru:
- **Tambah item**: ` + "`setItems((prev) => [itemBaru, ...prev])`" + `
- **Hapus item**: ` + "`setItems((prev) => prev.filter((item) => item.id !== targetId))`" + `
- **Edit 1 item**: ` + "`setItems((prev) => prev.map((item) => (item.id === id ? { ...item, qty: item.qty + 1 } : item)))`" + `

## Langkah 2 - Hindari Duplikasi State dengan *Derived State*

Kesalahan umum pemula adalah membuat 2 state terpisah untuk ` + "`items`" + ` dan ` + "`filteredItems`" + ` atau ` + "`totalHarga`" + `. Padahal, jika suatu nilai **dapat dihitung langsung dari state yang sudah ada**, cukup hitung sebagai variabel biasa saat render (*derived state*)!

## Langkah 3 - Praktik Lengkap: Aplikasi Pencatat Belanja & Filter Multi-Kriteria

` + "```jsx:src/App.jsx" + `
import { useState } from 'react';

const INITIAL_ITEMS = [
  { id: 1, name: 'Buku Algoritma', category: 'Buku', price: 85000, qty: 1 },
  { id: 2, name: 'Kabel USB-C 2m', category: 'Elektronik', price: 45000, qty: 2 },
];

export default function App() {
  const [items, setItems] = useState(INITIAL_ITEMS);
  const [name, setName] = useState('');
  const [category, setCategory] = useState('Buku');
  const [price, setPrice] = useState('');
  const [search, setSearch] = useState('');
  const [filterCat, setFilterCat] = useState('Semua');

  // Derived State (dihitung langsung tanpa useState tambahan!)
  const visibleItems = items.filter((item) => {
    const matchName = item.name.toLowerCase().includes(search.toLowerCase());
    const matchCat = filterCat === 'Semua' || item.category === filterCat;
    return matchName && matchCat;
  });

  const grandTotal = visibleItems.reduce((sum, item) => sum + item.price * item.qty, 0);

  function handleAdd(e) {
    e.preventDefault();
    if (!name.trim() || Number(price) <= 0) return;

    setItems((prev) => [
      { id: Date.now(), name: name.trim(), category, price: Number(price), qty: 1 },
      ...prev,
    ]);
    setName('');
    setPrice('');
  }

  function handleQty(id, delta) {
    setItems((prev) =>
      prev
        .map((item) => (item.id === id ? { ...item, qty: item.qty + delta } : item))
        .filter((item) => item.qty > 0),
    );
  }

  return (
    <main className="mx-auto max-w-3xl p-6 space-y-6">
      <h1 className="text-2xl font-bold">Keranjang &amp; Anggaran Praktikum</h1>

      {/* Controlled Form */}
      <form onSubmit={handleAdd} className="grid grid-cols-1 gap-3 rounded-2xl border bg-white p-5 sm:grid-cols-4">
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Nama barang..."
          className="rounded-xl border px-3 py-2 text-sm sm:col-span-2"
        />
        <select
          value={category}
          onChange={(e) => setCategory(e.target.value)}
          className="rounded-xl border px-3 py-2 text-sm"
        >
          <option value="Buku">Buku</option>
          <option value="Elektronik">Elektronik</option>
          <option value="ATK">ATK</option>
        </select>
        <input
          type="number"
          value={price}
          onChange={(e) => setPrice(e.target.value)}
          placeholder="Harga (Rp)"
          className="rounded-xl border px-3 py-2 text-sm"
        />
        <button type="submit" className="rounded-full bg-[#0E4D45] px-5 py-2 text-xs font-semibold text-white sm:col-span-4">
          + Tambah ke Daftar
        </button>
      </form>

      {/* Filter Bar */}
      <div className="flex flex-wrap gap-3">
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Cari nama barang..."
          className="flex-1 rounded-xl border bg-white px-3.5 py-2 text-sm"
        />
        <select
          value={filterCat}
          onChange={(e) => setFilterCat(e.target.value)}
          className="rounded-xl border bg-white px-3.5 py-2 text-sm"
        >
          <option value="Semua">Semua Kategori</option>
          <option value="Buku">Buku</option>
          <option value="Elektronik">Elektronik</option>
          <option value="ATK">ATK</option>
        </select>
      </div>

      {/* Daftar Item */}
      <ul className="space-y-2.5">
        {visibleItems.map((item) => (
          <li key={item.id} className="flex items-center justify-between rounded-2xl border bg-white p-4">
            <div>
              <p className="font-semibold">{item.name}</p>
              <p className="text-xs text-slate-500">
                {item.category} · Rp{item.price.toLocaleString('id-ID')}
              </p>
            </div>
            <div className="flex items-center gap-2">
              <button onClick={() => handleQty(item.id, -1)} className="h-7 w-7 rounded-full border">-</button>
              <span className="w-6 text-center font-mono text-sm font-bold">{item.qty}</span>
              <button onClick={() => handleQty(item.id, 1)} className="h-7 w-7 rounded-full border">+</button>
            </div>
          </li>
        ))}
      </ul>

      <div className="rounded-2xl bg-[#0E4D45] p-5 text-white flex justify-between items-center">
        <span className="text-sm">Total Terfilter ({visibleItems.length} item)</span>
        <span className="font-mono text-lg font-bold">Rp{grandTotal.toLocaleString('id-ID')}</span>
      </div>
    </main>
  );
}
` + "```",
					Questions: []quizSeed{
						{
							QuestionText: "Mengapa kita tidak perlu membuat state terpisah `const [grandTotal, setGrandTotal] = useState(0)` jika total bisa dihitung langsung dari state `items`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Menghindari duplikasi sumber kebenaran (single source of truth) dan mencegah total tidak sinkron saat item berubah"},
								{Key: "b", Text: "Karena useState tidak bisa menyimpan angka"},
								{Key: "c", Text: "Karena React melarang penggunaan reduce()"},
								{Key: "d", Text: "Agar komponen tidak pernah re-render"},
							},
							CorrectKey:  "a",
							Explanation: "Derived state selalu sinkron otomatis di setiap render tanpa risiko lupa memanggil setter tambahan.",
						},
						{
							QuestionText: "Apa yang dimaksud dengan *Controlled Component* pada elemen `<input>` di React?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Input yang nilainya (`value`) dikendalikan penuh oleh React state dan diperbarui lewat handler `onChange`"},
								{Key: "b", Text: "Input yang selalu berstatus disabled"},
								{Key: "c", Text: "Input yang hanya menerima angka"},
								{Key: "d", Text: "Input yang tidak memakai tag `<form>`"},
							},
							CorrectKey:  "a",
							Explanation: "Pada controlled input, React state menjadi sumber kebenaran tunggal untuk isi input sehingga validasi dan reset form menjadi sangat mudah.",
						},
						{
							QuestionText: "Cara yang benar dan immutable untuk menghapus item dengan `id === 5` dari array state `items` adalah?",
							Options: []models.QuizOption{
								{Key: "a", Text: "setItems((prev) => prev.filter((item) => item.id !== 5))"},
								{Key: "b", Text: "items.splice(5, 1)"},
								{Key: "c", Text: "delete items[5]"},
								{Key: "d", Text: "items = []"},
							},
							CorrectKey:  "a",
							Explanation: "filter() mengembalikan array baru tanpa item ber-id 5 sehingga React mendeteksi perubahan referensi dan merender ulang UI.",
						},
					},
				},
			},
		},
	}
}
