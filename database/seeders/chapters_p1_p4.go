package seeders

import "app/models"

func chaptersP1ToP4() []chapterSeed {
	return []chapterSeed{
		{
			MeetingNumber: 1,
			Title:         "Pengantar Web, Client-Server & Setup Git",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p1-arsitektur-web-http",
					Title:            "Cara Kerja Web: Client-Server, DNS, HTTP & Rendering Browser",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 40,
					ContentMD: `Sebelum menulis baris kode pertama, setiap pengembang web wajib memahami **apa yang sebenarnya terjadi di balik layar** sejak pengguna mengetik sebuah alamat URL hingga tampilan halaman muncul utuh di layar browser. Pemahaman ini akan menjadi fondasi utama ketika Anda melakukan *debugging* error jaringan, CORS, aset gagal muat, maupun integrasi API pada pertemuan-pertemuan selanjutnya.

## Langkah 1 - Memahami Arsitektur Client-Server & Anatomi URL

Aplikasi web bekerja di atas arsitektur **Client–Server**:
- **Client (Frontend)**: Perangkat lunak yang berjalan di sisi pengguna—biasanya web browser seperti Chrome, Firefox, atau Safari. Tugasnya mengirim permintaan (*request*), menerima dokumen HTML/CSS/JS/JSON, lalu merendernya menjadi antarmuka visual yang interaktif.
- **Server (Backend)**: Komputer yang berjalan terus-menerus untuk menerima permintaan, menjalankan logika bisnis, mengambil/menyimpan data dari basis data (seperti PostgreSQL), lalu mengirimkan balasan (*response*).

Perhatikan anatomi sebuah URL standar:

` + "```text:anatomi-url" + `
https://portal.kampus.ac.id:443/mata-kuliah/pemweb?pertemuan=1&kelas=AK24#latihan
└─┬─┘   └────────┬────────┘ └┬┘└─────────┬────────┘└──────────┬──────────┘└──┬───┘
Protokol      Domain        Port        Path            Query String       Fragment
` + "```" + `

1. **Protokol (` + "`https://`" + `)**: Aturan komunikasi terenkripsi (TLS/SSL) agar data tidak disadap di tengah jalan.
2. **Domain (` + "`portal.kampus.ac.id`" + `)**: Nama ramah manusia yang akan diterjemahkan oleh **DNS (Domain Name System)** menjadi alamat IP numerik (misalnya ` + "`103.145.22.10`" + `).
3. **Path (` + "`/mata-kuliah/pemweb`" + `)**: Lokasi sumber daya (*resource*) yang diminta pada server.
4. **Query String (` + "`?pertemuan=1&kelas=AK24`" + `)**: Parameter tambahan untuk pencarian, filter, atau paginasi.
5. **Fragment (` + "`#latihan`" + `)**: Penanda bagian tertentu di dalam halaman yang sama (diproses lokal oleh browser, tidak dikirim ke server).

## Langkah 2 - Siklus HTTP Request, Response & Kode Status

Komunikasi antara client dan server menggunakan protokol **HTTP (Hypertext Transfer Protocol)**. Setiap permintaan memiliki **Method** yang menyatakan niat aksi:
- ` + "`GET`" + ` — Mengambil data atau halaman (tidak mengubah data di server).
- ` + "`POST`" + ` — Mengirim data baru (misalnya form login, registrasi, atau tambah produk).
- ` + "`PUT`" + ` / ` + "`PATCH`" + ` — Memperbarui data yang sudah ada.
- ` + "`DELETE`" + ` — Menghapus data tertentu.

Server selalu membalas dengan **HTTP Status Code** 3 digit yang wajib Anda hafal kelompoknya:
- **2xx (Sukses)**: ` + "`200 OK`" + ` (berhasil), ` + "`201 Created`" + ` (data baru berhasil dibuat).
- **3xx (Redirect)**: ` + "`301 Moved Permanently`" + `, ` + "`302 Found`" + ` (dialihkan ke URL lain, misalnya setelah login berhasil).
- **4xx (Kesalahan Client)**: ` + "`400 Bad Request`" + ` (input tidak valid), ` + "`401 Unauthorized`" + ` (belum login), ` + "`403 Forbidden`" + ` (login tapi tidak punya hak akses), ` + "`404 Not Found`" + ` (halaman tidak ada).
- **5xx (Kesalahan Server)**: ` + "`500 Internal Server Error`" + ` (bug atau crash di backend), ` + "`503 Service Unavailable`" + ` (server sedang penuh/maintenance).

### Praktik Inspeksi HTTP di Terminal & Chrome DevTools

Buka terminal di laptop Anda (atau Terminal bawaan VS Code dengan ` + "`Ctrl+~`" + `), lalu jalankan perintah ` + "`curl -I`" + ` untuk melihat header HTTP mentah tanpa mengunduh seluruh isi HTML:

` + "```bash:terminal" + `
# Menampilkan HTTP status & header response dari server MDN
curl -I https://developer.mozilla.org/en-US/

# Mencoba endpoint REST API JSON publik (akan dipakai lagi di Pertemuan 9)
curl -s https://dummyjson.com/products/1
` + "```" + `

Selanjutnya, lakukan eksperimen di **Chrome DevTools**:
1. Buka tab baru di Google Chrome dan tekan **F12** (Windows/Linux) atau **Cmd + Option + I** (macOS).
2. Pindah ke tab **Network**, lalu centang opsi **Disable cache**.
3. Kunjungi sebuah situs (misalnya ` + "`https://developer.mozilla.org`" + `).
4. Amati daftar file yang diunduh: dokumen ` + "`document`" + ` (HTML) selalu datang pertama, lalu browser mem-parsing HTML dan otomatis meminta file ` + "`stylesheet`" + ` (CSS), ` + "`script`" + ` (JS), gambar, dan font.
5. Klik baris pertama pada daftar Network, lalu periksa tab **Headers** (*Request Headers* vs *Response Headers*) dan **Preview**.

## Langkah 3 - Bagaimana Browser Merender Halaman (Critical Rendering Path)

Setelah file HTML diterima browser, layar tidak langsung tergambar begitu saja. Browser menjalankan 5 tahap utama:
1. **DOM Construction**: Browser membaca tag HTML dari atas ke bawah lalu membentuk pohon objek bernama **DOM (Document Object Model)**.
2. **CSSOM Construction**: Browser membaca seluruh aturan CSS lalu membentuk pohon gaya **CSSOM**.
3. **Render Tree**: Browser menggabungkan DOM + CSSOM dan membuang elemen tersembunyi (seperti ` + "`display: none`" + ` atau ` + "`<head>`" + `).
4. **Layout (Reflow)**: Browser menghitung koordinat posisi ` + "`(x, y)`" + ` dan ukuran piksel tiap kotak sesuai lebar layar.
5. **Paint & Composite**: Browser menggambar teks, warna, bayangan, dan gambar ke piksel layar.

## Langkah 4 - Praktik Setup VS Code & Membuat Halaman Profil Pertama

Pastikan Anda sudah memasang **Visual Studio Code** beserta 3 ekstensi wajib untuk semester ini:
1. **Live Server** (Ritwick Dey) — menjalankan server lokal dengan *auto-reload*.
2. **Prettier - Code Formatter** — merapikan indentasi kode otomatis saat menyimpan (` + "`Format On Save`" + `).
3. **Auto Rename Tag** — mengubah tag penutup HTML otomatis saat tag pembuka diedit.

Sekarang buat folder baru bernama ` + "`pertemuan-01`" + `, buka di VS Code, buat berkas ` + "`index.html`" + `, lalu ketikkan kode berikut (usahakan **diketik langsung**, bukan sekadar copy-paste agar terbiasa dengan struktur tag):

` + "```html:pertemuan-01/index.html" + `
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <meta name="description" content="Halaman latihan pertemuan 1 Pemrograman Web" />
  <title>Pertemuan 1 — Profil Mahasiswa Web</title>
</head>
<body>
  <header>
    <h1>Halo, Saya Sedang Belajar Pemrograman Web!</h1>
    <p>Praktikum mandiri membangun fondasi aplikasi web modern dari nol.</p>
  </header>

  <main>
    <section>
      <h2>Biodata Singkat</h2>
      <ul>
        <li><strong>Nama:</strong> Ganti dengan Nama Lengkap Anda</li>
        <li><strong>NIM:</strong> Ganti dengan NIM Anda</li>
        <li><strong>Target Semester Ini:</strong> Membangun dan mempublikasikan aplikasi web online</li>
      </ul>
    </section>

    <section>
      <h2>Checklist Lingkungan Kerja</h2>
      <ol>
        <li>VS Code + ekstensi Live Server terpasang.</li>
        <li>Berhasil membuka halaman ini melalui alamat <code>http://127.0.0.1:5500</code>.</li>
        <li>Berhasil melihat status <code>200 OK</code> pada tab Network di DevTools.</li>
      </ol>
    </section>
  </main>

  <footer>
    <p>&copy; 2026 Praktikum Pemrograman Web</p>
  </footer>
</body>
</html>
` + "```" + `

### Uji Coba & Verifikasi Mandiri
1. Klik kanan file ` + "`index.html`" + ` di VS Code lalu pilih **Open with Live Server**.
2. Perhatikan alamat di address bar: harus berawalan ` + "`http://127.0.0.1:5500/...`" + `, bukan ` + "`file:///...`" + `.
3. Ubah teks Nama & NIM Anda, tekan **Ctrl+S / Cmd+S**, dan pastikan browser otomatis memuat ulang tanpa perlu menekan tombol refresh.
4. Buka DevTools → tab **Elements** dan amati pohon DOM yang terbentuk dari kode HTML Anda.`,
					Questions: []quizSeed{
						{
							QuestionText: "Kode status HTTP manakah yang menandakan pengguna sudah login tetapi tidak memiliki izin untuk mengakses halaman tersebut?",
							Options: []models.QuizOption{
								{Key: "a", Text: "200 OK"},
								{Key: "b", Text: "302 Found"},
								{Key: "c", Text: "403 Forbidden"},
								{Key: "d", Text: "500 Internal Server Error"},
							},
							CorrectKey:  "c",
							Explanation: "403 Forbidden berarti server memahami identitas pengguna namun menolak akses karena otorisasi/hak akses tidak mencukupi.",
						},
						{
							QuestionText: "Apa peran utama DNS (Domain Name System) dalam siklus pemuatan sebuah halaman web?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Mengompilasi kode CSS menjadi JavaScript"},
								{Key: "b", Text: "Menerjemahkan nama domain menjadi alamat IP server tujuan"},
								{Key: "c", Text: "Menyimpan seluruh file gambar di komputer pengguna"},
								{Key: "d", Text: "Mengatur tata letak grid pada halaman HTML"},
							},
							CorrectKey:  "b",
							Explanation: "DNS menerjemahkan nama domain yang mudah diingat manusia menjadi alamat IP agar koneksi TCP/HTTP dapat diarahkan ke server yang benar.",
						},
						{
							QuestionText: "Pada tahap Critical Rendering Path, pohon apa yang dibentuk browser dari penggabungan DOM dan CSSOM?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Render Tree"},
								{Key: "b", Text: "Database Tree"},
								{Key: "c", Text: "Git Commit Tree"},
								{Key: "d", Text: "DNS Cache Tree"},
							},
							CorrectKey:  "a",
							Explanation: "Browser menggabungkan struktur elemen (DOM) dan aturan gaya (CSSOM) menjadi Render Tree sebelum menghitung Layout dan Paint.",
						},
					},
				},
				{
					Slug:             "p1-git-dasar-github",
					Title:            "Praktik Lengkap Git, .gitignore & Push Repositori ke GitHub",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 35,
					ContentMD: `Seorang developer tidak pernah menyimpan versi proyek dengan menamai folder ` + "`tugas_final_v2_revisi_banget`" + `. Kita menggunakan **Git** sebagai *Distributed Version Control System* untuk mencatat setiap perubahan kode secara terstruktur dan **GitHub** sebagai tempat penyimpanan jarak jauh (*remote repository*) sekaligus portofolio publik.

## Langkah 1 - Memahami 3 Area Utama di Git

Agar tidak bingung ketika memakai perintah Git, bayangkan 3 ruang kerja berikut:
1. **Working Directory**: Folder proyek biasa di laptop Anda tempat Anda mengedit file di VS Code.
2. **Staging Area (Index)**: "Keranjang belanja" berisi daftar perubahan yang Anda pilih secara sadar melalui ` + "`git add`" + ` untuk dimasukkan ke snapshot berikutnya.
3. **Local Repository (` + "`.git`" + `)**: Riwayat permanen seluruh *commit* yang sudah disimpan melalui ` + "`git commit`" + `.

## Langkah 2 - Konfigurasi Identitas Git (Cukup Sekali per Laptop)

Buka terminal dan periksa apakah Git sudah terpasang, lalu atur nama dan email Anda (gunakan email yang sama dengan akun GitHub Anda agar kontribusi tercatat di grafik hijau GitHub):

` + "```bash:terminal" + `
git --version
git config --global user.name "Nama Lengkap Anda"
git config --global user.email "email.anda@contoh.com"
git config --global init.defaultBranch main

# Verifikasi konfigurasi yang tersimpan
git config --list
` + "```" + `

## Langkah 3 - Membuat File .gitignore & Commit Pertama

Sebelum melakukan ` + "`git add .`" + `, biasakan selalu membuat file ` + "`.gitignore`" + ` agar file sampah sistem operasi atau folder berat seperti ` + "`node_modules/`" + ` tidak ikut terunggah ke GitHub.

` + "```text:pertemuan-01/.gitignore" + `
# Sistem operasi
.DS_Store
Thumbs.db

# Dependensi & rahasia lingkungan
node_modules/
.env
dist/
` + "```" + `

Sekarang inisialisasi repositori Git di dalam folder ` + "`pertemuan-01`" + ` dan buat commit pertama dengan format pesan *Conventional Commits*:

` + "```bash:terminal" + `
cd pertemuan-01
git init
git status
git add .gitignore index.html
git commit -m "feat: inisialisasi halaman profil pertemuan 1"
git log --oneline
` + "```" + `

## Langkah 4 - Simulasi Perubahan, Melihat Diff & Push ke GitHub

1. Buka ` + "`index.html`" + `, tambahkan satu paragraf baru mengenai hobi atau bidang minat IT Anda, lalu simpan.
2. Jalankan perintah berikut untuk memeriksa perbedaan baris per baris sebelum di-commit:

` + "```bash:terminal" + `
git status
git diff
git add index.html
git commit -m "docs: tambahkan paragraf minat bidang IT"
git log --oneline
` + "```" + `

3. Masuk ke [github.com](https://github.com), buat **New Repository** bernama ` + "`praktikum-pemweb`" + ` (biarkan kosong tanpa centang README agar tidak bentrok).
4. Hubungkan repositori lokal Anda ke GitHub dan lakukan push:

` + "```bash:terminal" + `
git remote add origin https://github.com/USERNAME_ANDA/praktikum-pemweb.git
git remote -v
git push -u origin main
` + "```" + `

### Troubleshooting Umum Saat Push Pertama
- **Error ` + "`rejected (fetch first)`" + `**: Terjadi jika Anda mencentang *Add a README file* saat membuat repo di GitHub. Solusinya jalankan ` + "`git pull origin main --rebase`" + ` lalu ` + "`git push -u origin main`" + `.
- **Gagal autentikasi password HTTPS**: GitHub tidak lagi menerima password akun biasa di terminal. Gunakan **GitHub CLI (` + "`gh auth login`" + `)** atau **Personal Access Token (PAT)**.`,
					Questions: []quizSeed{
						{
							QuestionText: "Urutan perintah Git yang tepat untuk memindahkan perubahan dari Working Directory ke riwayat commit lokal adalah?",
							Options: []models.QuizOption{
								{Key: "a", Text: "git push → git commit → git add"},
								{Key: "b", Text: "git add <file> → git commit -m \"pesan\""},
								{Key: "c", Text: "git init → git diff → git push"},
								{Key: "d", Text: "git log → git status → git pull"},
							},
							CorrectKey:  "b",
							Explanation: "Perubahan harus dipilih ke Staging Area lewat git add sebelum disimpan sebagai snapshot permanen dengan git commit.",
						},
						{
							QuestionText: "Apa fungsi utama file `.gitignore` di dalam sebuah proyek web?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Menghapus file proyek secara otomatis setiap malam"},
								{Key: "b", Text: "Memberi tahu Git file/folder mana yang tidak perlu dilacak dan tidak diunggah ke repositori"},
								{Key: "c", Text: "Mengenkripsi seluruh file HTML sebelum dibuka browser"},
								{Key: "d", Text: "Menggantikan fungsi file index.html"},
							},
							CorrectKey:  "b",
							Explanation: ".gitignore mencegah file sensitif (.env), sampah OS (.DS_Store), dan dependensi besar (node_modules/) masuk ke riwayat Git.",
						},
						{
							QuestionText: "Perintah manakah yang digunakan untuk melihat baris kode apa saja yang berubah sebelum Anda menjalankan `git add`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "git diff"},
								{Key: "b", Text: "git branch -M main"},
								{Key: "c", Text: "git remote -v"},
								{Key: "d", Text: "git init"},
							},
							CorrectKey:  "a",
							Explanation: "git diff menampilkan perbandingan baris yang ditambah (+) dan dihapus (-) di Working Directory terhadap commit terakhir.",
						},
					},
				},
				{
					Slug:             "p1-ekstensi-branch-pr",
					Title:            "Ekstensi: Feature Branch, Merge & Pull Request Workflow",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Buat branch baru (misal feat/halaman-kontak), lakukan minimal 2 commit terpisah, push ke GitHub, lalu buka & merge Pull Request. Tempelkan tautan repositori atau Pull Request GitHub Anda di sini.",
					MinQuizScore:     100,
					EstimatedMinutes: 35,
					ContentMD: `Dalam tim rekayasa perangkat lunak modern, branch ` + "`main`" + ` dijaga agar selalu stabil dan siap *deploy*. Setiap fitur baru atau perbaikan bug wajib dikerjakan di **branch terpisah** lalu digabungkan melalui **Pull Request (PR)** agar dapat direview terlebih dahulu.

## Langkah 1 - Membuat & Berpindah ke Feature Branch

Pastikan Anda berada di branch ` + "`main`" + ` yang bersih (` + "`git status`" + ` menunjukkan *nothing to commit*), lalu buat branch fitur baru:

` + "```bash:terminal" + `
git checkout -b feat/bagian-kontak

# Pastikan tanda bintang (*) sekarang berada di branch feat/bagian-kontak
git branch
` + "```" + `

## Langkah 2 - Menambahkan Fitur & Melakukan Commit Terstruktur

Tambahkan sebuah ` + "`<section id=\"kontak\">`" + ` berisi informasi email, tautan GitHub, dan jadwal belajar Anda di ` + "`index.html`" + `, lalu buat commit yang fokus dan deskriptif:

` + "```bash:terminal" + `
git add index.html
git commit -m "feat(profil): tambahkan bagian informasi kontak"
git push -u origin feat/bagian-kontak
` + "```" + `

## Langkah 3 - Membuat Pull Request & Menyinkronkan Kembali Branch Lokal

1. Buka halaman repositori Anda di GitHub—akan muncul banner kuning **Compare & pull request**.
2. Klik tombol tersebut, tulis judul PR yang jelas (misal ` + "`Feat: Tambahkan Bagian Kontak pada Halaman Profil`" + `), dan jelaskan daftar perubahan pada deskripsi.
3. Klik **Create pull request**, periksa tab **Files changed** untuk memastikan tidak ada file tak perlu yang terbawa, lalu klik **Merge pull request**.
4. Kembali ke terminal VS Code untuk menyinkronkan branch ` + "`main`" + ` lokal dan menghapus branch fitur yang sudah selesai:

` + "```bash:terminal" + `
git checkout main
git pull origin main
git branch -d feat/bagian-kontak
git log --oneline --graph
` + "```" + `

## Langkah 4 - Memahami Cara Menyelesaikan Merge Conflict

Jika dua branch mengubah baris yang sama di satu file, Git akan menandai area konflik seperti ini:

` + "```html:contoh-konflik.html" + `
<<<<<<< HEAD
<h1>Judul dari Branch Main</h1>
=======
<h1>Judul dari Branch Fitur</h1>
>>>>>>> feat/bagian-kontak
` + "```" + `

Untuk menyelesaikannya: pilih baris yang benar (atau gabungkan keduanya), hapus ketiga penanda ` + "`<<<<<<<`" + `, ` + "`=======`" + `, ` + "`>>>>>>>`" + `, simpan file, lalu jalankan ` + "`git add`" + ` dan ` + "`git commit`" + `.`,
				},
			},
		},
		{
			MeetingNumber: 2,
			Title:         "HTML5 Semantik, Formulir & Aksesibilitas",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p2-html5-semantik",
					Title:            "Struktur HTML5 Semantik, Tabel Data & Formulir Validasi Bawaan",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `Salah satu kesalahan paling umum pemula adalah membungkus seluruh halaman hanya dengan tag ` + "`<div>`" + ` (*div soup*). Meskipun secara visual bisa diatur dengan CSS, struktur non-semantik menyulitkan mesin pencari memahami konten utama dan membuat pengguna disabilitas netra yang memakai *screen reader* tersesat.

## Langkah 1 - Peta Elemen Semantik HTML5

Gunakan tag yang menjelaskan **peran kontennya**:
- ` + "`<header>`" + `: Bagian kepala halaman atau kepala sebuah artikel (logo, judul, navigasi atas).
- ` + "`<nav>`" + `: Kumpulan tautan navigasi utama (jangan bungkus semua link biasa dengan ` + "`<nav>`" + `).
- ` + "`<main>`" + `: Konten inti unik dari halaman tersebut (**hanya boleh ada 1** per halaman).
- ` + "`<section>`" + `: Pengelompokan tematik konten yang memiliki heading (` + "`<h2>`" + `–` + "`<h6>`" + `).
- ` + "`<article>`" + `: Konten mandiri yang tetap bermakna bila dipindahkan keluar halaman (berita, kartu produk, postingan blog).
- ` + "`<aside>`" + `: Informasi pelengkap di samping konten utama (sidebar, catatan tambahan).
- ` + "`<footer>`" + `: Catatan kaki (hak cipta, alamat, tautan kontak).

### Aturan Hierarki Heading
- Gunakan ` + "`<h1>`" + ` hanya sekali sebagai judul utama halaman.
- Jangan melompati tingkatan heading (misal dari ` + "`<h1>`" + ` langsung ke ` + "`<h4>`" + ` hanya karena ingin huruf lebih kecil—ukuran huruf diatur dengan CSS, bukan dengan memilih tag heading!).

## Langkah 2 - Membangun Tabel Data & Formulir HTML5 yang Benar

Formulir modern memiliki validasi bawaan browser yang sangat kuat tanpa perlu satu baris JavaScript pun:
- ` + "`required`" + `: Wajib diisi sebelum form bisa dikirim.
- ` + "`type=\"email\"`" + `, ` + "`type=\"number\"`" + `, ` + "`type=\"date\"`" + `, ` + "`type=\"url\"`" + `: Memunculkan keyboard yang sesuai di HP dan memvalidasi format otomatis.
- ` + "`minlength`" + `, ` + "`maxlength`" + `, ` + "`min`" + `, ` + "`max`" + `, ` + "`pattern`" + `: Membatasi panjang atau pola karakter (misalnya NIM 8 digit angka: ` + "`pattern=\"[0-9]{8}\"`" + `).

## Langkah 3 - Praktik Lengkap: Portal Layanan Klinik Digital Kampus

Buat folder ` + "`pertemuan-02`" + ` dan berkas ` + "`index.html`" + `, lalu ketikkan struktur lengkap berikut (halaman ini akan kita beri gaya visual pada Pertemuan 3!):

` + "```html:pertemuan-02/index.html" + `
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Klinik Digital Kampus — Portal Layanan Mahasiswa</title>
</head>
<body>
  <header>
    <div>
      <strong>Klinik Kampus</strong>
      <span>Layanan Kesehatan Terpadu Mahasiswa</span>
    </div>
    <nav aria-label="Navigasi utama">
      <ul>
        <li><a href="#beranda">Beranda</a></li>
        <li><a href="#jadwal">Jadwal Dokter</a></li>
        <li><a href="#daftar">Daftar Antrean</a></li>
      </ul>
    </nav>
  </header>

  <main>
    <section id="beranda">
      <h1>Layanan Pemeriksaan Cepat &amp; Terjadwal</h1>
      <p>
        Mahasiswa dapat memantau jadwal dokter praktik dan mendaftar nomor antrean secara daring
        sebelum datang ke klinik kampus.
      </p>
      <figure>
        <img
          src="https://images.unsplash.com/photo-1519494026892-80bbd2d6fd0d?w=900"
          alt="Ruang tunggu klinik kesehatan kampus yang bersih dan terang"
          width="600"
          loading="lazy"
        />
        <figcaption>Fasilitas ruang pelayanan kesehatan mahasiswa buka Senin–Jumat.</figcaption>
      </figure>
    </section>

    <section id="jadwal">
      <h2>Jadwal Dokter Praktik Minggu Ini</h2>
      <table>
        <caption>Daftar Poli &amp; Jam Layanan Aktif</caption>
        <thead>
          <tr>
            <th scope="col">Poli Layanan</th>
            <th scope="col">Dokter Bertugas</th>
            <th scope="col">Hari</th>
            <th scope="col">Jam Praktik</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>Poli Umum</td>
            <td>dr. Andi Rahman</td>
            <td>Senin – Rabu</td>
            <td>08:00 – 12:00 WITA</td>
          </tr>
          <tr>
            <td>Poli Gigi</td>
            <td>drg. Sitti Rahma</td>
            <td>Selasa &amp; Kamis</td>
            <td>09:00 – 13:00 WITA</td>
          </tr>
          <tr>
            <td>Konseling Psikologi</td>
            <td>Nurul Hidayah, M.Psi</td>
            <td>Jumat</td>
            <td>08:30 – 11:30 WITA</td>
          </tr>
        </tbody>
      </table>
    </section>

    <section id="daftar">
      <h2>Formulir Pendaftaran Antrean</h2>
      <form action="#" method="post">
        <div>
          <label for="nim">NIM Mahasiswa *</label>
          <input
            id="nim"
            name="nim"
            type="text"
            inputmode="numeric"
            pattern="[0-9]{8,12}"
            placeholder="Contoh: 24010001"
            required
          />
        </div>

        <div>
          <label for="nama">Nama Lengkap *</label>
          <input id="nama" name="nama" type="text" minlength="3" required />
        </div>

        <div>
          <label for="email">Email Aktif *</label>
          <input id="email" name="email" type="email" placeholder="nama@kampus.ac.id" required />
        </div>

        <div>
          <label for="poli">Pilih Poli Layanan *</label>
          <select id="poli" name="poli" required>
            <option value="">-- Pilih Poli --</option>
            <option value="umum">Poli Umum</option>
            <option value="gigi">Poli Gigi</option>
            <option value="konseling">Konseling Psikologi</option>
          </select>
        </div>

        <div>
          <label for="tanggal">Tanggal Kunjungan *</label>
          <input id="tanggal" name="tanggal" type="date" required />
        </div>

        <div>
          <label for="keluhan">Keluhan Singkat</label>
          <textarea
            id="keluhan"
            name="keluhan"
            rows="4"
            placeholder="Ceritakan keluhan singkat Anda..."
          ></textarea>
        </div>

        <button type="submit">Kirim Pendaftaran Antrean</button>
      </form>
    </section>
  </main>

  <footer>
    <p>&copy; 2026 Unit Layanan Kesehatan Kampus · Praktikum Pemrograman Web</p>
  </footer>
</body>
</html>
` + "```" + `

## Langkah 4 - Uji Coba Validasi Form Tanpa JavaScript

1. Buka ` + "`pertemuan-02/index.html`" + ` dengan **Live Server**.
2. Langsung klik tombol **Kirim Pendaftaran Antrean** dalam keadaan kosong—amati browser otomatis memfokuskan input pertama yang kosong dan menampilkan pesan peringatan.
3. Coba masukkan huruf pada kolom **NIM** lalu submit—atribut ` + "`pattern=\"[0-9]{8,12}\"`" + ` akan menolak input yang bukan 8–12 digit angka.
4. Klik tulisan label **Email Aktif**—kursor harus otomatis melompat masuk ke kotak input email. Jika tidak, periksa kecocokan atribut ` + "`for`" + ` dan ` + "`id`" + `.`,
					Questions: []quizSeed{
						{
							QuestionText: "Mengapa setiap `<input>` pada formulir harus dipasangkan dengan `<label for=\"id_yang_sama\">`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Agar ukuran file HTML lebih kecil"},
								{Key: "b", Text: "Membantu pembaca layar (screen reader) mengenali fungsi input dan memperluas area klik fokus"},
								{Key: "c", Text: "Syarat wajib agar warna tombol berubah"},
								{Key: "d", Text: "Menggantikan atribut name saat mengirim form"},
							},
							CorrectKey:  "b",
							Explanation: "Pengaitan for/id membuat teknologi bantu dapat membacakan nama kolom dan memudahkan pengguna mengklik teks label untuk memfokuskan input.",
						},
						{
							QuestionText: "Apa fungsi atribut `scope=\"col\"` pada elemen `<th>` di dalam `<thead>`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Menandai bahwa sel header tersebut adalah judul untuk seluruh kolom di bawahnya"},
								{Key: "b", Text: "Mengubah lebar kolom menjadi 100%"},
								{Key: "c", Text: "Mengurutkan data tabel secara otomatis"},
								{Key: "d", Text: "Menyembunyikan tabel di layar HP"},
							},
							CorrectKey:  "a",
							Explanation: "scope=\"col\" memberi konteks semantik bagi pembaca layar untuk mengaitkan setiap sel data <td> dengan judul kolomnya.",
						},
						{
							QuestionText: "Manakah aturan penggunaan elemen `<main>` yang benar menurut spesifikasi HTML5?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Boleh dipasang di dalam setiap <div>"},
								{Key: "b", Text: "Hanya muncul satu kali untuk membungkus konten utama unik halaman"},
								{Key: "c", Text: "Digunakan khusus untuk membuat daftar navigasi footer"},
								{Key: "d", Text: "Hanya digunakan untuk menampilkan gambar"},
							},
							CorrectKey:  "b",
							Explanation: "Elemen <main> menandai wilayah konten inti yang unik pada dokumen dan hanya boleh ada satu elemen <main> yang tampak.",
						},
					},
				},
				{
					Slug:             "p2-ekstensi-aksesibilitas-aria",
					Title:            "Ekstensi: Aksesibilitas Keyboard, Skip Link, Fieldset & ARIA",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 30,
					ContentMD: `Aksesibilitas web (*a11y*) bukan fitur opsional—ia adalah standar kualitas rekayasa *Front-End* profesional. Situs yang aksesibel juga jauh lebih mudah digunakan oleh *power user* yang terbiasa bernavigasi cepat dengan keyboard.

## Langkah 1 - Menambahkan Skip Link & Pengelompokan Form

Tambahkan tautan *Skip to Main Content* sebagai elemen paling pertama di dalam ` + "`<body>`" + ` agar pengguna keyboard tidak perlu menekan ` + "`Tab`" + ` melewati seluruh menu setiap kali berpindah halaman. Kelompokkan pilihan radio/checkbox menggunakan ` + "`<fieldset>`" + ` dan ` + "`<legend>`" + `.

` + "```html:pertemuan-02/form-aksesibel.html" + `
<a href="#konten-utama" class="skip-link">Lewati langsung ke konten utama</a>

<main id="konten-utama" tabindex="-1">
  <form aria-describedby="petunjuk-form">
    <p id="petunjuk-form">Seluruh kolom bertanda * wajib diisi sebelum pengiriman.</p>

    <fieldset>
      <legend>Pilih Jalur Kelas Praktikum *</legend>
      <label>
        <input type="radio" name="kelas" value="ak24" required />
        AK 24 — Ilmu Komputer (Front End)
      </label>
      <label>
        <input type="radio" name="kelas" value="as25" />
        AS 25 — Sistem Informasi (Pemrograman Web)
      </label>
    </fieldset>

    <div role="status" aria-live="polite" id="status-kirim"></div>
  </form>
</main>
` + "```" + `

## Langkah 2 - Aturan Emas Penggunaan ARIA

1. **Aturan Pertama ARIA**: Jangan gunakan atribut ARIA bila sudah tersedia elemen HTML native (gunakan ` + "`<button>`" + `, bukan ` + "`<div role=\"button\">`" + `).
2. Gunakan ` + "`aria-label`" + ` pada tombol yang hanya berisi ikon tanpa teks (misalnya tombol tutup ` + "`×`" + ` atau ikon pencarian).
3. Gunakan ` + "`aria-live=\"polite\"`" + ` pada area pesan notifikasi dinamis agar perubahan status dibacakan ke pengguna tanpa memutus fokus.

## Langkah 3 - Audit Mandiri dengan Keyboard & W3C Validator

1. Tutup atau lepaskan mouse Anda, lalu tekan tombol **Tab** berulang kali di halaman ` + "`pertemuan-02/index.html`" + `. Pastikan urutan fokus mengalir logis dari atas ke bawah.
2. Tempel kode HTML Anda ke [validator.w3.org](https://validator.w3.org/#validate_by_input) dan perbaiki seluruh error hingga berstatus hijau (*Document checking completed. No errors or warnings*).`,
					Questions: []quizSeed{
						{
							QuestionText: "Menurut Aturan Pertama ARIA, kapan sebaiknya kita menggunakan `<button>` dibanding `<div role=\"button\">`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Selalu utamakan elemen HTML native `<button>` karena sudah membawa fokus keyboard & aktivasi Enter/Spasi secara otomatis"},
								{Key: "b", Text: "Selalu gunakan `<div>` karena lebih mudah diberi CSS"},
								{Key: "c", Text: "Gunakan `<button>` hanya di dalam `<footer>`"},
								{Key: "d", Text: "Keduanya memiliki perilaku keyboard yang persis sama tanpa JS tambahan"},
							},
							CorrectKey:  "a",
							Explanation: "Elemen native <button> otomatis bisa difokuskan dengan Tab dan diaktifkan dengan Enter/Spasi tanpa perlu menulis tabindex dan event keyboard manual.",
						},
						{
							QuestionText: "Pasangan elemen semantik yang tepat untuk mengelompokkan sekumpulan input radio atau checkbox adalah?",
							Options: []models.QuizOption{
								{Key: "a", Text: "<table> dan <caption>"},
								{Key: "b", Text: "<fieldset> dan <legend>"},
								{Key: "c", Text: "<article> dan <aside>"},
								{Key: "d", Text: "<header> dan <nav>"},
							},
							CorrectKey:  "b",
							Explanation: "<fieldset> mengelompokkan kontrol terkait dan <legend> menjadi keterangan kelompok yang dibacakan sebelum setiap opsi.",
						},
						{
							QuestionText: "Kapan atribut `aria-label` paling diperlukan?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Pada tombol yang hanya menampilkan ikon tanpa teks terlihat (misal tombol ikon pencarian atau tutup)"},
								{Key: "b", Text: "Pada setiap tag `<p>` di halaman"},
								{Key: "c", Text: "Untuk mengganti font menjadi monospace"},
								{Key: "d", Text: "Untuk menentukan warna latar tombol"},
							},
							CorrectKey:  "a",
							Explanation: "Tombol ikon tidak memiliki teks tampak sehingga memerlukan aria-label agar pembaca layar mengetahui tujuan tombol tersebut.",
						},
					},
				},
			},
		},
		{
			MeetingNumber: 3,
			Title:         "CSS3 Fundamental, Box Model & Design Tokens",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p3-box-model-css-variables",
					Title:            "Cascade, Specificity, Box Model & Design Tokens dengan CSS Variables",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `CSS (*Cascading Style Sheets*) bukan sekadar menebak-nebak warna dan ukuran. Memahami tiga pilar utama—**Specificity**, **Box Model**, dan **Design Tokens (CSS Variables)**—akan membuat gaya tampilan Anda rapi, konsisten, dan tidak saling menimpa secara tak terduga.

## Langkah 1 - Memahami Cascade & Specificity

Ketika dua aturan CSS menarget elemen yang sama, browser menentukan pemenangnya berdasarkan bobot **Specificity** (dari terkuat ke terlemah):
1. **Inline style** (` + "`style=\"color: red\"`" + `) — bobot ` + "`(1, 0, 0, 0)`" + ` *(hindari kecuali dinamis via JS)*.
2. **ID selector** (` + "`#header`" + `) — bobot ` + "`(0, 1, 0, 0)`" + `.
3. **Class, attribute, & pseudo-class** (` + "`.btn`" + `, ` + "`[type=\"email\"]`" + `, ` + "`:hover`" + `) — bobot ` + "`(0, 0, 1, 0)`" + `.
4. **Element & pseudo-element** (` + "`p`" + `, ` + "`h1`" + `, ` + "`::before`" + `) — bobot ` + "`(0, 0, 0, 1)`" + `.

> Praktik terbaik: Gunakan **class selector** secara konsisten agar bobot specificity tetap datar dan mudah di-override tanpa perlu memakai ` + "`!important`" + `.

## Langkah 2 - Bedah Tuntas CSS Box Model

Setiap elemen di layar terdiri dari 4 lapisan konsentris:
- **Content**: Area teks atau gambar di dalam elemen.
- **Padding**: Ruang napas di **dalam** kotak antara konten dan garis tepi (*background ikut mewarnai padding*).
- **Border**: Garis tepi kotak.
- **Margin**: Jarak di **luar** kotak yang memisahkan elemen ini dari elemen tetangganya.

Secara default (` + "`box-sizing: content-box`" + `), jika Anda menulis ` + "`width: 320px; padding: 20px; border: 2px solid`" + `, total lebar kotak melar menjadi ` + "`364px`" + ` dan sering merusak tata letak! Karena itu, **selalu awali setiap proyek CSS** dengan reset ` + "`border-box`" + `.

## Langkah 3 - Praktik Lengkap: Menata Halaman Klinik Kampus dengan Design Tokens

Salin folder ` + "`pertemuan-02`" + ` menjadi ` + "`pertemuan-03`" + `, hubungkan Google Fonts **Plus Jakarta Sans** dan berkas ` + "`styles.css`" + ` di dalam ` + "`<head>`" + `, lalu bangun file stylesheet lengkap berikut:

` + "```html:pertemuan-03/head-snippet.html" + `
<link rel="preconnect" href="https://fonts.googleapis.com" />
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
<link
  rel="stylesheet"
  href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;500;600;700&display=swap"
/>
<link rel="stylesheet" href="styles.css" />
` + "```" + `

` + "```css:pertemuan-03/styles.css" + `
/* 1. Reset modern agar ukuran kotak selalu presisi */
*, *::before, *::after {
  box-sizing: border-box;
}

/* 2. Design Tokens terpusat di :root */
:root {
  --color-brand: #0E4D45;
  --color-brand-hover: #0B3E38;
  --color-brand-soft: #ECF2F0;
  --color-accent: #F6D87A;
  --color-canvas: #F5F6F1;
  --color-surface: #FFFFFF;
  --color-border: #E7ECE9;
  --color-input-border: #DCE4E0;
  --color-ink: #112420;
  --color-muted: #526661;

  --radius-card: 20px;
  --radius-input: 12px;
  --radius-pill: 9999px;
  --shadow-card: 0 2px 12px rgba(14, 77, 69, 0.05);
}

/* 3. Tipografi & kanvas dasar */
body {
  margin: 0;
  background-color: var(--color-canvas);
  color: var(--color-ink);
  font-family: 'Plus Jakarta Sans', system-ui, -apple-system, sans-serif;
  line-height: 1.65;
}

header {
  background: linear-gradient(135deg, #0E4D45, #0B3F39);
  color: #FFFFFF;
  padding: 20px 32px;
}

header nav ul {
  list-style: none;
  padding: 0;
  margin: 12px 0 0;
  display: flex;
  gap: 12px;
}

header nav a {
  color: rgba(255, 255, 255, 0.85);
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  padding: 6px 14px;
  border-radius: var(--radius-pill);
  transition: background-color 180ms ease;
}

header nav a:hover,
header nav a:focus-visible {
  background-color: rgba(255, 255, 255, 0.16);
  color: #FFFFFF;
  outline: none;
}

/* 4. Kontainer & kartu konten */
main {
  max-width: 960px;
  margin: 32px auto;
  padding: 0 20px;
}

section {
  background-color: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-card);
  padding: 28px;
  margin-bottom: 24px;
}

h1, h2 {
  margin-top: 0;
  letter-spacing: -0.02em;
}

/* 5. Tabel rapi dan mudah dibaca */
table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 16px;
  font-size: 14px;
}

th, td {
  text-align: left;
  padding: 12px 14px;
  border-bottom: 1px solid var(--color-border);
}

thead th {
  background-color: #FAFBF9;
  color: var(--color-muted);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

tbody tr:hover {
  background-color: var(--color-canvas);
}

/* 6. Formulir & tombol interaktif */
form > div {
  margin-bottom: 16px;
}

label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 6px;
}

input, select, textarea {
  width: 100%;
  padding: 10px 14px;
  font-family: inherit;
  font-size: 14px;
  color: var(--color-ink);
  background-color: #FAFBF9;
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-input);
  transition: border-color 160ms ease, box-shadow 160ms ease;
}

input:focus, select:focus, textarea:focus {
  outline: none;
  background-color: #FFFFFF;
  border-color: var(--color-brand);
  box-shadow: 0 0 0 3px rgba(14, 77, 69, 0.14);
}

button[type="submit"] {
  background-color: var(--color-brand);
  color: #FFFFFF;
  border: none;
  border-radius: var(--radius-pill);
  padding: 12px 24px;
  font-family: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 180ms ease, transform 120ms ease;
}

button[type="submit"]:hover {
  background-color: var(--color-brand-hover);
}

button[type="submit"]:active {
  transform: scale(0.98);
}

footer {
  text-align: center;
  padding: 24px;
  font-size: 13px;
  color: var(--color-muted);
}
` + "```" + `

## Langkah 4 - Inspeksi Box Model di Chrome DevTools

1. Klik kanan salah satu kartu ` + "`<section>`" + ` → pilih **Inspect**.
2. Buka sub-tab **Computed** di panel kanan DevTools.
3. Arahkan kursor pada diagram warna-warni kotak (Biru = Content, Hijau = Padding, Kuning = Border, Oranye = Margin) dan verifikasi bahwa total lebar sesuai perhitungan ` + "`border-box`" + `.`,
					Questions: []quizSeed{
						{
							QuestionText: "Jika sebuah elemen memiliki `width: 300px; padding: 20px; border: 2px solid;` dengan `box-sizing: border-box`, berapakah total lebar visual elemen tersebut?",
							Options: []models.QuizOption{
								{Key: "a", Text: "344px"},
								{Key: "b", Text: "300px"},
								{Key: "c", Text: "256px"},
								{Key: "d", Text: "320px"},
							},
							CorrectKey:  "b",
							Explanation: "box-sizing: border-box memasukkan padding dan border ke dalam nilai width sehingga total lebar tepat 300px.",
						},
						{
							QuestionText: "Manakah selector CSS berikut yang memiliki bobot Specificity PALING TINGGI?",
							Options: []models.QuizOption{
								{Key: "a", Text: "section p"},
								{Key: "b", Text: ".card .title"},
								{Key: "c", Text: "#hero-banner"},
								{Key: "d", Text: "body main h1"},
							},
							CorrectKey:  "c",
							Explanation: "ID selector (#hero-banner) memiliki bobot (0,1,0,0) yang selalu mengalahkan class selector maupun element selector.",
						},
						{
							QuestionText: "Bagaimana sintaks yang benar untuk menggunakan CSS Custom Property `--color-brand` yang dideklarasikan di `:root`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "color: $color-brand;"},
								{Key: "b", Text: "color: var(--color-brand);"},
								{Key: "c", Text: "color: @color-brand;"},
								{Key: "d", Text: "color: theme(color-brand);"},
							},
							CorrectKey:  "b",
							Explanation: "Fungsi var(--nama-token) dipakai untuk membaca nilai CSS Custom Property dan mendukung nilai fallback misal var(--brand, #0E4D45).",
						},
					},
				},
				{
					Slug:             "p3-ekstensi-tema-gelap-css",
					Title:            "Ekstensi: Mode Gelap Adaptif & Audit Kontras WCAG AA",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Implementasikan tema gelap berbasis CSS Variables (@media prefers-color-scheme: dark) pada proyek Pertemuan 3 Anda, cek rasio kontras teks utama di Chrome DevTools, lalu tuliskan nilai rasio kontras yang Anda peroleh atau tautan commit GitHub Anda.",
					MinQuizScore:     100,
					EstimatedMinutes: 30,
					ContentMD: `Keunggulan terbesar Design Tokens di ` + "`:root`" + ` adalah kemampuan mengubah seluruh tema aplikasi hanya dengan menimpa nilai variabel—tanpa menyentuh puluhan baris selector di bawahnya.

## Langkah 1 - Menimpa Token Warna untuk Mode Gelap

Tambahkan blok ` + "`@media (prefers-color-scheme: dark)`" + ` tepat di bawah blok ` + "`:root`" + ` pada ` + "`styles.css`" + `:

` + "```css:pertemuan-03/dark-tokens.css" + `
@media (prefers-color-scheme: dark) {
  :root {
    --color-canvas: #091412;
    --color-surface: #0E1D1A;
    --color-border: #1B342F;
    --color-input-border: #254640;
    --color-ink: #ECF2F0;
    --color-muted: #9BB5AE;
    --color-brand: #1E7A6D;
    --color-brand-hover: #258F80;
  }
}
` + "```" + `

## Langkah 2 - Menguji Mode Gelap & Kontras WCAG di Chrome DevTools

1. Buka Chrome DevTools → tekan **Cmd+Shift+P / Ctrl+Shift+P** → ketik ` + "`Emulate CSS prefers-color-scheme: dark`" + `.
2. Amati seluruh permukaan kartu, teks, dan form langsung beradaptasi.
3. Klik kotak warna pada properti ` + "`color`" + ` di panel Styles DevTools untuk membuka **Contrast Ratio Checker**—pastikan teks normal memiliki rasio kontras minimal **4.5:1 (AA)**.`,
				},
			},
		},
		{
			MeetingNumber: 4,
			Title:         "Tata Letak Modern: Flexbox & CSS Grid",
			ChapterType:   models.ChapterRegular,
			Lessons: []lessonSeed{
				{
					Slug:             "p4-flexbox-css-grid",
					Title:            "Menguasai Flexbox (1D) & CSS Grid (2D) pada Halaman Katalog",
					Track:            models.LessonTrackCore,
					VerificationType: models.VerifyQuiz,
					MinQuizScore:     67,
					EstimatedMinutes: 45,
					ContentMD: `Pada web modern, Anda tidak pernah lagi menggunakan ` + "`float`" + ` atau ` + "`<table>`" + ` untuk mengatur tata letak halaman. Dua alat utama yang saling melengkapi adalah **Flexbox** dan **CSS Grid**.

## Langkah 1 - Kapan Memakai Flexbox vs CSS Grid?

- Pilih **Flexbox (` + "`display: flex`" + `)** untuk tata letak **1 dimensi** (mengatur deretan item dalam satu baris *atau* satu kolom): bilah navigasi (navbar), deretan tombol aksi, pemusatan ikon + teks, dan isi bagian dalam sebuah kartu.
- Pilih **CSS Grid (` + "`display: grid`" + `)** untuk tata letak **2 dimensi** (mengatur baris *dan* kolom secara bersamaan): galeri katalog produk, susunan kartu KPI, dan kerangka halaman dashboard.

## Langkah 2 - Properti Kunci yang Wajib Dikuasai

### Flexbox
- ` + "`justify-content`" + `: Mengatur distribusi ruang pada **sumbu utama** (` + "`flex-start`" + `, ` + "`center`" + `, ` + "`space-between`" + `).
- ` + "`align-items`" + `: Mengatur perataan pada **sumbu silang** (` + "`stretch`" + `, ` + "`center`" + `, ` + "`flex-end`" + `).
- ` + "`flex-wrap: wrap`" + `: Mengizinkan item turun ke baris baru saat layar menyempit.
- ` + "`gap`" + `: Jarak konsisten antar item (jauh lebih bersih daripada memberi ` + "`margin-right`" + `).

### CSS Grid
- ` + "`grid-template-columns: repeat(auto-fit, minmax(260px, 1fr))`" + `: Mantra responsif terpenting di CSS—membuat jumlah kolom otomatis menyesuaikan lebar layar dengan lebar minimal tiap kartu ` + "`260px`" + ` dan sisa ruang dibagi rata (` + "`1fr`" + `).
- ` + "`gap: 20px`" + `: Jarak seragam antar baris dan kolom.

## Langkah 3 - Praktik Lengkap: Halaman Katalog Produk UMKM

Buat folder ` + "`pertemuan-04`" + ` berisi ` + "`index.html`" + ` dan ` + "`layout.css`" + ` berikut untuk menggabungkan **Flexbox** (Navbar + Footer kartu) dan **CSS Grid** (Daftar Kartu Produk):

` + "```html:pertemuan-04/index.html" + `
<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Katalog Produk UMKM Lokal</title>
  <link rel="stylesheet" href="layout.css" />
</head>
<body>
  <header class="topbar">
    <div class="container navbar">
      <a href="#" class="brand">KaryaUMKM</a>
      <nav class="nav-links" aria-label="Kategori">
        <a href="#">Semua</a>
        <a href="#">Kopi</a>
        <a href="#">Kriya</a>
        <a href="#">Kuliner</a>
      </nav>
      <button class="btn-cta">Keranjang (0)</button>
    </div>
  </header>

  <main class="container page-content">
    <div class="section-head">
      <div>
        <h1>Produk Unggulan Sulawesi Selatan</h1>
        <p>Tersusun otomatis dengan CSS Grid dan kartu berbasis Flexbox.</p>
      </div>
      <span class="pill-count">4 Produk Aktif</span>
    </div>

    <section class="catalog-grid">
      <article class="product-card">
        <div class="card-badge">Kopi</div>
        <h2>Kopi Arabika Toraja 250g</h2>
        <p>Biji kopi panggang medium dari dataran tinggi Tana Toraja dengan aroma rempah.</p>
        <div class="card-footer">
          <span class="price">Rp 65.000</span>
          <button class="btn-primary">Pesan</button>
        </div>
      </article>

      <article class="product-card">
        <div class="card-badge">Kuliner</div>
        <h2>Abon Ikan Cakalang Pedas</h2>
        <p>Olahan ikan cakalang segar tanpa pengawet, cocok untuk lauk harian mahasiswa.</p>
        <div class="card-footer">
          <span class="price">Rp 38.000</span>
          <button class="btn-primary">Pesan</button>
        </div>
      </article>

      <article class="product-card">
        <div class="card-badge">Kriya</div>
        <h2>Pouch Tenun Sengkang</h2>
        <p>Wadah serbaguna untuk charger dan kabel laptop berbahan kain tenun tradisional.</p>
        <div class="card-footer">
          <span class="price">Rp 55.000</span>
          <button class="btn-primary">Pesan</button>
        </div>
      </article>

      <article class="product-card">
        <div class="card-badge">Minuman</div>
        <h2>Sirup Markisa Asli Malino</h2>
        <p>Sari buah markisa murni dengan rasa manis asam menyegarkan.</p>
        <div class="card-footer">
          <span class="price">Rp 42.000</span>
          <button class="btn-primary">Pesan</button>
        </div>
      </article>
    </section>
  </main>
</body>
</html>
` + "```" + `

` + "```css:pertemuan-04/layout.css" + `
*, *::before, *::after { box-sizing: border-box; }

body {
  margin: 0;
  background: #F5F6F1;
  color: #112420;
  font-family: system-ui, -apple-system, sans-serif;
}

.container {
  max-width: 1160px;
  margin: 0 auto;
  padding: 0 20px;
}

/* Flexbox untuk Navbar */
.topbar {
  background: linear-gradient(135deg, #0E4D45, #0B3F39);
  color: #FFFFFF;
}

.navbar {
  min-height: 70px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 16px;
  padding-top: 12px;
  padding-bottom: 12px;
}

.brand {
  color: #FFFFFF;
  font-weight: 700;
  font-size: 18px;
  text-decoration: none;
}

.nav-links {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.nav-links a {
  color: rgba(255, 255, 255, 0.85);
  text-decoration: none;
  font-size: 14px;
  padding: 6px 14px;
  border-radius: 999px;
}

.nav-links a:hover { background: rgba(255, 255, 255, 0.14); }

.btn-cta {
  background: #FFFFFF;
  color: #0E4D45;
  border: none;
  border-radius: 999px;
  padding: 8px 18px;
  font-weight: 600;
  cursor: pointer;
}

.page-content { padding-top: 32px; padding-bottom: 48px; }

.section-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 24px;
}

.pill-count {
  background: #ECF2F0;
  color: #0E4D45;
  font-size: 12px;
  font-weight: 700;
  padding: 6px 14px;
  border-radius: 999px;
}

/* CSS Grid untuk Katalog */
.catalog-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

/* Flexbox Vertikal di Dalam Kartu agar Footer Selalu Sejajar Bawah */
.product-card {
  background: #FFFFFF;
  border: 1px solid #E7ECE9;
  border-radius: 20px;
  padding: 22px;
  display: flex;
  flex-direction: column;
  box-shadow: 0 2px 10px rgba(14, 77, 69, 0.04);
}

.card-badge {
  align-self: flex-start;
  background: #ECF2F0;
  color: #0E4D45;
  font-size: 11px;
  font-weight: 700;
  padding: 4px 12px;
  border-radius: 999px;
}

.product-card h2 { font-size: 17px; margin: 12px 0 8px; }
.product-card p { font-size: 14px; color: #526661; line-height: 1.6; margin: 0 0 18px; }

.card-footer {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 14px;
  border-top: 1px solid #F0F4F2;
}

.price { font-weight: 700; color: #0E4D45; }

.btn-primary {
  background: #0E4D45;
  color: #FFFFFF;
  border: none;
  border-radius: 999px;
  padding: 8px 16px;
  font-weight: 600;
  cursor: pointer;
}
` + "```" + `

### Eksperimen Wajib di Browser
1. Tarik tepi jendela browser secara perlahan dari lebar desktop hingga sempit seperti layar HP. Amati jumlah kolom kartu otomatis berubah dari **4 → 3 → 2 → 1 kolom** tanpa satu baris media query pun.
2. Perhatikan mengapa ` + "`margin-top: auto`" + ` pada ` + "`.card-footer`" + ` membuat semua harga dan tombol **Pesan** tetap rata sejajar di bawah meskipun panjang teks deskripsi tiap produk berbeda-beda!`,
					Questions: []quizSeed{
						{
							QuestionText: "Pada Flexbox dengan arah default (`flex-direction: row`), properti manakah yang meratakan item secara horizontal sepanjang sumbu utama?",
							Options: []models.QuizOption{
								{Key: "a", Text: "justify-content"},
								{Key: "b", Text: "align-items"},
								{Key: "c", Text: "grid-template-rows"},
								{Key: "d", Text: "flex-shrink"},
							},
							CorrectKey:  "a",
							Explanation: "justify-content mengatur penyebaran item pada main axis (horizontal saat row), sementara align-items mengatur cross axis.",
						},
						{
							QuestionText: "Apa manfaat memberi `margin-top: auto` pada `.card-footer` di dalam `.product-card` yang memakai `display: flex; flex-direction: column`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Menyembunyikan footer pada layar kecil"},
								{Key: "b", Text: "Mendorong footer ke tepi bawah kartu sehingga seluruh tombol antar kartu selalu rata sejajar"},
								{Key: "c", Text: "Mengubah kartu menjadi 2 kolom"},
								{Key: "d", Text: "Menghapus border kartu"},
							},
							CorrectKey:  "b",
							Explanation: "Auto margin pada sumbu utama flex menyerap seluruh ruang kosong yang tersisa dan mendorong elemen footer ke dasar kartu.",
						},
						{
							QuestionText: "Apa arti `1fr` pada deklarasi `grid-template-columns: repeat(auto-fit, minmax(250px, 1fr))`?",
							Options: []models.QuizOption{
								{Key: "a", Text: "Lebar tetap 1 piksel"},
								{Key: "b", Text: "Satu fraksi (bagian proporsional) dari ruang kosong yang tersedia pada baris grid"},
								{Key: "c", Text: "Tinggi baris 100%"},
								{Key: "d", Text: "Maksimal 1 frame animasi per detik"},
							},
							CorrectKey:  "b",
							Explanation: "Satuan fr (fraction) membagi sisa ruang kontainer grid secara merata di antara kolom-kolomnya.",
						},
					},
				},
				{
					Slug:             "p4-ekstensi-grid-dashboard",
					Title:            "Ekstensi: Kerangka Dashboard Lengkap dengan grid-template-areas",
					Track:            models.LessonTrackExtension,
					VerificationType: models.VerifyCheckpoint,
					CheckpointPrompt: "Bangun halaman kerangka dashboard (sidebar + topbar + 4 kartu KPI + area tabel) memakai grid-template-areas yang otomatis menjadi 1 kolom di bawah 768px. Tempelkan potongan CSS grid-template-areas Anda atau tautan GitHub commit.",
					MinQuizScore:     100,
					EstimatedMinutes: 35,
					ContentMD: `Untuk tata letak aplikasi penuh seperti panel admin atau dashboard analitik, ` + "`grid-template-areas`" + ` membuat struktur layout terbaca persis seperti peta visual di dalam CSS.

## Langkah 1 - Menyusun Peta Area Desktop & Mobile

` + "```css:pertemuan-04/dashboard-grid.css" + `
.app-shell {
  display: grid;
  min-height: 100vh;
  grid-template-columns: 260px 1fr;
  grid-template-rows: 64px 1fr;
  grid-template-areas:
    "sidebar topbar"
    "sidebar main";
}

.sidebar {
  grid-area: sidebar;
  position: sticky;
  top: 0;
  height: 100vh;
  background: #0E4D45;
  color: #FFFFFF;
  padding: 24px 18px;
}

.topbar {
  grid-area: topbar;
  background: #FFFFFF;
  border-bottom: 1px solid #E7ECE9;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
}

.main-area {
  grid-area: main;
  padding: 24px;
  background: #F5F6F1;
}

@media (max-width: 768px) {
  .app-shell {
    grid-template-columns: 1fr;
    grid-template-rows: auto auto 1fr;
    grid-template-areas:
      "topbar"
      "sidebar"
      "main";
  }
  .sidebar { position: static; height: auto; }
}
` + "```" + `

## Langkah 2 - Tantangan Praktik
Gabungkan kerangka di atas dengan 4 kartu KPI (memakai nested CSS Grid 4 kolom di desktop → 2 kolom di tablet → 1 kolom di HP) dan satu tabel ringkas di bawahnya.`,
				},
			},
		},
	}
}
