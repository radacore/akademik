<!-- LABWEB_LESSON: p12-landing-page-form -->

> [!TUJUAN] Tujuan Belajar Pertemuan 12
> Setelah menyelesaikan praktik mengetik kode tahap demi tahap di **Live Playground**, Anda mampu:
> 1. Menyusun struktur **Landing Page** yang lengkap: Navbar, Hero 2 Kolom, Bagian Keunggulan, Formulir Pendaftaran / Kontak, dan Footer.
> 2. Membuat formulir HTML yang benar dan ramah pengguna menggunakan `<form>`, `<label>`, `<input>`, `<select>`, `<textarea>`, atribut `required`, dan `<button type="submit">`.
> 3. Menghias input formulir agar bersih, lega, dan memiliki efek sorotan saat diklik (`:focus`).
> 4. Menggabungkan **Flexbox** dan **CSS Grid** secara harmonis dalam satu halaman web responsif.

> [!TIP] Aturan Praktik Step-by-Step di Live Playground
> Di modul ini, **Live Playground dimulai dari file starter kosong** agar Anda mengetik setiap bagian Landing Page dan Form secara bertahap:
> 1. Klik tombol kuning **Live Playground** di kanan atas halaman ini (terbuka di **tab baru**).
> 2. Ketik setiap blok kode secara berurutan dari **Langkah 2 sampai Langkah 7**.
> 3. Coba klik ke dalam kolom input dan klik tombol kirim tanpa mengisi nama untuk melihat validasi bawaan HTML (`required`) bekerja otomatis!

---

## Langkah 1 - Mengenal Elemen Form HTML & File Starter

Hampir semua website bisnis, UMKM, maupun pendaftaran acara kampus membutuhkan **Formulir (Form)** agar pengunjung bisa mendaftar atau mengirim pesan. Berikut 5 tag utama pembuat form yang rapi:

| Tag HTML | Fungsi Sederhana | Contoh Pemakaian |
| :--- | :--- | :--- |
| `<form>` | Pembungkus seluruh elemen formulir | `<form class="contact-form">` |
| `<label>` | Keterangan di atas kotak isian (wajib ada agar jelas) | `<label for="nama">Nama Lengkap</label>` |
| `<input>` | Kotak isian 1 baris (teks, email, nomor, dll.) | `<input type="email" required />` |
| `<select>` & `<option>` | Daftar pilihan dropdown | Pilihan kategori / sesi acara |
| `<textarea>` | Kotak teks multi-baris untuk pesan panjang | Pesan, pertanyaan, atau catatan |

```mermaid:struktur-landing-page
flowchart LR
    A["Navbar"] --> B["Hero 2 Kolom"]
    B --> C["3 Kartu Keunggulan"]
    C --> D["Form Pendaftaran / Kontak"]
    D --> E["Footer"]
```

### File Starter di Live Playground
Saat membuka **Live Playground**, 2 file starter berikut sudah siap:

```html:index.html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Landing Page &amp; Form — Pertemuan 12</title>
  <link rel="stylesheet" href="styles.css" />
</head>
<body>
  <!-- LANGKAH 2: Ketik Navbar & Hero 2 Kolom di bawah baris ini -->

  <main>
    <!-- LANGKAH 3: Ketik Bagian Keunggulan (3 Kartu) di bawah baris ini -->

    <!-- LANGKAH 4: Ketik Bagian Form Pendaftaran di bawah baris ini -->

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
  max-width: 980px;
  margin: 0 auto;
  padding: 0 20px;
}

/* LANGKAH 5: Mulai ketik kode CSS Landing Page & Form di bawah baris ini */
```

---

## Langkah 2 - Mengetik Navbar & Hero 2 Kolom (`index.html`)

Buka tab **`index.html`**. Tepat di bawah komentar `<!-- LANGKAH 2: ... -->`, ketik bagian Navbar dan Hero 2 Kolom (teks pengenalan di kiri, kartu info jadwal di kanan):

```html
  <header class="topbar">
    <div class="container topbar-inner">
      <a href="#" class="logo">TechDay Kampus</a>
      <nav class="menu">
        <a href="#keunggulan">Keunggulan</a>
        <a href="#daftar" class="btn-nav">Daftar Sekarang</a>
      </nav>
    </div>
  </header>

  <section class="hero">
    <div class="container hero-grid">
      <div>
        <span class="pill">Pertemuan 12 · Landing Page &amp; Form</span>
        <h1 class="hero-title">Seminar &amp; Workshop Desain Web Modern 2026</h1>
        <p class="hero-desc">
          Pelajari cara membangun tampilan website profesional dari nol bersama praktisi
          dan komunitas mahasiswa Ilmu Komputer. Terbuka untuk semua angkatan!
        </p>
        <a href="#daftar" class="btn-primary">Isi Formulir Pendaftaran &rarr;</a>
      </div>

      <aside class="hero-card">
        <h2 class="hero-card-title">Ringkasan Acara</h2>
        <ul class="event-list">
          <li><strong>Tanggal:</strong> Sabtu, 18 April 2026</li>
          <li><strong>Waktu:</strong> 09.00 – 14.00 WITA</li>
          <li><strong>Lokasi:</strong> Aula Gedung Fasilkom</li>
          <li><strong>Biaya:</strong> Gratis (Termasuk E-Sertifikat)</li>
        </ul>
      </aside>
    </div>
  </section>
```

> [!TIP] Cek Hasil Preview Langkah 2
> Bagian header, judul acara, dan ringkasan acara sudah muncul di Preview.

---

## Langkah 3 - Mengetik 3 Kartu Keunggulan (`index.html`)

Masih di tab **`index.html`**, di bawah komentar `<!-- LANGKAH 3: ... -->` (di dalam `<main>`), ketik 3 kartu keunggulan acara:

```html
    <section id="keunggulan" class="section container">
      <h2 class="section-title">Mengapa Wajib Ikut Acara Ini?</h2>
      <div class="feature-grid">
        <article class="feature-card">
          <span class="feature-num">01</span>
          <h3>100% Praktik Langsung</h3>
          <p>Setiap peserta langsung membangun halaman web nyata bersama mentor di kelas.</p>
        </article>

        <article class="feature-card">
          <span class="feature-num">02</span>
          <h3>Materi Ramah Pemula</h3>
          <p>Disusun bertahap dari dasar HTML, CSS Layout, hingga siap dipublikasikan.</p>
        </article>

        <article class="feature-card">
          <span class="feature-num">03</span>
          <h3>Sertifikat &amp; Portofolio</h3>
          <p>Pulang membawa karya website pribadi yang siap dipajang di CV atau portofolio.</p>
        </article>
      </div>
    </section>
```

---

## Langkah 4 - Mengetik Formulir Pendaftaran & Footer (`index.html`)

**4A.** Di bawah komentar `<!-- LANGKAH 4: ... -->` (di dalam `<main>`), ketik kartu formulir lengkap dengan `<label>`, `<input>`, `<select>`, `<textarea>`, dan `<button>`:

```html
    <section id="daftar" class="section container">
      <div class="form-wrapper">
        <div class="form-header">
          <h2>Formulir Pendaftaran Peserta</h2>
          <p>Lengkapi data di bawah ini dengan benar untuk mengamankan kursi Anda.</p>
        </div>

        <form class="contact-form" action="#daftar">
          <div class="form-row">
            <div class="form-group">
              <label for="nama">Nama Lengkap *</label>
              <input
                id="nama"
                type="text"
                placeholder="Contoh: Rahmat Dani"
                required
              />
            </div>

            <div class="form-group">
              <label for="email">Alamat Email *</label>
              <input
                id="email"
                type="email"
                placeholder="nama@kampus.ac.id"
                required
              />
            </div>
          </div>

          <div class="form-row">
            <div class="form-group">
              <label for="nim">NIM / ID Peserta *</label>
              <input
                id="nim"
                type="text"
                placeholder="Contoh: 240101042"
                required
              />
            </div>

            <div class="form-group">
              <label for="sesi">Pilih Sesi Workshop *</label>
              <select id="sesi" required>
                <option value="">-- Pilih Sesi --</option>
                <option value="html-css">Dasar HTML &amp; CSS Styling</option>
                <option value="flexbox-grid">Layout Flexbox &amp; CSS Grid</option>
                <option value="ui-design">Prinsip Desain UI Modern</option>
              </select>
            </div>
          </div>

          <div class="form-group">
            <label for="pesan">Harapan / Pertanyaan (Opsional)</label>
            <textarea
              id="pesan"
              rows="4"
              placeholder="Tuliskan materi yang paling ingin Anda pelajari..."
            ></textarea>
          </div>

          <button type="submit" class="btn-submit">Kirim Pendaftaran</button>
        </form>
      </div>
    </section>
```

**4B.** Di bawah komentar `<!-- LANGKAH 4B: ... -->` (setelah `</main>`), ketik footer:

```html
  <footer class="site-footer">
    &copy; 2026 TechDay Kampus · Praktik Pertemuan 12
  </footer>
```

> [!TIP] Cek Hasil Preview Langkah 4
> Seluruh kotak input, dropdown pilihan sesi, kotak textarea, dan tombol kirim sudah muncul. Sekarang mari kita buat tampilannya bersih dan profesional dengan CSS!

---

## Langkah 5 - Menata Navbar, Hero 2 Kolom & Kartu Keunggulan (`styles.css`)

Klik tab **`styles.css`**. Di bawah komentar `/* LANGKAH 5: ... */`, ketik kode berikut:

```css
/* Navbar */
.topbar {
  background-color: #0e4d45;
  color: #ffffff;
  padding: 14px 0;
}

.topbar-inner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}

.logo {
  color: #ffffff;
  text-decoration: none;
  font-size: 17px;
  font-weight: 800;
}

.menu {
  display: flex;
  align-items: center;
  gap: 18px;
}

.menu a {
  color: #d6ebe5;
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
}

.btn-nav {
  background-color: #f5d87e;
  color: #112420 !important;
  padding: 8px 16px;
  border-radius: 999px;
}

/* Hero 2 Kolom (CSS Grid) */
.hero {
  background-color: #ecf2f0;
  padding: 48px 0;
  border-bottom: 1px solid #dce6e2;
}

.hero-grid {
  display: grid;
  grid-template-columns: 1.35fr 1fr;
  gap: 28px;
  align-items: center;
}

.pill {
  display: inline-block;
  background-color: #ffffff;
  color: #0e4d45;
  font-size: 12px;
  font-weight: 700;
  padding: 5px 14px;
  border-radius: 999px;
  margin-bottom: 14px;
}

.hero-title {
  font-size: 28px;
  line-height: 1.25;
  color: #0b2b26;
  margin-bottom: 12px;
}

.hero-desc {
  font-size: 15px;
  color: #475569;
  margin-bottom: 22px;
}

.btn-primary {
  display: inline-block;
  background-color: #0e4d45;
  color: #ffffff;
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
  padding: 12px 22px;
  border-radius: 999px;
}

.hero-card {
  background-color: #ffffff;
  border: 1px solid #dce6e2;
  border-radius: 20px;
  padding: 24px;
  box-shadow: 0 10px 26px rgba(17, 36, 32, 0.06);
}

.hero-card-title {
  font-size: 16px;
  color: #0e4d45;
  margin-bottom: 12px;
}

.event-list {
  list-style: none;
  font-size: 14px;
  color: #334155;
}

.event-list li + li {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid #f1f5f3;
}
```

> [!TIP] Cek Hasil Preview Langkah 5
> Bagian atas halaman langsung tampak seperti Landing Page profesional dengan Hero 2 kolom!

---

## Langkah 6 - Menata 3 Kartu Keunggulan & Formulir (`styles.css`)

Di bagian paling bawah **`styles.css`**, tambahkan 2 blok berikut:

**6A. Grid 3 Kartu Keunggulan:**

```css
/* Bagian Keunggulan */
.section {
  padding: 40px 20px 10px;
}

.section-title {
  text-align: center;
  font-size: 22px;
  color: #0b2b26;
  margin-bottom: 22px;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 18px;
}

.feature-card {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 18px;
  padding: 22px;
}

.feature-num {
  display: inline-block;
  font-family: monospace;
  font-size: 13px;
  font-weight: 800;
  color: #0e4d45;
  background-color: #ecf2f0;
  padding: 4px 10px;
  border-radius: 8px;
  margin-bottom: 10px;
}

.feature-card h3 {
  font-size: 16px;
  margin-bottom: 6px;
}

.feature-card p {
  font-size: 13.5px;
  color: #64748b;
}
```

**6B. Styling Formulir Modern & Efek `:focus`:**

```css
/* Formulir Pendaftaran */
.form-wrapper {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 24px;
  padding: 32px;
  margin: 12px 0 40px;
  box-shadow: 0 10px 28px rgba(17, 36, 32, 0.06);
}

.form-header {
  margin-bottom: 22px;
}

.form-header h2 {
  font-size: 21px;
  color: #0b2b26;
}

.form-header p {
  font-size: 14px;
  color: #64748b;
  margin-top: 4px;
}

.contact-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.form-group label {
  font-size: 13px;
  font-weight: 600;
  color: #1e293b;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  font-family: inherit;
  font-size: 14px;
  padding: 11px 14px;
  border: 1.5px solid #d5dfda;
  border-radius: 12px;
  background-color: #fafbf9;
  color: #112420;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.form-group input:focus,
.form-group select:focus,
.form-group textarea:focus {
  outline: none;
  border-color: #0e4d45;
  background-color: #ffffff;
}

.btn-submit {
  align-self: flex-start;
  border: none;
  cursor: pointer;
  background-color: #0e4d45;
  color: #ffffff;
  font-size: 14px;
  font-weight: 700;
  padding: 12px 28px;
  border-radius: 999px;
  transition: background-color 0.2s ease, transform 0.15s ease;
}

.btn-submit:hover {
  background-color: #0b3e38;
  transform: translateY(-2px);
}

.site-footer {
  text-align: center;
  font-size: 13px;
  color: #64748b;
  padding: 20px;
  border-top: 1px solid #e7ece9;
  background-color: #ffffff;
}
```

---

## Langkah 7 - Membuat Landing Page & Form Responsif (`styles.css`)

Tambahkan aturan responsif ini di bagian **paling bawah `styles.css`** agar Hero, Kartu Keunggulan, dan baris input Form otomatis menjadi 1 kolom saat dibuka di layar HP:

```css
@media (max-width: 760px) {
  .hero-grid,
  .feature-grid,
  .form-row {
    grid-template-columns: 1fr;
  }

  .form-wrapper {
    padding: 22px;
  }
}
```

> [!TIP] Cek Hasil Preview Langkah 7
> Coba klik kolom input untuk melihat bingkainya berubah warna (`:focus`), lalu sempitkan Preview ke ukuran HP — seluruh Hero dan Form langsung tersusun rapi 1 kolom!

---

## Langkah 8 - Eksperimen & Tantangan Modifikasi Mandiri (Unik per Mahasiswa)

> [!PENTING] Aturan Karya Unik — Tidak Boleh Sama dengan Teman Lain!
> Setiap mahasiswa wajib memodifikasi Landing Page & Form ini sesuai **NIM dan tema acara/usaha unik masing-masing** agar tidak ada karya yang sama dengan teman lain.

### 1. Identitas & NIM Wajib Tampil (`index.html`)
- Ubah teks `.pill` di Hero menjadi: `Pertemuan 12 · [Nama Lengkap Anda] ([NIM Anda])`.
- Ubah teks `.site-footer` menjadi: `© 2026 [Nama Acara / Usaha Anda] · Dibuat oleh [Nama Lengkap] ([NIM])`.

### 2. Topik Landing Page & Pilihan Dropdown Wajib Mengikuti Digit ke-2 dari Belakang NIM (`index.html`)
Ubah nama logo, judul Hero, 4 poin Ringkasan, 3 kartu Keunggulan, dan isi `<select>` di Form sesuai **angka kedua dari belakang NIM Anda**:
- **Angka 0 atau 5:** Landing Page **Pendaftaran Lomba / Hackathon Kampus** (dropdown: pilih cabang lomba).
- **Angka 1 atau 6:** Landing Page **Pemesanan Catering / Kedai Makanan UMKM** (dropdown: pilih paket menu).
- **Angka 2 atau 7:** Landing Page **Pendaftaran Kursus Bahasa / Coding** (dropdown: pilih level kelas).
- **Angka 3 atau 8:** Landing Page **Booking Jasa Fotografi / Desain Grafis** (dropdown: pilih paket jasa).
- **Angka 4 atau 9:** Landing Page **Pendaftaran Open Trip Wisata Daerah Anda** (dropdown: pilih paket wisata).

### 3. Warna Tema Utama Mengikuti Digit Terakhir NIM (`styles.css`)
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

### 4. Tambahan Kolom Input Wajib Mengikuti NIM Genap / Ganjil (`index.html`)
- **NIM Genap (0, 2, 4, 6, 8):** Tambahkan 1 input baru `<input type="tel" ... required />` dengan label **Nomor WhatsApp** di dalam formulir, dan ubah `.btn-submit` menjadi lebar penuh (`width: 100%;`).
- **NIM Ganjil (1, 3, 5, 7, 9):** Tambahkan 1 input baru `<input type="date" ... required />` dengan label **Tanggal Pilihan / Kehadiran** di dalam formulir, serta tambahkan 1 checkbox persetujuan (`<input type="checkbox" required />`) di atas tombol kirim.

> [!PERHATIAN] Pemeriksaan Keaslian Karya
> Kombinasi **Topik Acara/UMKM + Warna Tema + Input Tambahan + Identitas NIM** membuat setiap Landing Page unik. Pastikan semua sesuai NIM Anda sebelum mengerjakan **Mini Kuis**!

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Tag HTML apa yang digunakan untuk membuat kotak isian pesan multi-baris (panjang) pada formulir?",
    "options": [
      {
        "key": "a",
        "text": "<textarea>"
      },
      {
        "key": "b",
        "text": "<select>"
      },
      {
        "key": "c",
        "text": "<header>"
      },
      {
        "key": "d",
        "text": "<span>"
      }
    ],
    "correct_key": "a",
    "explanation": "Tag <textarea> menyediakan kotak teks multi-baris, sedangkan <input> hanya untuk isian 1 baris."
  },
  {
    "question_text": "Apa fungsi atribut required pada tag <input type=\"email\" required />?",
    "options": [
      {
        "key": "a",
        "text": "Mengubah warna teks menjadi merah"
      },
      {
        "key": "b",
        "text": "Mewajibkan pengguna mengisi kolom tersebut sebelum formulir bisa dikirim"
      },
      {
        "key": "c",
        "text": "Menghapus isi kolom secara otomatis"
      },
      {
        "key": "d",
        "text": "Menyembunyikan kolom dari layar"
      }
    ],
    "correct_key": "b",
    "explanation": "Atribut required mengaktifkan validasi bawaan browser agar pengguna tidak bisa mengirim form dalam keadaan kosong."
  },
  {
    "question_text": "Pseudo-class CSS apa yang digunakan agar warna bingkai input berubah saat pengguna mengklik di dalam kotak input?",
    "options": [
      {
        "key": "a",
        "text": ":focus"
      },
      {
        "key": "b",
        "text": ":visited"
      },
      {
        "key": "c",
        "text": ":first-child"
      },
      {
        "key": "d",
        "text": ":empty"
      }
    ],
    "correct_key": "a",
    "explanation": "Pseudo-class :focus aktif ketika sebuah input, select, atau textarea sedang dipilih/diketik oleh pengguna."
  }
]
-->
