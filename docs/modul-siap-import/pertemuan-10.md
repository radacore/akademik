<!-- LABWEB_LESSON: p10-layout-css-flexbox -->

> [!TUJUAN] Tujuan Belajar Pertemuan 10
> Setelah menyelesaikan praktik mengetik kode tahap demi tahap di **Live Playground**, Anda mampu:
> 1. Memahami konsep **Flex Container** (pembungkus/parent) dan **Flex Items** (anak di dalamnya) pada **CSS Flexbox**.
> 2. Membangun **Navbar** modern (logo di kiri, menu di tengah, tombol di kanan) menggunakan `display: flex`, `justify-content`, dan `align-items`.
> 3. Menyusun **deretan kartu sejajar** dengan jarak seragam (`gap`) yang otomatis turun baris saat layar sempit (`flex-wrap: wrap`).
> 4. Menggunakan `flex-direction: column` dan `margin-top: auto` agar bagian bawah setiap kartu selalu sejajar rapi.

> [!TIP] Aturan Praktik Step-by-Step di Live Playground
> Di modul ini, **Live Playground dimulai dari file starter kosong** agar Anda membangun layout Flexbox sedikit demi sedikit:
> 1. Klik tombol kuning **Live Playground** di kanan atas halaman ini (terbuka di **tab baru**).
> 2. Ketik setiap blok kode secara berurutan dari **Langkah 2 sampai Langkah 8**.
> 3. Setiap selesai mengetik satu langkah, **amati perubahan di layar Preview kanan** sebelum lanjut ke langkah berikutnya.

---

## Langkah 1 - Mengenal CSS Flexbox & File Starter

Secara bawaan (*default*), elemen HTML seperti `<article>` atau `<div>` selalu bertumpuk ke bawah. Dengan **CSS Flexbox**, Anda cukup memberi `display: flex;` pada **pembungkusnya (parent)**, lalu seluruh anak di dalamnya otomatis berjajar ke samping!

```mermaid:cara-kerja-flexbox
flowchart LR
    A["Pembungkus / Parent (display: flex)"] --> B["Item 1"]
    A --> C["Item 2"]
    A --> D["Item 3"]
```

### 6 Properti Inti Flexbox yang Kita Pakai Hari Ini

| Properti CSS | Fungsi Sederhana | Nilai Favorit |
| :--- | :--- | :--- |
| `display: flex;` | Mengaktifkan Flexbox di elemen pembungkus (parent) | `flex` |
| `justify-content` | Mengatur posisi anak secara **horizontal** (kiri–kanan) | `flex-start`, `center`, `space-between`, `space-around` |
| `align-items` | Mengatur posisi anak secara **vertikal** (atas–bawah) | `center`, `stretch`, `flex-start` |
| `gap` | Jarak kosong seragam antar item | `12px`, `20px`, `24px` |
| `flex-wrap` | Mengizinkan item turun ke baris baru jika layar sempit | `wrap` |
| `flex-direction` | Arah susunan item (mendatar atau menurun) | `row`, `column` |

> [!PERHATIAN] Jangan Sampai Terbalik!
> `display: flex;`, `justify-content`, `align-items`, `gap`, dan `flex-wrap` **selalu dipasang di elemen pembungkus (parent)**, bukan di elemen anaknya.

### File Starter di Live Playground
Saat membuka **Live Playground**, 2 file starter berikut sudah siap dalam kondisi masih kosong:

```html:index.html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>WebClub Ilkom — Praktik Flexbox Pertemuan 10</title>
  <link rel="stylesheet" href="styles.css" />
</head>
<body>
  <!-- LANGKAH 2: Ketik Navbar di bawah baris ini -->

  <main>
    <!-- LANGKAH 3: Ketik Hero Banner & Daftar Kartu di bawah baris ini -->

    <!-- LANGKAH 4: Ketik Baris Statistik di bawah baris ini -->

  </main>

  <!-- LANGKAH 4B: Ketik Footer di bawah baris ini -->

</body>
</html>
```

```css:styles.css
/* Reset dasar */
* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: 'Segoe UI', system-ui, -apple-system, sans-serif;
  background-color: #f5f6f1;
  color: #112420;
  line-height: 1.6;
}

.container {
  max-width: 960px;
  margin: 0 auto;
  padding: 0 20px;
}

/* LANGKAH 5: Mulai ketik kode CSS Flexbox Anda di bawah baris ini */
```

---

## Langkah 2 - Mengetik Struktur Navbar (`index.html`)

Buka tab **`index.html`**. Tepat di bawah komentar `<!-- LANGKAH 2: ... -->`, ketik kerangka navigasi atas yang terdiri dari Logo, 3 Link Menu, dan 1 Tombol Aksi:

```html
  <header class="navbar-wrapper">
    <nav class="navbar container">
      <a href="#beranda" class="brand">
        <span class="brand-badge">WC</span>
        <span class="brand-name">WebClub Ilkom</span>
      </a>

      <ul class="nav-links">
        <li><a href="#program">Program</a></li>
        <li><a href="#statistik">Statistik</a></li>
        <li><a href="#kontak">Kontak</a></li>
      </ul>

      <a href="#program" class="btn btn-primary btn-sm">Gabung Kelas</a>
    </nav>
  </header>
```

> [!TIP] Cek Hasil Preview Langkah 2
> Di layar Preview kanan, teks logo, 3 menu berpoin, dan link "Gabung Kelas" muncul bertumpuk ke bawah (karena Flexbox-nya belum kita ketik di CSS).

---

## Langkah 3 - Mengetik Hero Banner & 3 Kartu Program (`index.html`)

Masih di tab **`index.html`**, tepat di bawah komentar `<!-- LANGKAH 3: ... -->` (di dalam `<main>`), ketik 2 blok berikut:

**3A. Bagian Hero Banner:**

```html
    <section id="beranda" class="hero">
      <div class="container hero-inner">
        <span class="hero-pill">Pertemuan 10 · Praktik CSS Flexbox</span>
        <h1 class="hero-title">Belajar Membangun Layout Web Rapi &amp; Modern</h1>
        <p class="hero-subtitle">
          Komunitas belajar mahasiswa untuk berlatih HTML, CSS Flexbox, dan
          desain antarmuka secara kolaboratif setiap pekan.
        </p>
        <div class="hero-actions">
          <a href="#program" class="btn btn-primary">Lihat Program</a>
          <a href="#statistik" class="btn btn-outline">Tentang Komunitas</a>
        </div>
      </div>
    </section>
```

**3B. Bagian Deretan 3 Kartu Program (`card-row`):**

```html
    <section id="program" class="section container">
      <div class="section-header">
        <h2 class="section-title">Program Belajar Pilihan</h2>
        <p class="section-desc">Tiga kegiatan utama yang disusun sejajar dengan Flexbox.</p>
      </div>

      <div class="card-row">
        <article class="card">
          <span class="card-tag">Dasar</span>
          <h3 class="card-title">Kelas HTML &amp; CSS Dasar</h3>
          <p class="card-text">
            Berlatih menulis struktur HTML rapi, memilih warna, tipografi, dan mengatur jarak.
          </p>
          <div class="card-footer">
            <span class="card-meta">Rabu · 16.00 WITA</span>
            <a href="#kontak" class="card-link">Daftar &rarr;</a>
          </div>
        </article>

        <article class="card">
          <span class="card-tag tag-gold">Populer</span>
          <h3 class="card-title">Workshop Layout Flexbox</h3>
          <p class="card-text">
            Menata navbar, deretan kartu, dan footer agar sejajar rapi di berbagai ukuran layar.
          </p>
          <div class="card-footer">
            <span class="card-meta">Jumat · 15.30 WITA</span>
            <a href="#kontak" class="card-link">Daftar &rarr;</a>
          </div>
        </article>

        <article class="card">
          <span class="card-tag">Studi Kasus</span>
          <h3 class="card-title">Bedah Desain Landing Page</h3>
          <p class="card-text">
            Membangun halaman website profil komunitas atau UMKM dari nol hingga siap tayang.
          </p>
          <div class="card-footer">
            <span class="card-meta">Sabtu · 09.30 WITA</span>
            <a href="#kontak" class="card-link">Daftar &rarr;</a>
          </div>
        </article>
      </div>
    </section>
```

> [!TIP] Cek Hasil Preview Langkah 3
> Sekarang Hero Banner dan 3 kartu program sudah muncul semua di Preview, masih bertumpuk vertikal dari atas ke bawah.

---

## Langkah 4 - Mengetik Baris Statistik & Footer (`index.html`)

Masih di tab **`index.html`**, lengkapi 2 bagian terakhir kerangka HTML:

**4A.** Di bawah `<!-- LANGKAH 4: ... -->` (di dalam `<main>`):

```html
    <section id="statistik" class="container">
      <div class="stats-bar">
        <div class="stat-item">
          <span class="stat-number">120+</span>
          <span class="stat-label">Anggota Aktif</span>
        </div>
        <div class="stat-item">
          <span class="stat-number">12</span>
          <span class="stat-label">Sesi Praktik / Semester</span>
        </div>
        <div class="stat-item">
          <span class="stat-number">100%</span>
          <span class="stat-label">Langsung Praktik Kode</span>
        </div>
      </div>
    </section>
```

**4B.** Di bawah `<!-- LANGKAH 4B: ... -->` (setelah penutup `</main>`):

```html
  <footer id="kontak" class="site-footer">
    <div class="container footer-inner">
      <p class="footer-copy">&copy; 2026 WebClub Ilkom · Praktik Pertemuan 10</p>
      <div class="footer-links">
        <a href="#beranda">Beranda</a>
        <a href="#program">Program</a>
        <a href="#statistik">Statistik</a>
      </div>
    </div>
  </footer>
```

> [!TIP] Cek Hasil Preview Langkah 4
> Seluruh isi halaman sudah lengkap! Sekarang saatnya merasakan keajaiban **CSS Flexbox** di `styles.css`.

---

## Langkah 5 - Menata Navbar dengan Flexbox (`styles.css`)

Klik tab **`styles.css`**. Di bawah komentar `/* LANGKAH 5: ... */`, ketik kode CSS untuk menyusun Logo di kiri, Menu di tengah, dan Tombol di kanan secara otomatis:

```css
/* Navbar dengan Flexbox */
.navbar-wrapper {
  background-color: #0e4d45;
  color: #ffffff;
  padding: 14px 0;
}

.navbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  color: #ffffff;
  font-weight: 700;
  font-size: 16px;
}

.brand-badge {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background-color: #f5d87e;
  color: #112420;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 800;
}

.nav-links {
  list-style: none;
  display: flex;
  align-items: center;
  gap: 24px;
}

.nav-links a {
  text-decoration: none;
  color: #d6ebe5;
  font-size: 14px;
  font-weight: 500;
}

.nav-links a:hover {
  color: #ffffff;
}
```

> [!TIP] Cek Hasil Preview Langkah 5
> Seketika bagian atas halaman berubah menjadi **Navbar hijau modern** dengan logo di kiri, 3 menu sejajar di tengah, dan tombol di kanan!

---

## Langkah 6 - Menata Tombol & Hero Banner (`styles.css`)

Di bagian paling bawah **`styles.css`**, tambahkan gaya tombol dan bagian Hero (perhatikan `.hero-actions` memakai `display: flex; justify-content: center;`):

```css
/* Tombol Reusable */
.btn {
  display: inline-block;
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
  padding: 11px 22px;
  border-radius: 999px;
  transition: background-color 0.2s ease, transform 0.15s ease;
}

.btn:hover {
  transform: translateY(-2px);
}

.btn-sm {
  padding: 8px 16px;
  font-size: 13px;
}

.btn-primary {
  background-color: #f5d87e;
  color: #112420;
}

.btn-outline {
  color: #0e4d45;
  border: 1.5px solid #0e4d45;
}

/* Hero Banner */
.hero {
  padding: 48px 0 36px;
  text-align: center;
}

.hero-inner {
  max-width: 680px;
}

.hero-pill {
  display: inline-block;
  background-color: #e6f0ed;
  color: #0e4d45;
  font-size: 12px;
  font-weight: 600;
  padding: 6px 14px;
  border-radius: 999px;
  margin-bottom: 14px;
}

.hero-title {
  font-size: 28px;
  line-height: 1.25;
  color: #0b2b26;
  margin-bottom: 12px;
}

.hero-subtitle {
  font-size: 15px;
  color: #475569;
  margin-bottom: 22px;
}

.hero-actions {
  display: flex;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
}
```

> [!TIP] Cek Hasil Preview Langkah 6
> Bagian Hero sekarang terpusat rapi di tengah layar, dan kedua tombol (*Lihat Program* & *Tentang Komunitas*) duduk sejajar dengan jarak `12px`.

---

## Langkah 7 - Menyusun 3 Kartu Sejajar dengan Flexbox (`styles.css`)

Di bagian paling bawah **`styles.css`**, tambahkan 2 blok pendek untuk menata `.card-row` (pembungkus 3 kartu) dan isi di dalam `.card`:

**7A. Pembungkus Baris Kartu & Wadah Kartu:**

```css
/* Bagian Daftar Kartu */
.section {
  padding: 12px 20px 38px;
}

.section-header {
  text-align: center;
  margin-bottom: 24px;
}

.section-title {
  font-size: 22px;
  color: #0b2b26;
  margin-bottom: 6px;
}

.section-desc {
  font-size: 14px;
  color: #64748b;
}

.card-row {
  display: flex;
  flex-direction: row;
  flex-wrap: wrap;
  gap: 20px;
}

.card {
  flex: 1 1 260px;
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 20px;
  padding: 22px;
  box-shadow: 0 8px 24px rgba(17, 36, 32, 0.05);
  display: flex;
  flex-direction: column;
}
```

**7B. Isi di Dalam Kartu & Footer Kartu Rata Bawah (`margin-top: auto`):**

```css
.card-tag {
  align-self: flex-start;
  background-color: #ecf2f0;
  color: #0e4d45;
  font-size: 11px;
  font-weight: 700;
  padding: 4px 10px;
  border-radius: 999px;
  margin-bottom: 12px;
}

.tag-gold {
  background-color: #fef3c7;
  color: #92400e;
}

.card-title {
  font-size: 17px;
  color: #0b2b26;
  margin-bottom: 8px;
}

.card-text {
  font-size: 14px;
  color: #475569;
  margin-bottom: 18px;
}

.card-footer {
  margin-top: auto;
  padding-top: 14px;
  border-top: 1px solid #eef2ef;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-meta {
  font-size: 12px;
  color: #64748b;
}

.card-link {
  text-decoration: none;
  font-size: 13px;
  font-weight: 700;
  color: #0e4d45;
}
```

> [!TIP] Cek Hasil Preview Langkah 7
> Ketiga kartu kini berjajar rapi ke samping! Coba sempitkan panel Preview kanan: karena ada `flex-wrap: wrap;` dan `flex: 1 1 260px;`, kartu otomatis turun ke baris bawah tanpa terpotong!

---

## Langkah 8 - Menata Baris Statistik & Footer (`styles.css`)

Tambahkan kode terakhir ini di bagian paling bawah **`styles.css`**:

```css
/* Baris Statistik */
.stats-bar {
  background-color: #0e4d45;
  color: #ffffff;
  border-radius: 20px;
  padding: 26px 20px;
  margin-bottom: 40px;
  display: flex;
  justify-content: space-around;
  flex-wrap: wrap;
  gap: 20px;
  text-align: center;
}

.stat-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.stat-number {
  font-size: 28px;
  font-weight: 800;
  color: #f5d87e;
}

.stat-label {
  font-size: 13px;
  color: #d6ebe5;
}

/* Footer Halaman */
.site-footer {
  background-color: #ffffff;
  border-top: 1px solid #e7ece9;
  padding: 20px 0;
}

.footer-inner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.footer-copy {
  font-size: 13px;
  color: #64748b;
}

.footer-links {
  display: flex;
  gap: 18px;
}

.footer-links a {
  text-decoration: none;
  font-size: 13px;
  color: #0e4d45;
  font-weight: 600;
}
```

> [!TIP] Cek Hasil Akhir Langkah 8
> Halaman Flexbox Anda sudah utuh dari Navbar, Hero, 3 Kartu Program, Baris Statistik, hingga Footer!

---

## Langkah 9 - Eksperimen & Tantangan Modifikasi Mandiri (Unik per Mahasiswa)

> [!PENTING] Aturan Karya Unik — Tidak Boleh Sama dengan Teman Lain!
> Setiap mahasiswa wajib memodifikasi halaman Flexbox yang baru dibuat sesuai **kombinasi NIM dan ide tema pribadi Anda** agar tidak ada dua mahasiswa yang memiliki tampilan maupun isi yang sama.

### 1. Identitas & Footer Asli Wajib Tampil (`index.html`)
- Ubah teks `.hero-pill` menjadi: `Pertemuan 10 · [Nama Lengkap Anda] ([NIM Anda])`.
- Ubah teks `.footer-copy` menjadi: `© 2026 [Nama Brand Anda] · Dibuat oleh [Nama Lengkap] ([NIM])`.

### 2. Eksperimen Langsung Properti Flexbox (`styles.css`)
- Cari `.card-row` (tekan `Ctrl+F` / `Cmd+F`), coba ubah sementara `flex-direction: row;` menjadi `column` lalu `row-reverse` untuk melihat perubahannya, kemudian kembalikan ke `row`.
- Coba ubah sementara `gap: 20px;` menjadi `gap: 4px;` lalu kembalikan ke `20px`.

### 3. Tema Website & Isi 4 Kartu Mengikuti Digit ke-2 dari Belakang NIM (`index.html`)
Ganti nama brand di Navbar, judul Hero, dan **tambahkan 1 kartu ke-4** di dalam `.card-row` (total menjadi **4 kartu**) dengan topik asli buatan sendiri mengikuti **angka kedua dari belakang NIM Anda**:
- **Angka 0 atau 5:** Website **Kafe / Kedai Kopi Lokal** (4 menu minuman/makanan andalan + harga).
- **Angka 1 atau 6:** Website **Komunitas / UKM Kampus** (4 program kerja atau kelas rutin).
- **Angka 2 atau 7:** Website **Kursus / Bimbel Online** (4 kelas kursus unggulan + jadwal).
- **Angka 3 atau 8:** Website **Jasa Kreatif / Desain & Fotografi** (4 paket layanan + estimasi).
- **Angka 4 atau 9:** Website **Wisata / Kuliner Daerah Asal Anda** (4 rekomendasi destinasi atau makanan khas).

### 4. Warna Tema Utama Wajib Mengikuti Digit Terakhir NIM (`styles.css`)
Tekan `Ctrl+F` / `Cmd+F`, cari `#0e4d45`, lalu ganti **seluruhnya** sesuai **angka terakhir NIM Anda**:

| Digit Terakhir NIM | Nama Warna Tema | Kode Warna Hex |
| :---: | :--- | :--- |
| **0** | Biru Navy | `#1e3a8a` |
| **1** | Ungu Royal | `#5b21b6` |
| **2** | Merah Marun | `#881337` |
| **3** | Hijau Teal | `#115e59` |
| **4** | Cokelat Kopi | `#78350f` |
| **5** | Hijau Zaitun | `#365314` |
| **6** | Biru Laut Gelap | `#075985` |
| **7** | Indigo Gelap | `#312e81` |
| **8** | Abu Slate Gelap | `#1e293b` |
| **9** | Magenta Gelap | `#701a75` |

### 5. Variasi Statistik & Susunan Navbar Mengikuti NIM Genap / Ganjil (`index.html` & `styles.css`)
- **NIM Genap (0, 2, 4, 6, 8):** Tambahkan **1 item statistik ke-4** di `.stats-bar` (total 4 statistik), dan biarkan `.navbar` memakai `justify-content: space-between;`.
- **NIM Ganjil (1, 3, 5, 7, 9):** Tambahkan **1 item statistik ke-4** di `.stats-bar` dengan `justify-content: space-between;` (bukan `space-around`), serta ubah `.card` menjadi `border-radius: 12px;`.

> [!PERHATIAN] Pemeriksaan Keaslian Karya
> Kombinasi **Tema Brand (digit ke-2 NIM) + Warna Tema (digit terakhir NIM) + 4 Kartu Buatan Sendiri + Identitas NIM** memastikan setiap mahasiswa memiliki karya Flexbox yang unik. Pastikan semua sesuai NIM Anda sebelum mengerjakan **Mini Kuis**!

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Agar 3 kartu di dalam <div class=\"card-row\"> berjajar ke samping menggunakan Flexbox, di elemen mana properti display: flex; harus dipasang?",
    "options": [
      {
        "key": "a",
        "text": "Di elemen pembungkusnya (.card-row)"
      },
      {
        "key": "b",
        "text": "Hanya di tag <body>"
      },
      {
        "key": "c",
        "text": "Di setiap tag paragraf <p> di dalam kartu"
      },
      {
        "key": "d",
        "text": "Di tag <title> pada bagian <head>"
      }
    ],
    "correct_key": "a",
    "explanation": "Aturan utama Flexbox: display: flex selalu dipasang di elemen pembungkus (parent/container) agar seluruh anak di dalamnya berjajar otomatis."
  },
  {
    "question_text": "Properti CSS Flexbox apa yang digunakan pada .navbar untuk mendorong logo ke paling kiri, menu di tengah, dan tombol ke paling kanan?",
    "options": [
      {
        "key": "a",
        "text": "justify-content: space-between;"
      },
      {
        "key": "b",
        "text": "border-radius: 999px;"
      },
      {
        "key": "c",
        "text": "font-weight: 700;"
      },
      {
        "key": "d",
        "text": "text-align: justify;"
      }
    ],
    "correct_key": "a",
    "explanation": "justify-content mengatur posisi horizontal item di dalam Flex Container, dan nilai space-between membagi ruang kosong sehingga item ujung menempel kiri dan kanan."
  },
  {
    "question_text": "Apa fungsi dari menambahkan flex-wrap: wrap; pada pembungkus kartu (.card-row)?",
    "options": [
      {
        "key": "a",
        "text": "Mengubah warna kartu menjadi gelap otomatis"
      },
      {
        "key": "b",
        "text": "Mengizinkan kartu turun ke baris baru secara otomatis jika lebar layar tidak cukup"
      },
      {
        "key": "c",
        "text": "Menghapus jarak antar kartu"
      },
      {
        "key": "d",
        "text": "Membuat kartu menghilang di layar HP"
      }
    ],
    "correct_key": "b",
    "explanation": "Tanpa flex-wrap: wrap, Flexbox akan memaksa semua kartu berdesakan di satu baris. Dengan wrap, kartu yang tidak muat akan turun rapi ke baris berikutnya."
  }
]
-->
