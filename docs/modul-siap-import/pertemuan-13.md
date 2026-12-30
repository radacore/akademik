<!-- LABWEB_LESSON: p13-interaktivitas-javascript-dom -->

> [!TUJUAN] Tujuan Belajar Pertemuan 13
> Setelah menyelesaikan praktik mengetik kode tahap demi tahap di **Live Playground**, Anda mampu:
> 1. Memahami peran **JavaScript** untuk membuat halaman web menjadi **interaktif** (merespons klik tombol dan input pengguna).
> 2. Memilih elemen HTML dari JavaScript menggunakan **`document.querySelector()`**.
> 3. Menangkap aksi klik dan kirim form menggunakan **`addEventListener()`**.
> 4. Mengubah tampilan dan teks halaman secara langsung menggunakan **`classList.toggle()`** (Mode Gelap/Terang) dan **`textContent`** (Penghitung Suka & Pesan Form).

> [!TIP] Aturan Praktik Step-by-Step di Live Playground
> Di pertemuan ini terdapat **3 tab file** di Live Playground: **`index.html`**, **`styles.css`**, dan **`app.js`**, semuanya dimulai dari starter minimal:
> 1. Klik tombol kuning **Live Playground** di kanan atas halaman ini (terbuka di **tab baru**).
> 2. Ketik kode secara berurutan dari **Langkah 2 sampai Langkah 8**.
> 3. Setiap selesai mengetik 1 fitur JavaScript, **langsung klik tombolnya di layar Preview kanan** untuk melihat reaksinya secara nyata!

---

## Langkah 1 - Mengenal 4 Perintah Dasar JavaScript & File Starter

Jika HTML adalah kerangka dan CSS adalah warna/layout, maka **JavaScript (`app.js`)** adalah **otak dan penggeraknya** — membuat tombol bisa diklik, warna bisa berubah ke Mode Gelap, angka bisa bertambah, dan pesan bisa muncul langsung di layar!

```mermaid:alur-js-dom
flowchart LR
    A["Pengguna Klik Tombol"] --> B["addEventListener Menangkap Klik"]
    B --> C["JavaScript Ubah HTML / CSS"]
    C --> D["Tampilan Layar Berubah Langsung"]
```

### 4 Perintah JavaScript Paling Penting Hari Ini

| Perintah JavaScript | Arti Sederhana | Contoh |
| :--- | :--- | :--- |
| `document.querySelector('#id')` | Mengambil elemen HTML berdasarkan `id` atau `class` | `document.querySelector('#btn-tema')` |
| `.addEventListener('click', ...)` | Menjalankan kode saat elemen diklik pengguna | `btn.addEventListener('click', () => { ... })` |
| `.classList.toggle('dark')` | Menambah class jika belum ada, menghapus jika sudah ada | Mengaktifkan / mematikan Mode Gelap |
| `.textContent = '...'` | Mengganti isi teks di dalam sebuah elemen HTML | Mengubah angka `0` menjadi `1`, `2`, `3` |

### File Starter di Live Playground
Saat membuka **Live Playground**, 3 file starter berikut sudah saling terhubung (`styles.css` dan `app.js`):

```html:index.html
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Halaman Interaktif JS — Pertemuan 13</title>
  <link rel="stylesheet" href="styles.css" />
  <script src="app.js" defer></script>
</head>
<body>
  <main class="container">
    <!-- LANGKAH 2: Ketik Header & Kartu Apresiasi di bawah baris ini -->

    <!-- LANGKAH 3: Ketik Kartu Sapaan / Buku Tamu di bawah baris ini -->

  </main>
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
  padding: 32px 16px;
  transition: background-color 0.25s ease, color 0.25s ease;
}

.container {
  max-width: 620px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* LANGKAH 4 & 5: Mulai ketik kode CSS kartu & Mode Gelap di bawah baris ini */
```

```js:app.js
// LANGKAH 6: Fitur 1 - Tombol Mode Gelap / Terang

// LANGKAH 7: Fitur 2 - Tombol Suka & Reset Angka

// LANGKAH 8: Fitur 3 - Respon Form Buku Tamu
```

---

## Langkah 2 - Mengetik Header & Kartu Tombol Suka (`index.html`)

Buka tab **`index.html`**. Di bawah komentar `<!-- LANGKAH 2: ... -->`, ketik bagian atas (dengan tombol `#btn-tema`) dan kartu penghitung suka (`#btn-like`, `#like-count`, `#btn-reset`):

```html
    <header class="top-bar">
      <div>
        <span class="badge">Pertemuan 13 · JavaScript Dasar</span>
        <h1 class="title">Kartu Interaktif Web</h1>
      </div>
      <button id="btn-tema" type="button" class="btn-outline">
        Mode Gelap
      </button>
    </header>

    <section class="card">
      <h2 class="card-title">1. Tombol Suka / Apresiasi</h2>
      <p class="card-desc">
        Klik tombol di bawah untuk melihat angka bertambah secara langsung menggunakan JavaScript.
      </p>
      <div class="like-row">
        <button id="btn-like" type="button" class="btn-primary">
          Suka Karya Ini (<span id="like-count">0</span>)
        </button>
        <button id="btn-reset" type="button" class="btn-outline">
          Reset
        </button>
      </div>
      <p id="like-note" class="note-text">Belum ada yang menekan tombol suka.</p>
    </section>
```

---

## Langkah 3 - Mengetik Form Sapaan Cepat (`index.html`)

Masih di tab **`index.html`**, di bawah komentar `<!-- LANGKAH 3: ... -->`, ketik kartu formulir sapaan cepat (`#greet-form`, `#input-nama`, `#greet-output`):

```html
    <section class="card">
      <h2 class="card-title">2. Sapaan Interaktif (Buku Tamu)</h2>
      <p class="card-desc">
        Ketik nama Anda lalu klik tombol Sapa — JavaScript akan membalas langsung di bawah form!
      </p>
      <form id="greet-form" class="greet-form">
        <input
          id="input-nama"
          type="text"
          placeholder="Ketik nama Anda di sini..."
          required
        />
        <button type="submit" class="btn-primary">Sapa Saya</button>
      </form>
      <div id="greet-output" class="output-box">
        Hasil sapaan akan muncul di kotak ini.
      </div>
    </section>

    <footer class="footer-note">
      Praktik Interaktivitas JavaScript · Pertemuan 13
    </footer>
```

---

## Langkah 4 - Menata Kartu, Tombol & Form (`styles.css`)

Klik tab **`styles.css`**. Di bawah komentar `/* LANGKAH 4 & 5: ... */`, ketik gaya kartu, tombol, dan kotak hasil:

```css
.top-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 700;
  color: #0e4d45;
  background-color: #e6f0ed;
  padding: 4px 12px;
  border-radius: 999px;
  margin-bottom: 6px;
}

.title {
  font-size: 24px;
}

.card {
  background-color: #ffffff;
  border: 1px solid #e7ece9;
  border-radius: 20px;
  padding: 24px;
  box-shadow: 0 8px 24px rgba(17, 36, 32, 0.05);
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.card-title {
  font-size: 17px;
  margin-bottom: 6px;
}

.card-desc {
  font-size: 14px;
  color: #64748b;
  margin-bottom: 16px;
}

.like-row {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
}

.btn-primary,
.btn-outline {
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 700;
  padding: 10px 18px;
  border-radius: 999px;
  cursor: pointer;
  transition: transform 0.15s ease, background-color 0.2s ease;
}

.btn-primary {
  border: none;
  background-color: #0e4d45;
  color: #ffffff;
}

.btn-outline {
  background-color: transparent;
  color: #0e4d45;
  border: 1.5px solid #0e4d45;
}

.btn-primary:hover,
.btn-outline:hover {
  transform: translateY(-1px);
}

.note-text {
  font-size: 13px;
  color: #475569;
}

.greet-form {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.greet-form input {
  flex: 1 1 220px;
  font-family: inherit;
  font-size: 14px;
  padding: 10px 14px;
  border: 1.5px solid #d5dfda;
  border-radius: 12px;
  background-color: #fafbf9;
}

.output-box {
  background-color: #ecf2f0;
  color: #0e4d45;
  font-size: 14px;
  font-weight: 600;
  padding: 14px 16px;
  border-radius: 14px;
}

.footer-note {
  text-align: center;
  font-size: 12.5px;
  color: #64748b;
}
```

---

## Langkah 5 - Menambahkan Gaya Mode Gelap (`styles.css`)

Masih di bagian paling bawah **`styles.css`**, tambahkan aturan warna ketika `<body>` mendapat class `.dark-mode` dari JavaScript nanti:

```css
/* Mode Gelap (aktif saat body memiliki class "dark-mode") */
body.dark-mode {
  background-color: #0d1917;
  color: #eef5f2;
}

body.dark-mode .card {
  background-color: #142622;
  border-color: #213c36;
}

body.dark-mode .card-desc,
body.dark-mode .note-text,
body.dark-mode .footer-note {
  color: #a9c4bd;
}

body.dark-mode .btn-outline {
  color: #f5d87e;
  border-color: #f5d87e;
}

body.dark-mode .output-box {
  background-color: #1c3630;
  color: #f5d87e;
}
```

> [!TIP] Cek Hasil Preview Langkah 5
> Tampilan kartu sudah rapi, tetapi tombol-tombolnya **belum berfungsi** saat diklik karena kita belum menulis JavaScript-nya. Mari hidupkan satu per satu di **`app.js`**!

---

## Langkah 6 - Fitur 1: Tombol Mode Gelap / Terang (`app.js`)

Klik tab **`app.js`**. Tepat di bawah komentar `// LANGKAH 6: ...`, ketik kode berikut:

```js
const btnTema = document.querySelector('#btn-tema');

btnTema.addEventListener('click', () => {
  document.body.classList.toggle('dark-mode');

  if (document.body.classList.contains('dark-mode')) {
    btnTema.textContent = 'Mode Terang';
  } else {
    btnTema.textContent = 'Mode Gelap';
  }
});
```

> [!TIP] Uji Fitur 1 Sekarang!
> Klik tombol **Mode Gelap** di kanan atas Preview! Seketika seluruh halaman berubah gelap, dan teks tombol berubah menjadi **Mode Terang**. Klik lagi untuk kembali terang!

---

## Langkah 7 - Fitur 2: Tombol Suka & Reset (`app.js`)

Masih di tab **`app.js`**, di bawah komentar `// LANGKAH 7: ...`, ketik kode penghitung klik berikut:

```js
const btnLike = document.querySelector('#btn-like');
const btnReset = document.querySelector('#btn-reset');
const likeCount = document.querySelector('#like-count');
const likeNote = document.querySelector('#like-note');

let jumlahSuka = 0;

btnLike.addEventListener('click', () => {
  jumlahSuka = jumlahSuka + 1;
  likeCount.textContent = jumlahSuka;
  likeNote.textContent = `Terima kasih! Karya ini sudah disukai sebanyak ${jumlahSuka} kali.`;
});

btnReset.addEventListener('click', () => {
  jumlahSuka = 0;
  likeCount.textContent = jumlahSuka;
  likeNote.textContent = 'Penghitung suka berhasil di-reset ke 0.';
});
```

> [!TIP] Uji Fitur 2 Sekarang!
> Klik tombol **Suka Karya Ini** beberapa kali — angka langsung naik dan kalimat di bawahnya ikut berubah. Klik **Reset** untuk mengembalikan ke `0`!

---

## Langkah 8 - Fitur 3: Respon Form Sapaan Tanpa Reload (`app.js`)

Masih di tab **`app.js`**, di bawah komentar `// LANGKAH 8: ...`, ketik kode berikut. Perhatikan `event.preventDefault();` yang mencegah halaman me-reload saat form dikirim:

```js
const greetForm = document.querySelector('#greet-form');
const inputNama = document.querySelector('#input-nama');
const greetOutput = document.querySelector('#greet-output');

greetForm.addEventListener('submit', (event) => {
  event.preventDefault();
  const nama = inputNama.value.trim();

  if (nama === '') {
    greetOutput.textContent = 'Silakan ketik nama Anda terlebih dahulu.';
    return;
  }

  greetOutput.textContent = `Halo, ${nama}! Selamat datang di halaman interaktif JavaScript.`;
  inputNama.value = '';
});
```

> [!TIP] Uji Fitur 3 Sekarang!
> Ketik nama Anda di kotak input, klik **Sapa Saya**, dan lihat kotak hijau di bawah langsung menyapa nama Anda tanpa halaman berkedip/reload!

---

## Langkah 9 - Eksperimen & Tantangan Modifikasi Mandiri (Unik per Mahasiswa)

> [!PENTING] Aturan Karya Unik — Tidak Boleh Sama dengan Teman Lain!
> Setiap mahasiswa wajib memodifikasi perilaku JavaScript dan tampilan halaman ini sesuai **NIM masing-masing** agar tidak ada dua mahasiswa yang memiliki interaksi maupun hasil yang sama.

### 1. Identitas & NIM Wajib Tampil (`index.html` & `app.js`)
- Ubah `.badge` menjadi: `Pertemuan 13 · [Nama Lengkap Anda] ([NIM Anda])`.
- Ubah `.footer-note` menjadi: `Dibuat oleh [Nama Lengkap] ([NIM]) · Pertemuan 13`.
- Ubah pesan sambutan di `app.js` (Langkah 8) agar menyertakan nama Anda sebagai pembuat halaman, contoh: `Halo, ${nama}! Terima kasih sudah berkunjung ke web milik [Nama Anda].`

### 2. Warna Tema Utama Mengikuti Digit Terakhir NIM (`styles.css`)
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

### 3. Logika Penghitung Khusus Mengikuti NIM Genap / Ganjil (`app.js`)
- **NIM Genap (0, 2, 4, 6, 8):** Ubah penambahan tombol Suka agar naik **+2 setiap kali klik** (`jumlahSuka = jumlahSuka + 2;`), dan tampilkan pesan khusus jika `jumlahSuka >= 10` (contoh: `Luar biasa! Sudah mencapai 10+ poin apresiasi!`).
- **NIM Ganjil (1, 3, 5, 7, 9):** Tambahkan **1 tombol baru** `Kurangi (-1)` di sebelah tombol Suka yang mengurangi `jumlahSuka` sebanyak 1 (dengan syarat `if (jumlahSuka > 0)` agar tidak minus).

### 4. Tambahan Interaksi Unik Mengikuti Digit ke-2 dari Belakang NIM (`index.html` & `app.js`)
Tambahkan **1 tombol kecil atau input ekstra** sesuai **angka kedua dari belakang NIM Anda**:
- **Angka 0 atau 5:** Tambahkan tombol **"Tampilkan Kutipan Semangat"** yang saat diklik menampilkan kutipan favorit Anda di kotak output.
- **Angka 1 atau 6:** Tambahkan input **Jurusan / Kelas** di form sapaan, lalu tampilkan bersama nama di pesan sambutan (`Halo [Nama] dari [Jurusan]!`).
- **Angka 2 atau 7:** Tambahkan tombol **"Ubah Ukuran Teks"** yang men-toggle class `.teks-besar` (memperbesar ukuran huruf deskripsi menjadi `18px`).
- **Angka 3 atau 8:** Tambahkan tombol **"Sembunyikan / Tampilkan Catatan"** yang menyembunyikan/memunculkan elemen `#like-note`.
- **Angka 4 atau 9:** Tambahkan input **Hobi** di form sapaan, lalu tampilkan balasan: `Halo [Nama]! Keren sekali hobi [Hobi]-nya!`.

> [!PERHATIAN] Pemeriksaan Keaslian Karya
> Kombinasi **Identitas NIM + Warna Tema + Logika Penghitung (Genap/Ganjil) + Fitur Tambahan (Digit ke-2 NIM)** memastikan setiap mahasiswa menulis logika JavaScript yang unik. Uji semua tombol di Preview sebelum mengerjakan **Mini Kuis**!

<!-- LABWEB_QUIZ_JSON
[
  {
    "question_text": "Perintah JavaScript apa yang digunakan untuk mengambil elemen tombol dengan id=\"btn-like\" dari HTML?",
    "options": [
      {
        "key": "a",
        "text": "document.querySelector('#btn-like')"
      },
      {
        "key": "b",
        "text": "window.alert('#btn-like')"
      },
      {
        "key": "c",
        "text": "css.select('btn-like')"
      },
      {
        "key": "d",
        "text": "html.find('btn-like')"
      }
    ],
    "correct_key": "a",
    "explanation": "document.querySelector('#btn-like') mencari elemen HTML yang memiliki id=\"btn-like\" menggunakan selector CSS."
  },
  {
    "question_text": "Apa fungsi dari document.body.classList.toggle('dark-mode')?",
    "options": [
      {
        "key": "a",
        "text": "Menghapus seluruh isi halaman"
      },
      {
        "key": "b",
        "text": "Menambahkan class dark-mode jika belum ada, dan menghapusnya jika sudah ada"
      },
      {
        "key": "c",
        "text": "Mengubah judul tab browser"
      },
      {
        "key": "d",
        "text": "Memuat ulang halaman secara otomatis"
      }
    ],
    "correct_key": "b",
    "explanation": "classList.toggle() sangat praktis untuk tombol sakelar seperti Mode Gelap/Terang karena otomatis menambah atau menghapus class."
  },
  {
    "question_text": "Mengapa kita memanggil event.preventDefault() di dalam listener submit pada formulir?",
    "options": [
      {
        "key": "a",
        "text": "Agar halaman tidak me-reload saat tombol kirim diklik, sehingga pesan sapaan bisa langsung ditampilkan JavaScript"
      },
      {
        "key": "b",
        "text": "Agar pengguna tidak bisa mengetik di kolom input"
      },
      {
        "key": "c",
        "text": "Untuk menghapus seluruh file CSS"
      },
      {
        "key": "d",
        "text": "Agar tombol kirim menghilang"
      }
    ],
    "correct_key": "a",
    "explanation": "Secara bawaan, submit form me-reload halaman. event.preventDefault() mencegah reload agar JavaScript bisa memproses input langsung di layar."
  }
]
-->
