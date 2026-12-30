<!-- LABWEB_LESSON: p11-css-grid-responsif -->

> [!TUJUAN] Tujuan Belajar Pertemuan 11
> Setelah menyelesaikan praktik mengetik kode tahap demi tahap di **Live Playground**, Anda mampu:
> 1. Memahami perbedaan **CSS Flexbox** (1 arah: baris atau kolom) dengan **CSS Grid** (2 dimensi: baris **dan** kolom sekaligus).
> 2. Membuat layout katalog multi-kolom yang rapi menggunakan `display: grid;`, `grid-template-columns`, dan `gap`.
> 3. Membuat halaman web **responsif** (menyesuaikan jumlah kolom otomatis untuk layar Laptop, Tablet, dan HP) menggunakan **`@media`** (*Media Query*).
> 4. Membangun halaman **Katalog Produk / Galeri Responsif** lengkap dengan kartu sorotan (*featured card*) yang membentang 2 kolom (`grid-column: span 2`).

> [!TIP] Aturan Praktik Step-by-Step di Live Playground
> Sama seperti sebelumnya, **Live Playground dimulai dari file starter kosong**:
> 1. Klik tombol kuning **Live Playground** di kanan atas halaman ini (terbuka di **tab baru**).
> 2. Ketik setiap blok kode secara berurutan dari **Langkah 2 sampai Langkah 7**.
> 3. Untuk menguji **tampilan responsif**, cukup geser garis pemisah tengah di Live Playground ke kanan/kiri agar panel Preview menyempit (seperti layar HP) atau melebar (seperti layar Laptop)!

---

## Langkah 1 - Mengenal CSS Grid, Responsif (`@media`) & File Starter

Jika **Flexbox** sangat jago menata elemen dalam **1 baris** (seperti Navbar), maka **CSS Grid** sangat jago menata **katalog, galeri foto, atau dashboard** yang memiliki **banyak baris dan banyak kolom sekaligus**!

```mermaid:flexbox-vs-grid
flowchart LR
    A["CSS Grid (display: grid)"] --> B["Desktop: 3 Kolom"]
    A --> C["Tablet (<= 820px): 2 Kolom"]
    A --> D["HP (<= 540px): 1 Kolom"]
```

### 4 Properti Kunci CSS Grid & Responsif

| Properti / Aturan | Fungsi Sederhana | Contoh |
| :--- | :--- | :--- |
| `display: grid;` | Mengaktifkan mode Grid pada pembungkus (parent) | `display: grid;` |
| `grid-template-columns` | Menentukan jumlah dan lebar kolom (`1fr` = 1 bagian rata) | `repeat(3, 1fr)` (3 kolom sama lebar) |
| `gap` | Jarak antar baris dan kolom secara bersamaan | `gap: 20px;` |
| `@media (max-width: ...)` | Mengubah aturan CSS saat lebar layar mengecil (Tablet / HP) | `@media (max-width: 540px) { ... }` |

### File Starter di Live Playground
Saat membuka **Live Playground**, 2 file starter berikut sudah siap:

```html:index.html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Katalog Produk Responsif — Pertemuan 11</title>
  <link rel="stylesheet" href="styles.css" />
</head>
<body>
  <div class="page">
    <!-- LANGKAH 2: Ketik Header Katalog di bawah baris ini -->

    <main>
      <!-- LANGKAH 3 & 4: Ketik Grid Katalog Produk di bawah baris ini -->

    </main>

    <!-- LANGKAH 4B: Ketik Footer di bawah baris ini -->

  </div>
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

.page {
  max-width: 1020px;
  margin: 0 auto;
  padding: 28px 20px 44px;
}

/* LANGKAH 5: Mulai ketik kode CSS Grid & Responsif Anda di bawah baris ini */
```

---

## Langkah 2 - Mengetik Header Katalog (`index.html`)

Buka tab **`index.html`**. Di bawah komentar `<!-- LANGKAH 2: ... -->`, ketik bagian kepala katalog yang memuat nama toko, deskripsi singkat, dan label info jumlah produk:

```html
    <header class="catalog-header">
      <div>
        <span class="eyebrow">Pertemuan 11 · CSS Grid &amp; Responsif</span>
        <h1 class="catalog-title">Katalog Perlengkapan Belajar &amp; Kerja</h1>
        <p class="catalog-subtitle">
          Coba geser batas layar Preview ke kanan/kiri untuk melihat jumlah kolom berubah otomatis.
        </p>
      </div>
      <div class="catalog-badge">6 Produk Pilihan</div>
    </header>
```

> [!TIP] Cek Hasil Preview Langkah 2
> Judul katalog dan teks "6 Produk Pilihan" muncul di bagian atas halaman.

---

## Langkah 3 - Mengetik Kartu Produk 1 sampai 3 (`index.html`)

Masih di tab **`index.html`**, di bawah komentar `<!-- LANGKAH 3 & 4: ... -->` (di dalam `<main>`), ketik wadah `<section class="product-grid">` beserta 3 kartu produk pertama. Perhatikan kartu pertama memiliki class tambahan `featured` agar nanti membentang 2 kolom di layar lebar!

```html
      <section class="product-grid">
        <!-- Produk 1 (Sorotan / Featured) -->
        <article class="product-card featured">
          <div class="product-thumb thumb-teal">
            <span class="thumb-code">PRO-01</span>
          </div>
          <div class="product-body">
            <span class="product-cat">Terlaris</span>
            <h2 class="product-name">Meja Belajar Lipat Minimalis</h2>
            <p class="product-desc">
              Ringan, kokoh, dan hemat tempat untuk belajar koding di kamar kos maupun ruang kerja.
            </p>
            <div class="product-bottom">
              <span class="product-price">Rp 185.000</span>
              <a href="#footer" class="btn-buy">Lihat Detail</a>
            </div>
          </div>
        </article>

        <!-- Produk 2 -->
        <article class="product-card">
          <div class="product-thumb thumb-gold">
            <span class="thumb-code">ACC-02</span>
          </div>
          <div class="product-body">
            <span class="product-cat">Aksesoris</span>
            <h2 class="product-name">Stand Laptop Aluminium</h2>
            <p class="product-desc">
              Menjaga posisi layar sejajar mata agar leher tidak cepat pegal saat praktik.
            </p>
            <div class="product-bottom">
              <span class="product-price">Rp 95.000</span>
              <a href="#footer" class="btn-buy">Lihat Detail</a>
            </div>
          </div>
        </article>

        <!-- Produk 3 -->
        <article class="product-card">
          <div class="product-thumb thumb-slate">
            <span class="thumb-code">KEY-03</span>
          </div>
          <div class="product-body">
            <span class="product-cat">Periferal</span>
            <h2 class="product-name">Keyboard Wireless Compact</h2>
            <p class="product-desc">
              Tombol empuk, senyap, dan mudah dibawa ke kampus di dalam tas laptop.
            </p>
            <div class="product-bottom">
              <span class="product-price">Rp 240.000</span>
              <a href="#footer" class="btn-buy">Lihat Detail</a>
            </div>
          </div>
        </article>

        <!-- LANGKAH 4A: Ketik Produk 4 sampai 6 di bawah baris ini -->

      </section>
```

> [!TIP] Cek Hasil Preview Langkah 3
> Tiga kartu produk pertama sudah tampil (masih menumpuk ke bawah sebelum CSS Grid ditambahkan).

---

## Langkah 4 - Mengetik Kartu Produk 4 sampai 6 & Footer (`index.html`)

**4A.** Tepat di bawah komentar `<!-- LANGKAH 4A: ... -->` (masih di dalam `<section class="product-grid">`), ketik 3 kartu produk berikutnya:

```html
        <!-- Produk 4 -->
        <article class="product-card">
          <div class="product-thumb thumb-blue">
            <span class="thumb-code">LMP-04</span>
          </div>
          <div class="product-body">
            <span class="product-cat">Pencahayaan</span>
            <h2 class="product-name">Lampu Meja LED Sentuh</h2>
            <p class="product-desc">
              Tiga tingkat kecerahan hangat agar mata tetap nyaman saat belajar malam hari.
            </p>
            <div class="product-bottom">
              <span class="product-price">Rp 115.000</span>
              <a href="#footer" class="btn-buy">Lihat Detail</a>
            </div>
          </div>
        </article>

        <!-- Produk 5 -->
        <article class="product-card">
          <div class="product-thumb thumb-rose">
            <span class="thumb-code">BOT-05</span>
          </div>
          <div class="product-body">
            <span class="product-cat">Gaya Hidup</span>
            <h2 class="product-name">Tumbler Stainless 600ml</h2>
            <p class="product-desc">
              Menjaga minuman tetap dingin atau hangat hingga 8 jam selama perkuliahan.
            </p>
            <div class="product-bottom">
              <span class="product-price">Rp 89.000</span>
              <a href="#footer" class="btn-buy">Lihat Detail</a>
            </div>
          </div>
        </article>

        <!-- Produk 6 -->
        <article class="product-card">
          <div class="product-thumb thumb-green">
            <span class="thumb-code">BAG-06</span>
          </div>
          <div class="product-body">
            <span class="product-cat">Tas</span>
            <h2 class="product-name">Sleeve Laptop Anti-Air 14"</h2>
            <p class="product-desc">
              Lapisan busa tebal dan kain tahan percikan hujan untuk keamanan laptop Anda.
            </p>
            <div class="product-bottom">
              <span class="product-price">Rp 130.000</span>
              <a href="#footer" class="btn-buy">Lihat Detail</a>
            </div>
          </div>
        </article>
```

**4B.** Di bawah komentar `<!-- LANGKAH 4B: ... -->` (setelah penutup `</main>`), ketik footer halaman:

```html
    <footer id="footer" class="catalog-footer">
      Katalog Responsif CSS Grid · Praktik Pertemuan 11
    </footer>
```

---

## Langkah 5 - Menata Header & Mengaktifkan CSS Grid 3 Kolom (`styles.css`)

Klik tab **`styles.css`**. Di bawah komentar `/* LANGKAH 5: ... */`, ketik aturan untuk header dan **CSS Grid 3 kolom** pada `.product-grid`:

```css
/* Header Katalog */
.catalog-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 28px;
  padding-bottom: 20px;
  border-bottom: 1px solid #dfe6e2;
}

.eyebrow {
  display: inline-block;
  font-size: 12px;
  font-weight: 700;
  color: #0e4d45;
  background-color: #e6f0ed;
  padding: 4px 12px;
  border-radius: 999px;
  margin-bottom: 8px;
}

.catalog-title {
  font-size: 26px;
  color: #0b2b26;
}

.catalog-subtitle {
  font-size: 14px;
  color: #64748b;
  margin-top: 4px;
}

.catalog-badge {
  background-color: #0e4d45;
  color: #ffffff;
  font-size: 12px;
  font-weight: 700;
  padding: 8px 16px;
  border-radius: 999px;
}

/* CSS Grid 3 Kolom di Layar Desktop */
.product-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
}

/* Kartu pertama (Sorotan) membentang 2 kolom */
.product-card.featured {
  grid-column: span 2;
}
```

> [!TIP] Cek Hasil Preview Langkah 5
> Seketika keenam produk langsung tersusun dalam **grid 3 kolom** yang sejajar, dan **Produk 1** otomatis tampil lebih lebar membentang 2 kolom!

---

## Langkah 6 - Menghias Kartu Produk & Banner Warna (`styles.css`)

Di bagian paling bawah **`styles.css`**, tambahkan 2 blok pendek berikut untuk mempercantik kartu produk:

**6A. Wadah Kartu & Banner Thumbnail:**

```css
/* Kartu Produk */
.product-card {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 20px;
  overflow: hidden;
  box-shadow: 0 8px 24px rgba(17, 36, 32, 0.05);
  display: flex;
  flex-direction: column;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.product-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 14px 30px rgba(17, 36, 32, 0.1);
}

.product-thumb {
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: monospace;
  font-size: 18px;
  font-weight: 800;
  letter-spacing: 0.12em;
  color: #ffffff;
}

.thumb-teal  { background-color: #0e4d45; }
.thumb-gold  { background-color: #b45309; }
.thumb-slate { background-color: #334155; }
.thumb-blue  { background-color: #1d4ed8; }
.thumb-rose  { background-color: #9f1239; }
.thumb-green { background-color: #15803d; }
```

**6B. Isi Kartu, Harga, Tombol & Footer:**

```css
.product-body {
  padding: 18px 20px 20px;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.product-cat {
  align-self: flex-start;
  font-size: 11px;
  font-weight: 700;
  color: #0e4d45;
  background-color: #ecf2f0;
  padding: 3px 10px;
  border-radius: 999px;
  margin-bottom: 10px;
}

.product-name {
  font-size: 16px;
  color: #0b2b26;
  margin-bottom: 6px;
}

.product-desc {
  font-size: 13px;
  color: #64748b;
  margin-bottom: 16px;
}

.product-bottom {
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid #eef2ef;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.product-price {
  font-size: 15px;
  font-weight: 800;
  color: #0e4d45;
}

.btn-buy {
  text-decoration: none;
  font-size: 12px;
  font-weight: 700;
  background-color: #0e4d45;
  color: #ffffff;
  padding: 7px 14px;
  border-radius: 999px;
}

.catalog-footer {
  margin-top: 36px;
  text-align: center;
  font-size: 13px;
  color: #64748b;
}
```

> [!TIP] Cek Hasil Preview Langkah 6
> Katalog Anda sekarang sudah sangat rapi! Namun coba sempitkan panel Preview ke ukuran HP: 3 kolom jadi terlalu sempit. Mari buat responsif di Langkah 7!

---

## Langkah 7 - Membuat Katalog Responsif dengan `@media` (`styles.css`)

Tambahkan aturan **Media Query** berikut di bagian **paling bawah `styles.css`**:

```css
/* Responsif Tablet (lebar layar maksimal 820px -> jadi 2 kolom) */
@media (max-width: 820px) {
  .product-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

/* Responsif HP (lebar layar maksimal 540px -> jadi 1 kolom penuh) */
@media (max-width: 540px) {
  .product-grid {
    grid-template-columns: 1fr;
  }

  .product-card.featured {
    grid-column: span 1;
  }

  .catalog-title {
    font-size: 21px;
  }
}
```

> [!TIP] Uji Responsif Sekarang!
> Geser garis pemisah tengah di **Live Playground** pelan-pelan ke kanan untuk menyempitkan panel Preview:
> - Saat lebar → **3 kolom** (Produk 1 membentang 2 kolom)
> - Saat sedang (Tablet) → otomatis berubah jadi **2 kolom**
> - Saat sempit (HP) → otomatis berubah jadi **1 kolom penuh** dan semua teks tetap nyaman dibaca!

---

## Langkah 8 - Eksperimen & Tantangan Modifikasi Mandiri (Unik per Mahasiswa)

> [!PENTING] Aturan Karya Unik — Tidak Boleh Sama dengan Teman Lain!
> Modifikasi katalog CSS Grid Anda sesuai **kombinasi NIM dan katalog pilihan sendiri** agar tidak ada dua mahasiswa yang menghasilkan karya yang sama.

### 1. Identitas & NIM Wajib Tampil (`index.html`)
- Ubah teks `.eyebrow` menjadi: `Pertemuan 11 · [Nama Lengkap Anda] ([NIM Anda])`.
- Ubah teks `.catalog-footer` menjadi: `Katalog [Nama Toko Anda] · Dibuat oleh [Nama Lengkap] ([NIM])`.

### 2. Jenis Katalog Wajib Mengikuti Digit ke-2 dari Belakang NIM (`index.html`)
Ganti judul katalog dan **minimal 4 dari 6 produk** (nama, kategori, deskripsi, kode produk, dan harga asli buatan sendiri) sesuai **angka kedua dari belakang NIM Anda**:
- **Angka 0 atau 5:** Katalog **Menu Kafe / Minuman & Pastry**.
- **Angka 1 atau 6:** Katalog **Gadget & Aksesoris Gaming**.
- **Angka 2 atau 7:** Katalog **Buku Bacaan / E-Book Favorit**.
- **Angka 3 atau 8:** Katalog **Fashion / Sepatu & Tas Lokal**.
- **Angka 4 atau 9:** Katalog **Paket Wisata / Oleh-Oleh Daerah**.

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

### 4. Posisi Kartu Sorotan (`featured`) Mengikuti NIM Genap / Ganjil (`index.html` & `styles.css`)
- **NIM Genap (0, 2, 4, 6, 8):** Pindahkan class `featured` dari **Produk 1** ke **Produk 4** (sehingga kartu sorotan ada di baris bawah), lalu ubah `gap` di `.product-grid` menjadi `24px`.
- **NIM Ganjil (1, 3, 5, 7, 9):** Biarkan `featured` di **Produk 1**, lalu tambahkan **Produk 7** baru di akhir `.product-grid` (ubah badge header menjadi `7 Produk Pilihan`).

> [!PERHATIAN] Pemeriksaan Keaslian Karya
> Pastikan jenis katalog, warna tema, posisi kartu sorotan, dan identitas NIM di header & footer sudah 100% sesuai NIM Anda sebelum mengerjakan **Mini Kuis**!

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Properti CSS Grid apa yang digunakan untuk membuat 3 kolom sama lebar di dalam .product-grid?",
    "options": [
      {
        "key": "a",
        "text": "grid-template-columns: repeat(3, 1fr);"
      },
      {
        "key": "b",
        "text": "justify-content: 3-columns;"
      },
      {
        "key": "c",
        "text": "border-radius: 3px;"
      },
      {
        "key": "d",
        "text": "font-size: 3fr;"
      }
    ],
    "correct_key": "a",
    "explanation": "grid-template-columns: repeat(3, 1fr) membagi lebar container menjadi 3 kolom yang sama rata."
  },
  {
    "question_text": "Apa fungsi aturan @media (max-width: 540px) di dalam file styles.css?",
    "options": [
      {
        "key": "a",
        "text": "Menghapus seluruh gambar pada halaman"
      },
      {
        "key": "b",
        "text": "Menerapkan aturan CSS khusus saat lebar layar 540px atau lebih kecil (seperti layar HP)"
      },
      {
        "key": "c",
        "text": "Memutar video otomatis"
      },
      {
        "key": "d",
        "text": "Mengubah bahasa halaman menjadi bahasa Inggris"
      }
    ],
    "correct_key": "b",
    "explanation": "Media Query (@media) menyesuaikan layout—misalnya dari 3 kolom menjadi 1 kolom—saat layar menyempit di perangkat HP."
  },
  {
    "question_text": "Apa efek dari menambahkan grid-column: span 2; pada kartu produk sorotan (.featured)?",
    "options": [
      {
        "key": "a",
        "text": "Kartu tersebut menghilang dari grid"
      },
      {
        "key": "b",
        "text": "Kartu tersebut membentang selebar 2 kolom sekaligus"
      },
      {
        "key": "c",
        "text": "Kartu tersebut terbagi menjadi 2 baris teks"
      },
      {
        "key": "d",
        "text": "Warna kartu berubah menjadi 2 warna"
      }
    ],
    "correct_key": "b",
    "explanation": "grid-column: span 2 membuat sebuah item Grid menempati ruang selebar 2 kolom sekaligus."
  }
]
-->
