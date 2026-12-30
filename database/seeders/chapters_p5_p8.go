package seeders

import "app/models"

func chaptersP5ToP8() []chapterSeed {
	return []chapterSeed{
		{
			MeetingNumber: 5,
			Title:         "Desain Web Responsif & Tailwind CSS",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p5-responsive-tailwind",
					Title:            "Prinsip Mobile-First & Membangun UI Cepat dengan Tailwind CSS",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `Lebih dari 70% pengguna web di Indonesia mengakses aplikasi melalui smartphone. **Responsive Web Design** memastikan satu basis kode web dapat beradaptasi mulus pada layar HP (375px), tablet (768px), hingga monitor desktop lebar (1440px).

## Langkah 1 - Memahami Pendekatan Mobile-First & Breakpoints

Pada pendekatan **Mobile-First**, kita menulis tata letak paling sederhana (1 kolom penuh untuk HP) sebagai gaya default, lalu menambahkan aturan untuk layar yang lebih lebar menggunakan ` + "`min-width`" + `.

**Tailwind CSS** mengadopsi pendekatan ini secara native lewat *responsive prefix*:
- Tanpa prefix (` + "`grid-cols-1`" + `) → berlaku mulai ` + "`0px`" + ` (HP).
- ` + "`sm:`" + ` → mulai ` + "`640px`" + ` (HP lanskap).
- ` + "`md:`" + ` → mulai ` + "`768px`" + ` (Tablet).
- ` + "`lg:`" + ` → mulai ` + "`1024px`" + ` (Laptop/Desktop).
- ` + "`xl:`" + ` → mulai ` + "`1280px`" + ` (Monitor lebar).

## Langkah 2 - Membaca Kelas Utilitas Tailwind CSS

Tailwind menerapkan gaya *utility-first*: daripada memikirkan nama kelas buatan sendiri (` + "`.card-wrapper-inner-box`" + `), kita menyusun antarmuka dari kelas-kelas atomik yang terstandarisasi:
- **Spacing**: ` + "`p-5`" + ` (` + "`padding: 1.25rem`" + `), ` + "`px-4`" + ` (kiri-kanan), ` + "`py-2.5`" + ` (atas-bawah), ` + "`mt-4`" + `, ` + "`gap-5`" + `.
- **Layout**: ` + "`flex items-center justify-between`" + `, ` + "`grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3`" + `.
- **Visual**: ` + "`rounded-2xl border border-slate-200 bg-white shadow-sm`" + `.
- **Interaksi**: ` + "`hover:bg-teal-900 focus:ring-2 transition-colors`" + `.

## Langkah 3 - Praktik Lengkap: Refactoring Halaman Katalog dengan Tailwind CSS

Buat folder ` + "`pertemuan-05`" + ` dan file ` + "`index.html`" + `. Untuk tahap pembelajaran paruh pertama ini, kita gunakan **Tailwind Play CDN** agar bisa langsung praktik tanpa instalasi Node.js terlebih dahulu (nanti di Pertemuan 11 kita integrasikan lewat Vite):

` + "```html:pertemuan-05/index.html" + `
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Portal Event Kampus — Tailwind Responsif</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="min-h-screen bg-[#F5F6F1] text-[#112420] antialiased">
  <!-- Header Forest Teal -->
  <header class="bg-gradient-to-br from-[#0E4D45] to-[#0B3E38] text-white">
    <div class="mx-auto flex max-w-6xl items-center justify-between px-5 py-4">
      <a href="#" class="text-lg font-bold tracking-tight">EventKampus</a>
      <nav class="hidden items-center gap-2 md:flex">
        <a href="#jadwal" class="rounded-full bg-white/15 px-4 py-1.5 text-sm font-medium">Agenda</a>
        <a href="#faq" class="rounded-full px-4 py-1.5 text-sm text-white/80 hover:bg-white/10">Info</a>
      </nav>
      <a
        href="#daftar"
        class="rounded-full bg-white px-4 py-2 text-xs font-semibold text-[#0E4D45] hover:bg-[#ECF2F0]"
      >
        Daftar Seminar
      </a>
    </div>

    <div class="mx-auto max-w-6xl px-5 pt-8 pb-20">
      <p class="text-xs font-medium text-white/75">Semester Ganjil 2026/2027</p>
      <h1 class="mt-2 max-w-2xl text-2xl font-bold tracking-tight sm:text-4xl">
        Seminar &amp; Workshop Pengembangan Web Modern
      </h1>
      <p class="mt-3 max-w-xl text-sm text-white/80">
        Pelajari desain responsif, integrasi API, dan publikasi proyek nyata langsung bersama praktisi industri.
      </p>
    </div>
  </header>

  <!-- Konten Utama Mengambang di Atas Hero -->
  <main id="jadwal" class="mx-auto -mt-12 max-w-6xl px-5 pb-16">
    <!-- Grid Responsif: 1 kolom HP, 2 kolom Tablet, 3 kolom Desktop -->
    <section class="grid grid-cols-1 gap-5 md:grid-cols-2 lg:grid-cols-3">
      <article class="flex flex-col rounded-2xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
        <span class="self-start rounded-full bg-[#ECF2F0] px-3 py-1 text-xs font-semibold text-[#0E4D45]">
          Sesi 1 · Pagi
        </span>
        <h2 class="mt-3 text-lg font-semibold">Arsitektur UI Responsif</h2>
        <p class="mt-2 text-sm leading-relaxed text-slate-600">
          Membahas pola layout mobile-first, hierarki tipografi, dan komponen kartu adaptif di berbagai layar.
        </p>
        <div class="mt-auto flex items-center justify-between border-t border-slate-100 pt-4 text-xs">
          <span class="font-medium text-slate-500">Lab Komputer 1</span>
          <span class="font-semibold text-[#0E4D45]">08:30 WITA</span>
        </div>
      </article>

      <article class="flex flex-col rounded-2xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
        <span class="self-start rounded-full bg-[#F6D87A] px-3 py-1 text-xs font-semibold text-[#3B2E06]">
          Sesi 2 · Hands-on
        </span>
        <h2 class="mt-3 text-lg font-semibold">Integrasi REST API &amp; JSON</h2>
        <p class="mt-2 text-sm leading-relaxed text-slate-600">
          Menghubungkan antarmuka front-end dengan endpoint REST API publik secara asinkron.
        </p>
        <div class="mt-auto flex items-center justify-between border-t border-slate-100 pt-4 text-xs">
          <span class="font-medium text-slate-500">Lab Komputer 2</span>
          <span class="font-semibold text-[#0E4D45]">10:30 WITA</span>
        </div>
      </article>

      <article class="flex flex-col rounded-2xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
        <span class="self-start rounded-full bg-[#ECF2F0] px-3 py-1 text-xs font-semibold text-[#0E4D45]">
          Sesi 3 · Publikasi
        </span>
        <h2 class="mt-3 text-lg font-semibold">Deploy Gratis ke Cloud</h2>
        <p class="mt-2 text-sm leading-relaxed text-slate-600">
          Menghubungkan repositori GitHub ke Vercel &amp; Netlify sehingga proyek langsung bisa diakses publik.
        </p>
        <div class="mt-auto flex items-center justify-between border-t border-slate-100 pt-4 text-xs">
          <span class="font-medium text-slate-500">Aula Fakultas</span>
          <span class="font-semibold text-[#0E4D45]">13:30 WITA</span>
        </div>
      </article>
    </section>
  </main>
</body>
</html>
` + "```" + `

## Langkah 4 - Uji Responsivitas Lintas Perangkat

1. Buka Chrome DevTools lalu aktifkan **Toggle Device Toolbar** (` + "`Ctrl+Shift+M`" + ` / ` + "`Cmd+Shift+M`" + `).
2. Uji pada 3 ukuran wajib: **iPhone SE (375px)**, **iPad Mini (768px)**, dan **Desktop (1280px)**.
3. Pastikan **tidak ada horizontal scrollbar** di bagian bawah layar pada ukuran 375px!`,
					Questions: []quizSeed{
						{
							QuestionText: "Pada deklarasi kelas Tailwind `grid-cols-1 md:grid-cols-2 lg:grid-cols-3`, berapa kolom yang tampil pada layar tablet selebar 800px?",
							Options: []models.QuizOption{
								{Key: "a", Text: "1 kolom"},
								{Key: "b", Text: "2 kolom"},
								{Key: "c", Text: "3 kolom"},
								{Key: "d", Text: "6 kolom"},
							},
							CorrectKey:  "b",
							Explanation: "800px berada di atas breakpoint md (768px) dan di bawah lg (1024px), sehingga aturan md:grid-cols-2 yang aktif.",
						},
						{
							QuestionText: "Mengapa tag `<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">` wajib ada untuk desain responsif?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Agar browser HP menyesuaikan lebar layout dengan lebar layar fisik perangkat, bukan mengecilkan versi desktop"},
								{Key: "b", Text: "Agar gambar otomatis berubah menjadi PNG"},
								{Key: "c", Text: "Untuk mematikan JavaScript di perangkat mobile"},
								{Key: "d", Text: "Untuk mengaktifkan koneksi PostgreSQL"},
							},
							CorrectKey:  "a",
							Explanation: "Tanpa meta viewport, browser mobile akan merender halaman selebar ~980px lalu memperkecilnya hingga teks tampak sangat kecil.",
						},
						{
							QuestionText: "Apa arti kelas `hidden md:flex` pada elemen navigasi Tailwind CSS?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Tampil di HP dan hilang di desktop"},
								{Key: "b", Text: "Disembunyikan di layar kecil (< 768px) dan tampil sebagai Flexbox mulai lebar 768px ke atas"},
								{Key: "c", Text: "Selalu tersembunyi di semua perangkat"},
								{Key: "d", Text: "Hanya tampil saat tombol dicetak (print)"},
							},
							CorrectKey:  "b",
							Explanation: "Sesuai prinsip mobile-first, hidden berlaku dari 0px dan ditimpa oleh md:flex saat lebar layar >= 768px.",
						},
					},
				},
				{
					Slug:             "p5-ekstensi-komponen-tailwind",
					Title:            "Ekstensi: Tabel Data Responsif & Menu Navigasi Mobile",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Tambahkan bagian tabel peserta yang dapat di-scroll horizontal dengan rapi (overflow-x-auto) pada layar 375px serta tombol menu mobile pada halaman Pertemuan 5 Anda. Tempelkan tautan commit GitHub atau ringkasan kelas Tailwind yang dipakai.",
					MinQuizScore:     100,
					EstimatedMinutes: 30,
					ContentMD: `Komponen yang paling sering merusak tampilan mobile pada sistem informasi adalah **tabel data** dan **navbar penuh tautan**.

## Langkah 1 - Membungkus Tabel agar Tidak Memecah Layar Mobile

Selalu bungkus ` + "`<table>`" + ` dengan kontainer ` + "`overflow-x-auto`" + ` dan beri ` + "`min-w-full`" + ` pada tabel:

` + "```html:pertemuan-05/responsive-table.html" + `
<div class="overflow-hidden rounded-2xl border border-[#E7ECE9] bg-white shadow-sm">
  <div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-slate-200 text-left text-sm">
      <thead class="bg-[#FAFBF9] text-xs font-semibold text-slate-500">
        <tr>
          <th class="px-5 py-3 whitespace-nowrap">NIM</th>
          <th class="px-5 py-3 whitespace-nowrap">Nama Mahasiswa</th>
          <th class="px-5 py-3 whitespace-nowrap">Kelas</th>
          <th class="px-5 py-3 whitespace-nowrap">Status</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-slate-100">
        <tr class="hover:bg-[#F5F6F1]">
          <td class="px-5 py-3 font-mono text-xs font-semibold text-[#0E4D45]">24010001</td>
          <td class="px-5 py-3 font-medium">Ahmad Fajar Pratama</td>
          <td class="px-5 py-3">AK 24</td>
          <td class="px-5 py-3"><span class="rounded-full bg-[#ECF2F0] px-2.5 py-0.5 text-xs font-semibold text-[#0E4D45]">Hadir</span></td>
        </tr>
      </tbody>
    </table>
  </div>
</div>
` + "```",
				},
			},
		},
		{
			MeetingNumber: 6,
			Title:         "JavaScript Fundamental & ES6+ Modern",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p6-javascript-es6-array",
					Title:            "Variabel Modern, Destructuring & Pengolahan Dataset Array of Objects",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `Jika HTML adalah kerangka dan CSS adalah pakaian, maka **JavaScript** adalah otak yang membuat aplikasi web mampu berhitung, menyaring data, memvalidasi input, dan berkomunikasi dengan server.

## Langkah 1 - Deklarasi Variabel & Tipe Data Modern

- Selalu gunakan ` + "`const`" + ` secara default (tidak bisa di-reassign ulang).
- Gunakan ` + "`let`" + ` hanya jika nilai variabel memang perlu berubah (seperti counter atau status toggle).
- **Hindari ` + "`var`" + `** karena memiliki *function scope* dan perilaku *hoisting* yang sering menimbulkan bug halus.
- Selalu gunakan perbandingan ketat ` + "`===`" + ` dan ` + "`!==`" + ` (membandingkan nilai sekaligus tipe data), bukan ` + "`==`" + `.

## Langkah 2 - Sintaks ES6+ yang Paling Sering Dipakai di Dunia Kerja

1. **Arrow Function**: ` + "`const hitungDiskon = (harga, persen) => harga - (harga * persen) / 100;`" + `
2. **Template Literals**: Menyisipkan ekspresi langsung di dalam backtick ` + "`` `Total: Rp${total}` ``" + `.
3. **Destructuring**: Membongkar properti objek tanpa menulis ` + "`item.nama`" + ` berulang kali: ` + "`const { nama, harga } = produk;`" + `.
4. **Spread Operator (` + "`...`" + `)**: Menyalin array/objek secara aman (*immutable*) tanpa mengubah data aslinya: ` + "`const daftarBaru = [...daftarLama, itemBaru];`" + `.

## Langkah 3 - Praktik Lengkap: Mengolah Data Penjualan Koperasi Mahasiswa

Buat folder ` + "`pertemuan-06`" + ` dan file ` + "`analisis.js`" + `. Anda dapat menjalankannya langsung di terminal dengan ` + "`node analisis.js`" + ` atau menautkannya ke ` + "`index.html`" + ` lalu melihat hasilnya di tab **Console** Chrome DevTools:

` + "```javascript:pertemuan-06/analisis.js" + `
// Dataset realistis berbentuk Array of Objects (sama persis dengan format JSON REST API)
const transaksi = [
  { id: 1, produk: 'Kopi Toraja', kategori: 'Minuman', harga: 25000, qty: 3, lunas: true },
  { id: 2, produk: 'Roti Bakar Keju', kategori: 'Makanan', harga: 18000, qty: 2, lunas: true },
  { id: 3, produk: 'Teh Tarik Dingin', kategori: 'Minuman', harga: 15000, qty: 4, lunas: false },
  { id: 4, produk: 'Nasi Kuning Spesial', kategori: 'Makanan', harga: 22000, qty: 5, lunas: true },
  { id: 5, produk: 'Es Cokelat Susu', kategori: 'Minuman', harga: 20000, qty: 2, lunas: true },
];

// 1. filter(): Ambil hanya transaksi yang sudah lunas
const transaksiLunas = transaksi.filter((item) => item.lunas);

// 2. map(): Transformasi data menjadi objek ringkasan dengan subtotal
const ringkasan = transaksiLunas.map(({ produk, kategori, harga, qty }) => ({
  produk,
  kategori,
  subtotal: harga * qty,
  label: ` + "`${produk} (${qty}x) = Rp${(harga * qty).toLocaleString('id-ID')}`" + `,
}));

// 3. reduce(): Hitung total omzet keseluruhan dari transaksi lunas
const totalOmzet = ringkasan.reduce((akumulator, item) => akumulator + item.subtotal, 0);

// 4. find(): Cari satu transaksi spesifik berdasarkan id
const dicari = transaksi.find((item) => item.id === 4);

// 5. sort() secara aman (salin dulu dengan spread [...] agar array asli tidak berubah!)
const urutTerbesar = [...ringkasan].sort((a, b) => b.subtotal - a.subtotal);

console.log('=== LAPORAN KOPERASI MAHASISWA ===');
ringkasan.forEach((r) => console.log('-', r.label));
console.log('Total Omzet Lunas: Rp' + totalOmzet.toLocaleString('id-ID'));
console.log('Transaksi Terbesar:', urutTerbesar[0].produk);
console.log('Hasil find(id=4):', dicari?.produk ?? 'Tidak ditemukan');
` + "```" + `

### Latihan Pengembangan Mandiri
Tambahkan satu fungsi ` + "`hitungOmzetPerKategori(data, namaKategori)`" + ` yang menggabungkan ` + "`filter`" + ` dan ` + "`reduce`" + ` untuk menghitung total pendapatan khusus kategori ` + "`'Minuman'`" + ` dan ` + "`'Makanan'`" + `.`,
					Questions: []quizSeed{
						{
							QuestionText: "Metode array JavaScript manakah yang tepat untuk mengubah setiap objek produk menjadi string teks label baru dengan jumlah elemen yang sama?",
							Options: []models.QuizOption{
								{Key: "a", Text: "map()"},
								{Key: "b", Text: "filter()"},
								{Key: "c", Text: "reduce()"},
								{Key: "d", Text: "pop()"},
							},
							CorrectKey:  "a",
							Explanation: "map() mentransformasi setiap elemen array menjadi bentuk baru dan selalu mengembalikan array baru dengan panjang yang sama.",
						},
						{
							QuestionText: "Mengapa kita menulis `[...ringkasan].sort(...)` alih-alih langsung `ringkasan.sort(...)`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Karena `.sort()` memodifikasi (mutasi) array asli di tempat, sehingga menyalin dengan spread menjaga data asal tetap utuh"},
								{Key: "b", Text: "Karena `.sort()` tidak bisa dipakai pada array objek"},
								{Key: "c", Text: "Agar jumlah elemen berkurang setengah"},
								{Key: "d", Text: "Karena spread mengubah array menjadi string"},
							},
							CorrectKey:  "a",
							Explanation: "Array.prototype.sort memutasi array asal; menyalinnya terlebih dahulu (atau memakai toSorted()) mencegah efek samping tak terduga.",
						},
						{
							QuestionText: "Apa hasil ekspresi `\"5\" === 5` di JavaScript?",
							Options: []models.QuizOption{
								{Key: "a", Text: "true"},
								{Key: "b", Text: "false"},
								{Key: "c", Text: "undefined"},
								{Key: "d", Text: "Error sintaks"},
							},
							CorrectKey:  "b",
							Explanation: "Operator strict equality (===) memeriksa nilai dan tipe data tanpa konversi otomatis; string \"5\" tidak sama dengan number 5.",
						},
					},
				},
				{
					Slug:             "p6-ekstensi-es-modules",
					Title:            "Ekstensi: Arsitektur Modular dengan ES Modules (export / import)",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Pisahkan latihan Pertemuan 6 menjadi minimal 3 file ES Modules (data.js, calc.js, main.js) lalu muat via <script type=\"module\" src=\"main.js\"> di Live Server. Tempelkan tautan commit GitHub atau ringkasan export/import Anda.",
					MinQuizScore:     100,
					EstimatedMinutes: 30,
					ContentMD: `Menulis ratusan baris JavaScript dalam satu file tunggal membuat kode cepat berantakan. Browser modern mendukung **ES Modules** secara bawaan tanpa perlu bundler tambahan.

## Langkah 1 - Memecah Modul Data, Fungsi Murni & Entry Point

` + "```javascript:pertemuan-06/calc.js" + `
export function formatRupiah(nominal) {
  return 'Rp' + Number(nominal).toLocaleString('id-ID');
}

export function hitungTotal(items) {
  return items.reduce((sum, item) => sum + item.harga * item.qty, 0);
}
` + "```" + `

` + "```javascript:pertemuan-06/main.js" + `
import { formatRupiah, hitungTotal } from './calc.js';

const contoh = [{ harga: 20000, qty: 3 }];
console.log('Total:', formatRupiah(hitungTotal(contoh)));
` + "```" + `

` + "```html:pertemuan-06/index.html" + `
<script type="module" src="./main.js"></script>
` + "```" + `

> Penting: ES Modules wajib dijalankan melalui HTTP server seperti **Live Server** (tidak bisa dibuka langsung lewat double-click ` + "`file://`" + ` karena kebijakan keamanan CORS browser).`,
				},
			},
		},
		{
			MeetingNumber: 7,
			Title:         "Manipulasi DOM, Validasi Form & LocalStorage",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p7-dom-localstorage-crud",
					Title:            "Membangun Aplikasi CRUD Klien Lengkap dengan DOM & LocalStorage",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 50,
					ContentMD: `Pada pertemuan ini kita menggabungkan seluruh materi Pertemuan 1–6 (HTML5 + Tailwind + JavaScript ES6+) untuk membangun **aplikasi web interaktif penuh di sisi klien**: *Pencatat Tugas & Deadline Kuliah* yang datanya tetap tersimpan walau browser ditutup.

## Langkah 1 - Pola Arsitektur Data-First (` + "`State -> Render`" + `)

Jangan mengedit elemen DOM secara acak di banyak tempat. Gunakan pola bersih yang sama dengan framework modern:
1. Simpan seluruh data aplikasi di satu array state (` + "`let tasks = [...]`" + `).
2. Setiap aksi pengguna (tambah, centang selesai, hapus) hanya mengubah array ` + "`tasks`" + ` → simpan ke ` + "`localStorage`" + ` → panggil satu fungsi ` + "`render()`" + `.
3. Gunakan ` + "`textContent`" + ` (bukan ` + "`innerHTML`" + ` untuk input pengguna) agar aman dari celah keamanan **XSS (Cross-Site Scripting)**.

## Langkah 2 - Praktik Lengkap: File index.html & app.js

Buat folder ` + "`pertemuan-07`" + ` lalu buat dua file berikut:

` + "```html:pertemuan-07/index.html" + `
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>TaskLab — Pencatat Tugas Kuliah</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="min-h-screen bg-[#F5F6F1] text-[#112420] p-5">
  <main class="mx-auto max-w-2xl">
    <div class="rounded-3xl bg-gradient-to-br from-[#0E4D45] to-[#0B3E38] p-7 text-white shadow-sm">
      <p class="text-xs text-white/75">Praktikum Pertemuan 7 · DOM &amp; LocalStorage</p>
      <h1 class="mt-1 text-2xl font-bold">Daftar Tugas Kuliah Saya</h1>
      <p id="summary-text" class="mt-2 text-xs text-[#F6D87A]">0 tugas tercatat</p>
    </div>

    <section class="mt-5 rounded-3xl border border-[#E7ECE9] bg-white p-6 shadow-sm">
      <form id="task-form" class="space-y-3" novalidate>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <input
            id="task-title"
            type="text"
            placeholder="Judul tugas (min. 3 karakter)..."
            class="sm:col-span-2 rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3.5 py-2.5 text-sm focus:border-[#0E4D45] focus:bg-white focus:outline-none"
          />
          <select
            id="task-course"
            class="rounded-xl border border-[#DCE4E0] bg-[#FAFBF9] px-3 py-2.5 text-sm"
          >
            <option value="Pemrograman Web">Pemrograman Web</option>
            <option value="Basis Data">Basis Data</option>
            <option value="Sistem Informasi">Sistem Informasi</option>
          </select>
        </div>
        <p id="form-error" class="hidden text-xs font-semibold text-red-600"></p>
        <button
          type="submit"
          class="rounded-full bg-[#0E4D45] px-5 py-2.5 text-xs font-semibold text-white hover:bg-[#0B3E38]"
        >
          + Tambah Tugas
        </button>
      </form>

      <ul id="task-list" class="mt-6 space-y-2.5"></ul>
    </section>
  </main>

  <script src="app.js"></script>
</body>
</html>
` + "```" + `

` + "```javascript:pertemuan-07/app.js" + `
const STORAGE_KEY = 'tasklab_mahasiswa_v1';

const form = document.querySelector('#task-form');
const inputTitle = document.querySelector('#task-title');
const selectCourse = document.querySelector('#task-course');
const errorBox = document.querySelector('#form-error');
const listEl = document.querySelector('#task-list');
const summaryEl = document.querySelector('#summary-text');

let tasks = muatDariStorage();

function muatDariStorage() {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) || '[]');
  } catch {
    return [];
  }
}

function simpanKeStorage() {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(tasks));
}

function tampilkanError(pesan) {
  if (!pesan) {
    errorBox.classList.add('hidden');
    errorBox.textContent = '';
    return;
  }
  errorBox.textContent = pesan;
  errorBox.classList.remove('hidden');
}

function render() {
  listEl.innerHTML = '';
  const selesai = tasks.filter((t) => t.done).length;
  summaryEl.textContent = ` + "`${selesai} dari ${tasks.length} tugas selesai`" + `;

  if (tasks.length === 0) {
    const empty = document.createElement('li');
    empty.className = 'rounded-2xl bg-[#FAFBF9] p-6 text-center text-xs text-slate-500';
    empty.textContent = 'Belum ada tugas. Tambahkan tugas pertama Anda di atas.';
    listEl.appendChild(empty);
    return;
  }

  tasks.forEach((task) => {
    const li = document.createElement('li');
    li.className = 'flex items-center justify-between gap-3 rounded-2xl border border-[#E7ECE9] bg-[#FAFBF9] px-4 py-3';

    const left = document.createElement('label');
    left.className = 'flex cursor-pointer items-center gap-3';

    const checkbox = document.createElement('input');
    checkbox.type = 'checkbox';
    checkbox.checked = task.done;
    checkbox.dataset.action = 'toggle';
    checkbox.dataset.id = String(task.id);

    const textWrap = document.createElement('div');
    const titleSpan = document.createElement('p');
    titleSpan.className = task.done
      ? 'text-sm font-semibold line-through text-slate-400'
      : 'text-sm font-semibold text-[#112420]';
    titleSpan.textContent = task.title;

    const badge = document.createElement('span');
    badge.className = 'text-[11px] text-[#0E4D45] font-medium';
    badge.textContent = task.course;

    textWrap.append(titleSpan, badge);
    left.append(checkbox, textWrap);

    const delBtn = document.createElement('button');
    delBtn.type = 'button';
    delBtn.dataset.action = 'delete';
    delBtn.dataset.id = String(task.id);
    delBtn.className = 'rounded-full bg-red-50 px-3 py-1 text-xs font-semibold text-red-600 hover:bg-red-100';
    delBtn.textContent = 'Hapus';

    li.append(left, delBtn);
    listEl.appendChild(li);
  });
}

// Tambah tugas dengan validasi manual
form.addEventListener('submit', (event) => {
  event.preventDefault();
  const title = inputTitle.value.trim();

  if (title.length < 3) {
    tampilkanError('Judul tugas minimal 3 karakter.');
    inputTitle.focus();
    return;
  }

  tampilkanError('');
  tasks = [
    { id: Date.now(), title, course: selectCourse.value, done: false },
    ...tasks,
  ];
  simpanKeStorage();
  render();
  form.reset();
});

// Event Delegation: cukup 1 listener pada <ul> untuk semua tombol hapus & checkbox
listEl.addEventListener('click', (event) => {
  const target = event.target;
  const action = target.dataset?.action;
  const id = Number(target.dataset?.id);
  if (!action || !id) return;

  if (action === 'toggle') {
    tasks = tasks.map((t) => (t.id === id ? { ...t, done: !t.done } : t));
  } else if (action === 'delete') {
    tasks = tasks.filter((t) => t.id !== id);
  }
  simpanKeStorage();
  render();
});

render();
` + "```" + `

## Langkah 3 - Uji Persistensi di DevTools Application

1. Tambahkan 3 tugas, centang 1 tugas sebagai selesai, lalu tekan **F5 (Refresh)**. Pastikan data tidak hilang!
2. Buka DevTools → tab **Application** → **Local Storage** → klik origin ` + "`http://127.0.0.1:5500`" + ` untuk melihat string JSON ` + "`tasklab_mahasiswa_v1`" + `.`,
					Questions: []quizSeed{
						{
							QuestionText: "Mengapa kita memakai `element.textContent = userInput` daripada `element.innerHTML = userInput` saat menampilkan teks dari formulir?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Agar browser tidak mengeksekusi tag HTML/script berbahaya (mencegah serangan XSS)"},
								{Key: "b", Text: "Karena innerHTML tidak bisa menampilkan huruf kapital"},
								{Key: "c", Text: "Karena textContent otomatis menyimpan ke localStorage"},
								{Key: "d", Text: "Agar ukuran font menjadi 2x lebih besar"},
							},
							CorrectKey:  "a",
							Explanation: "textContent memperlakukan input murni sebagai teks biasa sehingga tag seperti <script> tidak akan dieksekusi browser.",
						},
						{
							QuestionText: "Apa keuntungan teknik *Event Delegation* (memasang 1 event listener pada `<ul>` induk untuk menangani klik tombol hapus di tiap `<li>`)?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Menghapus kebutuhan CSS pada tombol"},
								{Key: "b", Text: "Hemat memori dan otomatis bekerja untuk item baru yang dibuat secara dinamis tanpa memasang listener ulang"},
								{Key: "c", Text: "Membuat data terkirim ke database PostgreSQL"},
								{Key: "d", Text: "Mencegah pengguna menekan tombol keyboard"},
							},
							CorrectKey:  "b",
							Explanation: "Event bubbling meneruskan klik dari anak ke elemen induk, sehingga satu listener di induk dapat menangani seluruh item dinamis.",
						},
						{
							QuestionText: "Pasangan fungsi apa yang dipakai untuk menyimpan lalu membaca kembali sebuah array objek dari `localStorage`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "JSON.stringify() saat simpan dan JSON.parse() saat baca"},
								{Key: "b", Text: "toString() saat simpan dan split() saat baca"},
								{Key: "c", Text: "encodeURI() saat simpan dan decodeURI() saat baca"},
								{Key: "d", Text: "Array.from() saat simpan dan Object.keys() saat baca"},
							},
							CorrectKey:  "a",
							Explanation: "localStorage hanya menerima string; JSON.stringify mengubah array ke string JSON dan JSON.parse mengembalikannya menjadi array JavaScript.",
						},
					},
				},
				{
					Slug:             "p7-ekstensi-filter-edit-dom",
					Title:            "Ekstensi: Pencarian Real-Time, Filter Status & Edit Inline",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Tambahkan kolom pencarian real-time (event 'input'), tombol filter status (Semua / Belum / Selesai), dan fitur Edit judul tugas pada aplikasi TaskLab Pertemuan 7 Anda. Tempelkan tautan commit GitHub atau ringkasan implementasi Anda.",
					MinQuizScore:     100,
					EstimatedMinutes: 35,
					ContentMD: `Kembangkan aplikasi **TaskLab** dari modul inti agar mendekati aplikasi produksi:

## Fitur Ekstensi yang Harus Ditambahkan
1. **State Filter**: Simpan ` + "`let activeFilter = 'all'`" + ` (` + "`'all'`" + `, ` + "`'pending'`" + `, ` + "`'done'`" + `) dan ` + "`let searchQuery = ''`" + `.
2. **Fungsi Penyaring**: Buat fungsi ` + "`getVisibleTasks()`" + ` yang menyaring ` + "`tasks`" + ` berdasarkan ` + "`activeFilter`" + ` sekaligus mencocokkan ` + "`searchQuery`" + ` (tidak sensitif huruf besar/kecil).
3. **Edit Judul**: Tambahkan tombol **Edit** pada tiap item yang memunculkan input atau prompt tervalidasi untuk memperbarui judul tugas lalu menyimpannya kembali ke ` + "`localStorage`" + `.`,
				},
			},
		},
		{
			MeetingNumber: 8,
			Title:         "UJIAN TENGAH SEMESTER (UTS)",
			ChapterType:   models.ChapterUTS,
			Lessons: []lessonSeed{
				{
					Slug:             "p8-panduan-uts",
					Title:            "Kisi-Kisi Lengkap, Skenario Live Coding & Rubrik UTS",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Pastikan seluruh latihan Pertemuan 1–7 sudah di-push ke GitHub. Tempelkan tautan repositori GitHub latihan Anda serta satu topik Pertemuan 1–7 yang masih ingin Anda perdalam sebelum UTS.",
					MinQuizScore:     100,
					EstimatedMinutes: 40,
					ContentMD: `**Ujian Tengah Semester (Bobot 20% dari Nilai Akhir)** dirancang untuk menguji kemampuan nyata Anda membangun halaman web interaktif dari nol tanpa bergantung pada *copy-paste* buta.

## Format & Alokasi Waktu Ujian (150 Menit)

1. **Sesi Teori Analitis (30 Menit — 30% Nilai UTS)**:
   - Siklus HTTP, DNS, Status Code, dan Critical Rendering Path.
   - Struktur HTML5 semantik & validasi form bawaan.
   - Perhitungan CSS Specificity, Box Model, Flexbox vs CSS Grid, dan breakpoint Tailwind CSS.
   - Membaca dan memprediksi keluaran potongan kode JavaScript ES6+ (` + "`filter`" + `, ` + "`map`" + `, ` + "`reduce`" + `, DOM, ` + "`localStorage`" + `).
2. **Sesi Praktik Live Coding Mandiri (120 Menit — 70% Nilai UTS)**:
   - Anda diminta membangun **1 aplikasi web satu halaman yang utuh dan responsif** (misalnya: *Aplikasi Kasir Kantin Kampus*, *Pencatat Inventaris Lab*, atau *Pendaftaran Peserta Kegiatan*).

## Daftar Periksa Kesiapan Wajib Sebelum Ujian

- **Struktur Semantik**: Memakai ` + "`<header>`" + `, ` + "`<main>`" + `, ` + "`<section>`" + `, ` + "`<label for>`" + `, dan bebas error konsol.
- **Responsif**: Tampil rapi tanpa *horizontal scroll* pada lebar 375px (HP) dan 1280px (Desktop).
- **Interaktivitas DOM**: Formulir tervalidasi (tidak boleh input kosong/angka negatif), item dapat ditambah dan dihapus secara dinamis, total/statistik terhitung otomatis, dan data tersimpan di ` + "`localStorage`" + `.
- **Kriteria Khusus Jalur Lengkap (Kelas AK 24)**: Menambahkan fitur pencarian/filter dinamis, aksesibilitas keyboard (` + "`label`" + ` & kontras warna terjaga), serta kode JavaScript terstruktur modular.

## Strategi Manajemen Waktu 120 Menit Live Coding
1. **Menit 0–20**: Susun kerangka HTML5 semantik dan formulir lengkap terlebih dahulu.
2. **Menit 20–50**: Tata tampilan responsif dengan Tailwind CSS / Flexbox & Grid.
3. **Menit 50–100**: Bangun logika JavaScript (state array, validasi, render daftar, hitung total, hapus, dan ` + "`localStorage`" + `).
4. **Menit 100–120**: Uji di layar HP (DevTools 375px), refresh halaman untuk cek ` + "`localStorage`" + `, cek tab Console bebas error merah, lalu kumpulkan.`,
				},
			},
		},
	}
}
