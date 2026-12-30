<!-- LABWEB_LESSON: p9-html-css-kartu-profil -->

> [!TUJUAN] Tujuan Belajar Pertemuan 9
> Setelah menyelesaikan praktik mengetik kode tahap demi tahap di **Live Playground**, Anda mampu:
> 1. Memahami peran **HTML** (kerangka isi halaman) dan **CSS** (pengatur warna, huruf, jarak, dan tampilan).
> 2. Menulis struktur HTML yang rapi dari awal menggunakan tag `<main>`, `<article>`, `<header>`, `<section>`, `<h1>`, `<h2>`, `<p>`, `<ul>`, `<li>`, `<a>`, dan `<footer>`.
> 3. Membedakan **`padding`** (jarak di dalam kotak) dan **`margin`** (jarak di luar kotak) secara langsung pada elemen yang Anda buat sendiri.
> 4. Membangun halaman **Kartu Profil Mahasiswa** yang rapi, berada di tengah layar, dan memiliki tombol interaktif (`:hover`).

> [!TIP] Aturan Praktik Step-by-Step di Live Playground
> Di modul ini, kode di **Live Playground sengaja dimulai dari file starter yang masih kosong** agar Anda benar-benar mengetik sendiri tahap demi tahap dan melihat perubahannya sedikit demi sedikit:
> 1. Klik tombol kuning **Live Playground** di kanan atas halaman ini (terbuka di **tab baru**).
> 2. Letakkan tab **Modul** di sebelah kiri (atau buka bergantian) dan tab **Live Playground** di sebelah kanan.
> 3. Ikuti **Langkah 2 sampai Langkah 8** secara berurutan. Setiap selesai mengetik satu langkah, **amati perubahan di layar Preview kanan** sebelum lanjut ke langkah berikutnya.
> 4. Gunakan **`Ctrl+F` / `Cmd+F`** di dalam editor jika ingin mencari kode tertentu, dan tombol **Reset** jika ingin mengulang dari file starter awal.

---

## Langkah 1 - Mengenal HTML, CSS, dan File Starter

Bayangkan sebuah halaman web seperti **sebuah rumah**:
- **HTML (*HyperText Markup Language*)** adalah **kerangka dan isi bangunannya**: judul, paragraf, daftar, dan tombol. Tanpa CSS, halaman web tampil polos hitam-putih.
- **CSS (*Cascading Style Sheets*)** adalah **cat tembok dan dekorasinya**: warna latar, jenis huruf, jarak, sudut melengkung, hingga bayangan kartu.

```mermaid:hubungan-html-css
flowchart LR
    A["index.html (Isi & Kerangka)"] --> C["Browser Menggabungkan"]
    B["styles.css (Warna, Jarak & Layout)"] --> C
    C --> D["Kartu Profil Rapi di Layar"]
```

### Tag HTML yang Akan Kita Ketik Hari Ini

| Tag HTML | Fungsi Sederhana |
| :--- | :--- |
| `<main>` & `<article>` | Pembungkus isi utama dan pembungkus kartu profil |
| `<header>` & `<footer>` | Bagian atas (kepala) dan bagian bawah (kaki) kartu |
| `<h1>`, `<h2>`, `<p>` | Judul utama, subjudul bagian, dan paragraf teks |
| `<ul>` & `<li>` | Daftar berpoin (*unordered list*) untuk keahlian |
| `<a>` | Tautan yang nanti kita ubah tampilannya menjadi tombol |

### File Starter di Live Playground
Saat Anda membuka **Live Playground**, 2 file dasar berikut sudah disiapkan dalam kondisi **masih kosong** dan saling terhubung melalui `<link rel="stylesheet" href="styles.css" />`:

```html:index.html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Kartu Profil Mahasiswa — Pertemuan 9</title>
  <link rel="stylesheet" href="styles.css" />
</head>
<body>
  <main class="container">
    <!-- LANGKAH 2: Mulai ketik kode kartu profil Anda di bawah baris ini -->

  </main>
</body>
</html>
```

```css:styles.css
/* Reset dasar agar jarak bawaan browser rapi */
* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

/* LANGKAH 5: Mulai ketik kode CSS Anda di bawah baris ini */
```

> [!PERHATIAN] Layar Preview Masih Kosong? Itu Normal!
> Karena `index.html` belum memiliki isi di dalam `<main class="container">`, layar Preview di sebelah kanan masih putih kosong. Mari kita isi pelan-pelan mulai dari **Langkah 2**!

---

## Langkah 2 - Mengetik Bagian Atas Kartu (`index.html`)

Buka tab **`index.html`** di Live Playground. Di bawah baris komentar `<!-- LANGKAH 2: ... -->` (di dalam `<main class="container">`), ketik kode pembungkus kartu dan bagian atas (*header*) berikut:

```html
    <article class="profile-card">
      <!-- Bagian Atas Kartu -->
      <header class="card-header">
        <div class="avatar">RD</div>
        <h1 class="name">Rahmat Dani</h1>
        <p class="role">Mahasiswa Ilmu Komputer · Angkatan 2024</p>
        <span class="badge-status">Aktif Belajar Web</span>
      </header>

      <!-- LANGKAH 3: Ketik isi kartu di bawah baris ini -->

    </article>
```

> [!TIP] Cek Hasil Preview Langkah 2
> Di layar Preview kanan, Anda akan melihat teks **RD**, **Rahmat Dani**, **Mahasiswa Ilmu Komputer · Angkatan 2024**, dan **Aktif Belajar Web** muncul polos hitam-putih di pojok kiri atas. Anda boleh langsung mengganti `RD` dan `Rahmat Dani` dengan inisial serta nama Anda sendiri!

---

## Langkah 3 - Mengetik Tentang Saya & Daftar Keahlian (`index.html`)

Masih di tab **`index.html`**. Tepat di bawah komentar `<!-- LANGKAH 3: ... -->` (masih di dalam `<article class="profile-card">`), ketik bagian isi utama kartu (`card-body`) yang berisi bio singkat dan daftar keahlian:

```html
      <!-- Isi Utama Kartu -->
      <div class="card-body">
        <section class="section">
          <h2 class="section-title">Tentang Saya</h2>
          <p class="bio">
            Halo! Saya mahasiswa Program Studi Ilmu Komputer yang sedang mendalami
            desain tampilan website menggunakan HTML dan CSS. Saya senang membuat
            halaman web yang bersih, rapi, dan nyaman dibaca.
          </p>
        </section>

        <section class="section">
          <h2 class="section-title">Keahlian &amp; Minat</h2>
          <ul class="skills-list">
            <li class="skill-chip">HTML5 Semantik</li>
            <li class="skill-chip">CSS Styling</li>
            <li class="skill-chip">Desain UI Dasar</li>
            <li class="skill-chip">Typography</li>
          </ul>
        </section>

        <!-- LANGKAH 4: Ketik kotak info & tombol aksi di bawah baris ini -->

      </div>
```

> [!TIP] Cek Hasil Preview Langkah 3
> Sekarang di Preview kanan sudah muncul subjudul **Tentang Saya**, paragraf perkenalan, subjudul **Keahlian & Minat**, dan daftar 4 keahlian dengan titik poin bawaan browser.

---

## Langkah 4 - Mengetik Kotak Info, Tombol Aksi & Footer (`index.html`)

Masih di tab **`index.html`**. Ada **2 bagian kecil** yang perlu Anda tambahkan untuk melengkapi kerangka HTML:

**4A.** Di bawah komentar `<!-- LANGKAH 4: ... -->` (di dalam `<div class="card-body">`), ketik kotak informasi singkat dan 2 tombol link:

```html
        <section class="section">
          <h2 class="section-title">Informasi Singkat</h2>
          <div class="info-box">
            <p><strong>Kampus:</strong> Program Studi Ilmu Komputer</p>
            <p><strong>Domisili:</strong> Indonesia</p>
            <p><strong>Target:</strong> Membangun website portofolio pribadi</p>
          </div>
        </section>

        <div class="actions">
          <a href="mailto:mahasiswa@kampus.ac.id" class="btn btn-primary">
            Hubungi via Email
          </a>
          <a href="#top" class="btn btn-secondary">
            Lihat Portofolio
          </a>
        </div>
```

**4B.** Tepat **di bawah penutup `</div>` milik `card-body`** (sebelum penutup `</article>`), ketik bagian footer kartu:

```html
      <!-- Bagian Bawah Kartu -->
      <footer class="card-footer">
        Dibuat dengan HTML &amp; CSS · Praktik Pertemuan 9
      </footer>
```

> [!TIP] Cek Hasil Preview Langkah 4
> Seluruh isi teks, daftar, tautan, dan footer sudah tampil lengkap — namun masih polos hitam-putih. Ini membuktikan peran **HTML** sebagai kerangka isi saja. Sekarang mari kita percantik tampilannya menggunakan **CSS**!

---

## Langkah 5 - Mengatur Latar Halaman & Kotak Kartu (`styles.css`)

Sebelum mengetik CSS, ingat konsep **Box Model** berikut:
- **`padding`** = jarak kosong **di dalam kotak** (agar teks tidak mepet ke garis tepi).
- **`margin`** = jarak kosong **di luar kotak** (khusus `margin: 0 auto;` membuat kotak otomatis berada **di tengah layar**).
- **`border-radius`** = membuat sudut kotak melengkung.
- **`box-shadow`** = memberi bayangan halus agar kartu terlihat mengambang.

Sekarang klik tab **`styles.css`** di Live Playground. Di bawah komentar `/* LANGKAH 5: ... */`, ketik kode berikut:

```css
/* Latar halaman & jenis huruf */
body {
  font-family: 'Segoe UI', system-ui, -apple-system, sans-serif;
  background-color: #f5f6f1;
  color: #112420;
  line-height: 1.6;
  padding: 36px 16px;
}

/* Pembungkus agar kartu berada di tengah */
.container {
  max-width: 540px;
  margin: 0 auto;
}

/* Wadah utama kartu profil */
.profile-card {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 24px;
  overflow: hidden;
  box-shadow: 0 12px 32px rgba(17, 36, 32, 0.08);
}
```

> [!TIP] Cek Hasil Preview Langkah 5
> Lihat perubahan drastisnya! Latar belakang berubah menjadi krem lembut, dan seluruh isi halaman kini dibungkus dalam **kartu putih bersudut melengkung** yang duduk rapi di tengah layar!

---

## Langkah 6 - Menghias Bagian Atas Kartu & Avatar Bulat (`styles.css`)

Masih di tab **`styles.css`**, tambahkan kode berikut di bagian paling bawah file. Kita bagi menjadi 2 blok pendek agar mudah diketik dan diamati:

**6A. Banner Hijau & Lingkaran Avatar:**

```css
/* Banner atas kartu */
.card-header {
  background-color: #0e4d45;
  color: #ffffff;
  text-align: center;
  padding: 36px 24px 28px;
}

/* Lingkaran inisial / avatar */
.avatar {
  width: 80px;
  height: 80px;
  margin: 0 auto 14px;
  border-radius: 50%;
  background-color: #f5d87e;
  color: #112420;
  font-size: 26px;
  font-weight: 700;
  line-height: 80px;
}
```

**6B. Nama, Jurusan & Badge Status:**

```css
.name {
  font-size: 24px;
  font-weight: 700;
  margin-bottom: 4px;
}

.role {
  font-size: 14px;
  color: #d6ebe5;
  margin-bottom: 14px;
}

.badge-status {
  display: inline-block;
  font-size: 12px;
  font-weight: 600;
  background-color: rgba(255, 255, 255, 0.16);
  color: #ffffff;
  padding: 5px 14px;
  border-radius: 999px;
}
```

> [!TIP] Cek Hasil Preview Langkah 6
> Bagian atas kartu sekarang berwarna hijau gelap elegan, lengkap dengan lingkaran avatar emas bulat sempurna (`border-radius: 50%`) dan badge pil transparan di bawah jurusan!

---

## Langkah 7 - Menata Isi Kartu, Chip Keahlian & Kotak Info (`styles.css`)

Masih di bagian paling bawah **`styles.css`**, tambahkan 2 blok pendek berikut:

**7A. Ruang Isi Kartu, Subjudul & Paragraf Bio:**

```css
/* Ruang dalam isi kartu */
.card-body {
  padding: 28px 28px 24px;
}

.section {
  margin-bottom: 24px;
}

.section-title {
  font-size: 13px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: #0e4d45;
  margin-bottom: 10px;
}

.bio {
  font-size: 14px;
  color: #475569;
}
```

**7B. Daftar Keahlian (Bentuk Pil) & Kotak Info:**

```css
/* Mengubah daftar berpoin menjadi label pil sejajar */
.skills-list {
  list-style: none;
}

.skill-chip {
  display: inline-block;
  background-color: #ecf2f0;
  color: #0e4d45;
  font-size: 13px;
  font-weight: 600;
  padding: 6px 14px;
  border-radius: 999px;
  margin: 0 6px 8px 0;
}

/* Kotak informasi singkat */
.info-box {
  background-color: #fafbf9;
  border: 1px solid #e7ece9;
  border-radius: 14px;
  padding: 16px 18px;
  font-size: 13px;
  color: #334155;
}

.info-box p + p {
  margin-top: 6px;
}
```

> [!TIP] Cek Hasil Preview Langkah 7
> Perhatikan bagaimana `list-style: none;` menghilangkan titik poin bawaan browser, lalu `display: inline-block;` dan `border-radius: 999px;` menyulap daftar keahlian menjadi label pil yang rapi!

---

## Langkah 8 - Mengetik Gaya Tombol (`:hover`) & Footer (`styles.css`)

Ini langkah terakhir untuk menyelesaikan kartu profil kita! Tambahkan kode berikut di bagian paling bawah **`styles.css`**:

```css
/* Tombol aksi & efek hover */
.actions {
  margin-top: 8px;
  text-align: center;
}

.btn {
  display: inline-block;
  text-decoration: none;
  font-size: 13px;
  font-weight: 600;
  padding: 11px 22px;
  border-radius: 999px;
  margin: 4px;
  transition: background-color 0.2s ease, transform 0.15s ease;
}

.btn:hover {
  transform: translateY(-2px);
}

.btn-primary {
  background-color: #0e4d45;
  color: #ffffff;
}

.btn-primary:hover {
  background-color: #0b3e38;
}

.btn-secondary {
  background-color: #ffffff;
  color: #0e4d45;
  border: 1.5px solid #0e4d45;
}

.btn-secondary:hover {
  background-color: #ecf2f0;
}

/* Footer di bagian bawah kartu */
.card-footer {
  text-align: center;
  font-size: 12px;
  color: #64748b;
  background-color: #fafbf9;
  border-top: 1px solid #eef2ef;
  padding: 14px 20px;
}
```

> [!TIP] Cek Hasil Akhir Langkah 8
> Selamat! Anda baru saja membangun halaman **Kartu Profil Modern** dari nol! Arahkan kursor mouse ke tombol **Hubungi via Email** dan **Lihat Portofolio** di Preview kanan untuk melihat efek `:hover` bekerja.

---

## Langkah 9 - Eksperimen & Tantangan Modifikasi Mandiri (Unik per Mahasiswa)

> [!PENTING] Aturan Karya Unik — Tidak Boleh Sama dengan Teman Lain!
> Setelah seluruh langkah di atas selesai dan tampil rapi, **setiap mahasiswa wajib memodifikasi kartu profilnya** mengikuti kombinasi **NIM dan data diri asli masing-masing** sehingga hasil setiap mahasiswa pasti berbeda satu sama lain.

### 1. Identitas Asli & NIM Wajib Tampil (`index.html`)
- Ganti inisial avatar, **Nama Lengkap asli**, kelas/angkatan, dan **tulis NIM lengkap Anda** di dalam `.badge-status` (contoh: `NIM 240101042 · Aktif Belajar Web`).
- Tulis **Bio "Tentang Saya"** minimal 2 kalimat asli buatan sendiri (ceritakan latar belakang dan alasan Anda tertarik belajar web).
- Ganti daftar `.skill-chip` menjadi **5 keahlian atau minat asli Anda** (tambahkan 1–2 `<li>` baru).
- Ubah teks `.card-footer` menjadi: `Dibuat oleh [Nama Lengkap Anda] ([NIM Anda]) · Pertemuan 9`.

### 2. Uji Eksperimen `padding` (`styles.css`)
- Tekan `Ctrl+F` / `Cmd+F`, cari `.card-body`, ubah sementara `padding: 28px 28px 24px;` menjadi `padding: 4px;` agar Anda melihat langsung efek teks mepet ke garis tepi, lalu kembalikan lagi ke `28px 28px 24px;`.

### 3. Warna Tema Wajib Mengikuti Digit Terakhir NIM (`styles.css`)
Tekan `Ctrl+F` / `Cmd+F`, cari kode warna `#0e4d45`, lalu ganti **seluruhnya** sesuai **angka terakhir NIM Anda** pada tabel berikut:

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

### 4. Bentuk Kartu & Avatar Mengikuti NIM Ganjil / Genap (`styles.css`)
- **NIM berakhiran GENAP (0, 2, 4, 6, 8):** ubah `.profile-card` menjadi `border-radius: 28px;` dan biarkan `.avatar` berbentuk **lingkaran** (`border-radius: 50%;`).
- **NIM berakhiran GANJIL (1, 3, 5, 7, 9):** ubah `.profile-card` menjadi `border-radius: 10px;` dan ubah `.avatar` menjadi **kotak bersudut tumpul** (`border-radius: 16px;`).

### 5. Bagian Tambahan Unik Mengikuti Digit ke-2 dari Belakang NIM (`index.html`)
Tambahkan **1 `<section class="section">` baru** tepat di bawah bagian *Informasi Singkat* sesuai **angka kedua dari belakang NIM Anda** (contoh: NIM `240101042` → angka kedua dari belakang adalah **`4`**):
- Angka **0 atau 5:** Buat bagian berjudul **Buku / Film Favorit Saya** (tulis 2 judul favorit + alasan singkat versi Anda).
- Angka **1 atau 6:** Buat bagian berjudul **Target Karier Impian** (tuliskan profesi yang ingin Anda tekuni setelah lulus).
- Angka **2 atau 7:** Buat bagian berjudul **Makanan & Tempat Favorit** (tulis 2 rekomendasi pribadi Anda).
- Angka **3 atau 8:** Buat bagian berjudul **Hobi & Aktivitas Akhir Pekan** (ceritakan kegiatan rutin favorit Anda).
- Angka **4 atau 9:** Buat bagian berjudul **Prinsip & Kutipan Penyemangat** (tuliskan 1 kutipan favorit beserta maknanya bagi Anda).

> [!PERHATIAN] Pemeriksaan Keaslian Karya
> Kombinasi **NIM + Warna Tema + Bentuk Sudut + Topik Bagian Tambahan + Narasi Bio** membuat hasil setiap mahasiswa pasti unik. Tidak boleh ada dua mahasiswa yang memiliki tampilan maupun isi teks yang sama persis. Pastikan semua detail di atas sudah sesuai NIM Anda sebelum lanjut ke **Mini Kuis**!

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Apa perbedaan utama antara properti padding dan margin dalam CSS?",
    "options": [
      {
        "key": "a",
        "text": "padding mengatur jarak di dalam kotak (antara isi dan garis tepi), sedangkan margin mengatur jarak di luar kotak antar elemen"
      },
      {
        "key": "b",
        "text": "padding mengatur warna latar, sedangkan margin mengatur ukuran huruf"
      },
      {
        "key": "c",
        "text": "padding hanya dipakai untuk teks, sedangkan margin hanya untuk gambar"
      },
      {
        "key": "d",
        "text": "Keduanya memiliki fungsi yang sama persis dan bisa ditukar kapan saja"
      }
    ],
    "correct_key": "a",
    "explanation": "padding memberi ruang lega di dalam elemen agar isi tidak mepet ke garis tepi, sedangkan margin memberi jarak di luar elemen terhadap elemen lainnya."
  },
  {
    "question_text": "Properti CSS manakah yang digunakan untuk membuat sudut sebuah kartu atau tombol menjadi melengkung halus?",
    "options": [
      {
        "key": "a",
        "text": "box-shadow"
      },
      {
        "key": "b",
        "text": "border-radius"
      },
      {
        "key": "c",
        "text": "line-height"
      },
      {
        "key": "d",
        "text": "text-align"
      }
    ],
    "correct_key": "b",
    "explanation": "border-radius mengatur kelengkungan sudut elemen (misalnya 16px untuk kartu atau 999px untuk tombol berbentuk pil/bulat penuh)."
  },
  {
    "question_text": "Bagaimana cara menengahkan sebuah pembungkus kartu yang memiliki max-width: 540px agar berada persis di tengah halaman secara horizontal?",
    "options": [
      {
        "key": "a",
        "text": "padding: 0 auto;"
      },
      {
        "key": "b",
        "text": "color: center;"
      },
      {
        "key": "c",
        "text": "margin: 0 auto;"
      },
      {
        "key": "d",
        "text": "border: auto;"
      }
    ],
    "correct_key": "c",
    "explanation": "margin: 0 auto; membuat browser membagi ruang kosong di kiri dan kanan secara sama rata sehingga kotak berada tepat di tengah halaman."
  }
]
-->
