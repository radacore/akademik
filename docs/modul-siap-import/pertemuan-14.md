<!-- LABWEB_LESSON: p14-mini-proyek-portofolio -->

> [!TUJUAN] Tujuan Belajar Pertemuan 14 (Mini Proyek)
> Setelah menyelesaikan mini proyek tahap demi tahap di **Live Playground**, Anda mampu:
> 1. Menggabungkan seluruh keterampilan **HTML Semantik**, **CSS Flexbox**, **CSS Grid Responsif**, **Form Kontak**, dan **JavaScript Ringan** menjadi satu website utuh.
> 2. Membangun **Website Portofolio Pribadi Multi-Bagian** yang memiliki: Navbar + Mode Gelap, Hero Perkenalan, Galeri Proyek dengan **Tombol Filter Kategori**, Formulir Kontak Interaktif, dan Footer.
> 3. Melakukan kustomisasi penuh sesuai identitas diri dan **NIM** sehingga siap dipresentasikan sebagai karya pribadi Anda.

> [!TIP] Aturan Praktik Mini Proyek di Live Playground
> Di pertemuan puncak ini, Anda akan membangun website portofolio utuh dari **3 file starter kosong** (`index.html`, `styles.css`, `app.js`):
> 1. Klik tombol kuning **Live Playground** di kanan atas halaman ini (terbuka di **tab baru**).
> 2. Ikuti **Langkah 2 sampai Langkah 7** secara berurutan agar setiap bagian terbangun rapi dan bebas error.
> 3. Selesaikan **Langkah 8 (Kustomisasi Unik Berbasis NIM)** sebagai syarat kelengkapan mini proyek Anda!

---

## Langkah 1 - Rancangan Mini Proyek & File Starter

Website yang akan kita bangun menggabungkan semua teknik layout dan interaktivitas yang sudah dipelajari:

```mermaid:arsitektur-mini-proyek
flowchart LR
    A["Navbar Flexbox + Tombol Mode Gelap"] --> B["Hero Profil Diri"]
    B --> C["Galeri Proyek CSS Grid + Filter JS"]
    C --> D["Form Kontak Interaktif JS"]
    D --> E["Footer Identitas"]
```

### File Starter di Live Playground
Saat membuka **Live Playground**, 3 file starter berikut sudah saling terhubung:

```html:index.html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Portofolio Pribadi — Mini Proyek Pertemuan 14</title>
  <link rel="stylesheet" href="styles.css" />
  <script src="app.js" defer></script>
</head>
<body>
  <!-- LANGKAH 2: Ketik Navbar & Hero Profil di bawah baris ini -->

  <main>
    <!-- LANGKAH 3: Ketik Bagian Galeri Proyek + Tombol Filter di bawah baris ini -->

    <!-- LANGKAH 4: Ketik Bagian Form Kontak di bawah baris ini -->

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
  transition: background-color 0.25s ease, color 0.25s ease;
}

.container {
  max-width: 980px;
  margin: 0 auto;
  padding: 0 20px;
}

/* LANGKAH 5 & 6: Mulai ketik kode CSS Mini Proyek di bawah baris ini */
```

```js:app.js
// LANGKAH 7A: Mode Gelap / Terang

// LANGKAH 7B: Filter Kategori Proyek

// LANGKAH 7C: Respon Form Kontak
```

---

## Langkah 2 - Mengetik Navbar & Hero Perkenalan (`index.html`)

Buka tab **`index.html`**. Di bawah komentar `<!-- LANGKAH 2: ... -->`, ketik Navbar (dengan tombol `#btn-theme`) dan bagian Hero perkenalan diri:

```html
  <header class="navbar-wrap">
    <nav class="container navbar">
      <a href="#beranda" class="brand">PortofolioKu</a>
      <div class="nav-right">
        <a href="#proyek" class="nav-link">Proyek</a>
        <a href="#kontak" class="nav-link">Kontak</a>
        <button id="btn-theme" type="button" class="btn-theme">Mode Gelap</button>
      </div>
    </nav>
  </header>

  <section id="beranda" class="hero">
    <div class="container hero-inner">
      <span class="hero-tag">Mini Proyek · Pertemuan 14</span>
      <h1 class="hero-title">Halo, Saya Rahmat Dani</h1>
      <p class="hero-text">
        Mahasiswa Ilmu Komputer yang fokus membangun tampilan website modern,
        rapi, responsif, dan nyaman digunakan di berbagai ukuran layar.
      </p>
      <div class="hero-actions">
        <a href="#proyek" class="btn btn-primary">Lihat Karya Saya</a>
        <a href="#kontak" class="btn btn-outline">Hubungi Saya</a>
      </div>
    </div>
  </section>
```

---

## Langkah 3 - Mengetik Galeri Proyek & Tombol Filter (`index.html`)

Masih di tab **`index.html`**, di bawah komentar `<!-- LANGKAH 3: ... -->` (di dalam `<main>`), ketik tombol filter kategori (`data-filter`) dan 4 kartu proyek (`data-category`):

```html
    <section id="proyek" class="section container">
      <div class="section-head">
        <div>
          <h2 class="section-title">Galeri Karya &amp; Latihan</h2>
          <p class="section-sub">Klik tombol kategori untuk menyaring proyek secara langsung.</p>
        </div>
        <div class="filter-bar">
          <button type="button" class="filter-btn active" data-filter="semua">Semua</button>
          <button type="button" class="filter-btn" data-filter="layout">Layout</button>
          <button type="button" class="filter-btn" data-filter="interaktif">Interaktif</button>
        </div>
      </div>

      <div class="project-grid">
        <article class="project-card" data-category="layout">
          <span class="project-badge">Layout</span>
          <h3>Kartu Profil Mahasiswa</h3>
          <p>Halaman profil pribadi dengan box model rapi, avatar bulat, dan efek hover.</p>
        </article>

        <article class="project-card" data-category="layout">
          <span class="project-badge">Layout</span>
          <h3>Website Komunitas Flexbox</h3>
          <p>Navbar, hero banner, barisan kartu sejajar, dan statistik menggunakan Flexbox.</p>
        </article>

        <article class="project-card" data-category="layout">
          <span class="project-badge">Layout</span>
          <h3>Katalog Produk Responsif</h3>
          <p>Grid 3 kolom otomatis berubah menjadi 2 kolom di tablet dan 1 kolom di HP.</p>
        </article>

        <article class="project-card" data-category="interaktif">
          <span class="project-badge badge-gold">Interaktif</span>
          <h3>Halaman Interaktif JavaScript</h3>
          <p>Dilengkapi tombol Mode Gelap, penghitung apresiasi, dan sapaan form langsung.</p>
        </article>
      </div>
    </section>
```

---

## Langkah 4 - Mengetik Form Kontak & Footer (`index.html`)

**4A.** Di bawah komentar `<!-- LANGKAH 4: ... -->` (di dalam `<main>`):

```html
    <section id="kontak" class="section container">
      <div class="contact-card">
        <h2 class="section-title">Kirim Pesan atau Ajakan Kolaborasi</h2>
        <p class="section-sub">Pesan yang Anda kirim akan langsung dikonfirmasi oleh JavaScript.</p>

        <form id="contact-form" class="contact-form">
          <div class="form-grid">
            <input id="sender-name" type="text" placeholder="Nama Anda *" required />
            <input id="sender-email" type="email" placeholder="Email Anda *" required />
          </div>
          <textarea id="sender-msg" rows="3" placeholder="Tulis pesan singkat Anda *" required></textarea>
          <button type="submit" class="btn btn-primary">Kirim Pesan</button>
        </form>

        <p id="form-feedback" class="feedback-msg"></p>
      </div>
    </section>
```

**4B.** Di bawah komentar `<!-- LANGKAH 4B: ... -->` (setelah `</main>`):

```html
  <footer class="site-footer">
    &copy; 2026 PortofolioKu · Mini Proyek Pertemuan 14
  </footer>
```

---

## Langkah 5 - Menata Navbar, Hero & Galeri Grid (`styles.css`)

Klik tab **`styles.css`**. Di bawah komentar `/* LANGKAH 5 & 6: ... */`, ketik kode berikut:

```css
/* Navbar */
.navbar-wrap {
  background-color: #0e4d45;
  color: #ffffff;
  padding: 14px 0;
}

.navbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.brand {
  color: #ffffff;
  text-decoration: none;
  font-size: 17px;
  font-weight: 800;
}

.nav-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.nav-link {
  color: #d6ebe5;
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
}

.btn-theme {
  background-color: #f5d87e;
  color: #112420;
  border: none;
  border-radius: 999px;
  padding: 7px 14px;
  font-size: 12.5px;
  font-weight: 700;
  cursor: pointer;
}

/* Hero */
.hero {
  padding: 52px 0 36px;
  text-align: center;
}

.hero-inner {
  max-width: 660px;
}

.hero-tag {
  display: inline-block;
  background-color: #e6f0ed;
  color: #0e4d45;
  font-size: 12px;
  font-weight: 700;
  padding: 5px 14px;
  border-radius: 999px;
  margin-bottom: 12px;
}

.hero-title {
  font-size: 30px;
  margin-bottom: 10px;
}

.hero-text {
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

.btn {
  display: inline-block;
  text-decoration: none;
  font-family: inherit;
  font-size: 14px;
  font-weight: 700;
  padding: 11px 22px;
  border-radius: 999px;
  cursor: pointer;
  border: none;
}

.btn-primary {
  background-color: #0e4d45;
  color: #ffffff;
}

.btn-outline {
  background-color: transparent;
  color: #0e4d45;
  border: 1.5px solid #0e4d45;
}

/* Galeri Proyek Grid & Filter */
.section {
  padding: 24px 20px 28px;
}

.section-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 20px;
}

.section-title {
  font-size: 22px;
}

.section-sub {
  font-size: 13.5px;
  color: #64748b;
  margin-top: 2px;
}

.filter-bar {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-btn {
  border: 1px solid #d5dfda;
  background-color: #ffffff;
  color: #334155;
  font-size: 12.5px;
  font-weight: 700;
  padding: 7px 14px;
  border-radius: 999px;
  cursor: pointer;
}

.filter-btn.active {
  background-color: #0e4d45;
  border-color: #0e4d45;
  color: #ffffff;
}

.project-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 18px;
}

.project-card {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 20px;
  padding: 22px;
  box-shadow: 0 8px 22px rgba(17, 36, 32, 0.05);
}

.project-card.hidden {
  display: none;
}

.project-badge {
  display: inline-block;
  font-size: 11px;
  font-weight: 700;
  background-color: #ecf2f0;
  color: #0e4d45;
  padding: 4px 10px;
  border-radius: 999px;
  margin-bottom: 10px;
}

.badge-gold {
  background-color: #fef3c7;
  color: #92400e;
}

.project-card h3 {
  font-size: 16.5px;
  margin-bottom: 6px;
}

.project-card p {
  font-size: 13.5px;
  color: #64748b;
}
```

---

## Langkah 6 - Menata Form Kontak, Mode Gelap & Responsif (`styles.css`)

Di bagian paling bawah **`styles.css`**, tambahkan styling form kontak, aturan Mode Gelap, dan responsif HP:

```css
/* Form Kontak */
.contact-card {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 24px;
  padding: 28px;
  margin-bottom: 24px;
}

.contact-form {
  margin-top: 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}

.contact-form input,
.contact-form textarea {
  width: 100%;
  font-family: inherit;
  font-size: 14px;
  padding: 11px 14px;
  border: 1.5px solid #d5dfda;
  border-radius: 12px;
  background-color: #fafbf9;
}

.feedback-msg {
  margin-top: 12px;
  font-size: 13.5px;
  font-weight: 600;
  color: #0e4d45;
}

.site-footer {
  text-align: center;
  font-size: 13px;
  color: #64748b;
  padding: 20px;
  border-top: 1px solid #e7ece9;
  background-color: #ffffff;
}

/* Mode Gelap */
body.dark-mode {
  background-color: #0d1917;
  color: #eef5f2;
}

body.dark-mode .project-card,
body.dark-mode .contact-card,
body.dark-mode .site-footer {
  background-color: #142622;
  border-color: #213c36;
}

body.dark-mode .hero-text,
body.dark-mode .section-sub,
body.dark-mode .project-card p,
body.dark-mode .site-footer {
  color: #a9c4bd;
}

body.dark-mode .feedback-msg {
  color: #f5d87e;
}

/* Responsif HP */
@media (max-width: 640px) {
  .project-grid,
  .form-grid {
    grid-template-columns: 1fr;
  }
}
```

---

## Langkah 7 - Menghidupkan Mode Gelap, Filter Proyek & Form (`app.js`)

Klik tab **`app.js`**, lalu ketik 3 fitur JavaScript berikut secara berurutan:

**7A. Mode Gelap / Terang:**

```js
const btnTheme = document.querySelector('#btn-theme');

btnTheme.addEventListener('click', () => {
  document.body.classList.toggle('dark-mode');
  btnTheme.textContent = document.body.classList.contains('dark-mode')
    ? 'Mode Terang'
    : 'Mode Gelap';
});
```

**7B. Filter Kategori Proyek:**

```js
const filterButtons = document.querySelectorAll('.filter-btn');
const projectCards = document.querySelectorAll('.project-card');

filterButtons.forEach((btn) => {
  btn.addEventListener('click', () => {
    filterButtons.forEach((b) => b.classList.remove('active'));
    btn.classList.add('active');

    const selected = btn.dataset.filter;
    projectCards.forEach((card) => {
      const match = selected === 'semua' || card.dataset.category === selected;
      card.classList.toggle('hidden', !match);
    });
  });
});
```

**7C. Respon Form Kontak:**

```js
const contactForm = document.querySelector('#contact-form');
const senderName = document.querySelector('#sender-name');
const formFeedback = document.querySelector('#form-feedback');

contactForm.addEventListener('submit', (event) => {
  event.preventDefault();
  const nama = senderName.value.trim();
  formFeedback.textContent = `Terima kasih, ${nama}! Pesan Anda sudah diterima.`;
  contactForm.reset();
});
```

> [!TIP] Uji Semua Fitur Mini Proyek Anda!
> 1. Klik **Mode Gelap** di pojok kanan atas.
> 2. Klik tombol filter **Layout**, **Interaktif**, dan **Semua** untuk melihat kartu proyek tersaring otomatis.
> 3. Isi Form Kontak lalu klik **Kirim Pesan** — pesan konfirmasi langsung tampil di bawah tombol!

---

## Langkah 8 - Kustomisasi Wajib Mini Proyek (Unik per Mahasiswa)

> [!PENTING] Syarat Presentasi Mini Proyek — Wajib Unik Sesuai NIM!
> Sebelum mempresentasikan atau mengumpulkan mini proyek ini, **setiap mahasiswa wajib mempersonalisasi penuh** website portofolionya sesuai kombinasi **NIM dan karya asli masing-masing**:

### 1. Identitas Lengkap & NIM Wajib Tampil (`index.html`)
- Ganti `.brand` di Navbar dengan nama panggilan atau brand pribadi Anda.
- Ubah `.hero-tag` menjadi: `Mini Proyek P14 · NIM [NIM Lengkap Anda]`.
- Ubah `.hero-title` menjadi: `Halo, Saya [Nama Lengkap Anda]` dan tulis deskripsi diri asli di `.hero-text`.
- Ubah `.site-footer` menjadi: `© 2026 [Nama Lengkap Anda] ([NIM Anda]) · Mini Proyek Pemrograman Web`.

### 2. Warna Tema Utama Wajib Mengikuti Digit Terakhir NIM (`styles.css`)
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

### 3. Tambahan Kategori & Proyek Baru Mengikuti Digit ke-2 dari Belakang NIM (`index.html`)
Tambahkan **1 tombol filter kategori baru** di `.filter-bar` dan **2 kartu proyek baru** (total menjadi **6 kartu proyek**) dengan kategori sesuai **angka kedua dari belakang NIM Anda**:
- **Angka 0 atau 5:** Kategori baru `desain` (tambahkan 2 karya desain poster / UI / logo).
- **Angka 1 atau 6:** Kategori baru `artikel` (tambahkan 2 tulisan / catatan belajar web Anda).
- **Angka 2 atau 7:** Kategori baru `tugas` (tambahkan 2 proyek tugas mata kuliah favorit Anda).
- **Angka 3 atau 8:** Kategori baru `hobi` (tambahkan 2 proyek kreatif dari hobi pribadi Anda).
- **Angka 4 atau 9:** Kategori baru `umkm` (tambahkan 2 ide website untuk usaha/bisnis lokal).

### 4. Variasi Layout Grid Galeri Mengikuti NIM Genap / Ganjil (`styles.css`)
- **NIM Genap (0, 2, 4, 6, 8):** Ubah `.project-grid` menjadi **3 kolom** di layar desktop (`grid-template-columns: repeat(3, 1fr);`) dan tambahkan efek `:hover` (`transform: translateY(-4px);`) pada `.project-card`.
- **NIM Ganjil (1, 3, 5, 7, 9):** Biarkan `.project-grid` **2 kolom**, tetapi ubah sudut kartu `.project-card` menjadi tegas (`border-radius: 10px;`) dan beri garis tepi kiri tebal sesuai warna tema Anda (`border-left: 5px solid ...;`).

> [!PERHATIAN] Siap Presentasi & Mini Kuis!
> Pastikan seluruh 6 kartu proyek bisa disaring dengan benar oleh tombol filter, Mode Gelap berfungsi lancar, Form Kontak menampilkan nama pengirim, dan semua warna/kategori sesuai NIM Anda sebelum mengerjakan **Mini Kuis**!

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Pada mini proyek portofolio ini, atribut HTML apa yang digunakan pada kartu proyek agar JavaScript mengetahui kategori setiap kartu saat tombol filter diklik?",
    "options": [
      {
        "key": "a",
        "text": "data-category"
      },
      {
        "key": "b",
        "text": "placeholder"
      },
      {
        "key": "c",
        "text": "alt"
      },
      {
        "key": "d",
        "text": "href"
      }
    ],
    "correct_key": "a",
    "explanation": "Atribut data-category (diakses lewat card.dataset.category di JS) menyimpan kategori kartu agar mudah dicocokkan dengan tombol filter."
  },
  {
    "question_text": "Kombinasi teknik CSS apa yang paling tepat digunakan pada mini proyek portofolio ini?",
    "options": [
      {
        "key": "a",
        "text": "Flexbox untuk Navbar/baris tombol dan CSS Grid + @media untuk galeri kartu proyek responsif"
      },
      {
        "key": "b",
        "text": "Hanya tag <br> tanpa CSS"
      },
      {
        "key": "c",
        "text": "Hanya warna background tanpa layout"
      },
      {
        "key": "d",
        "text": "Menulis semua kode di dalam tag <title>"
      }
    ],
    "correct_key": "a",
    "explanation": "Flexbox ideal untuk susunan 1 arah (Navbar, baris tombol filter), sedangkan CSS Grid + @media ideal untuk galeri multi-kolom responsif."
  },
  {
    "question_text": "Apa fungsi dari contactForm.reset() setelah pesan konfirmasi ditampilkan di layar?",
    "options": [
      {
        "key": "a",
        "text": "Menghapus seluruh kartu proyek"
      },
      {
        "key": "b",
        "text": "Mengosongkan kembali seluruh kolom input pada formulir agar siap dipakai lagi"
      },
      {
        "key": "c",
        "text": "Mematikan Mode Gelap"
      },
      {
        "key": "d",
        "text": "Menutup tab browser"
      }
    ],
    "correct_key": "b",
    "explanation": "Method .reset() pada elemen <form> otomatis membersihkan semua isian input dan textarea kembali ke keadaan kosong."
  }
]
-->
