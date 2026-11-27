# EigenTsar

Aplikasi pengenalan wajah Eigenfaces berbasis PCA–SVD. Go membaca Georgia Tech Face Database Cropped. React dan TypeScript menyediakan login, galeri subjek, pengenalan, pengaturan jumlah komponen, dan penambahan citra yang memicu pelatihan ulang.

## Jalankan lokal

Gunakan Node.js 22.12+ dan Go 1.27.3. Siapkan split resmi dari materi tugas. Letakkan citra training di `dataset/train/<subjek>/` dan citra validation di `dataset/validation/<subjek>/`. Untuk Railway, siapkan dataset di volume sesuai [panduan deployment](RAILWAY.md).

Dari root repo, jalankan perintah berikut.

```sh
cd src/frontend
npm ci
npm run build
cd ../backend
go run ./cmd
```

Buka <http://127.0.0.1:8000>. Server membuka port setelah model selesai dibentuk. Akun demo lokal memakai email `admin@example.com` dan kata sandi `admin123`.

| Environment | Bawaan lokal |
| --- | --- |
| `HOST` | `127.0.0.1` |
| `PORT` | `8000` |
| `DATASET_DIR` | `../../dataset` dari `src/backend` |
| `FRONTEND_DIST` | `../frontend/dist` dari `src/backend` |
| `FRONTEND_ORIGIN` | `http://localhost:5173` |
| `FACE_THRESHOLD` | Jika kosong, ambang mengikuti `k` dan bernilai `6.1` pada `k = 75`. Nilai eksplisit berlaku untuk semua `k`. |
| `JWT_SECRET` | Kunci acak per proses. Sesi berakhir ketika server dimulai ulang dengan kunci baru. |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | Akun demo lokal |

Untuk melayani di alamat nonlokal, atur `HOST`, `JWT_SECRET`, `ADMIN_EMAIL`, dan `ADMIN_PASSWORD` khusus lingkungan tersebut. Untuk pengembangan frontend dengan Vite, jalankan backend lalu `npm run dev` dari `src/frontend`. Proxy Vite meneruskan `/api` dan `/dataset` ke Go. Atur `EIGENTSAR_GO_ORIGIN` saat menggunakan port backend selain 8000.

## Jalankan dengan Docker

Siapkan Docker dengan Compose v2 dan dataset training di `dataset/train/<subjek>/`. Isi `.env` di root repo dengan akun dan secret khusus container. Contoh ini membuat `.env` baru dengan kata sandi acak. Jika `.env` sudah ada, periksa isinya dan lanjutkan langsung ke `docker compose up --build`.

```sh
(
  umask 077
  set -C
  cat > .env <<EOF
JWT_SECRET=$(openssl rand -hex 32)
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=$(openssl rand -hex 18)
APP_UID=$(id -u)
APP_GID=$(id -g)
EOF
)
docker compose up --build
```

Buka <http://127.0.0.1:8080> setelah model selesai dilatih, lalu masuk dengan `ADMIN_EMAIL` dan `ADMIN_PASSWORD` dari `.env`. Satu container menyajikan frontend dan seluruh API Go. Upload tersimpan ke direktori training di host dan tetap ada setelah container dibuat ulang. Direktori itu harus dapat ditulis oleh `APP_UID` dan `APP_GID`. Atur `APP_PORT` jika port 8080 sudah dipakai atau `DATASET_PATH` jika direktori `train` berada di lokasi lain. Jalankan `docker compose down` untuk menghentikan aplikasi.

## Deployment dengan forwarding

1. Di mesin host, jalankan `docker compose up --build -d`. Tunggu sampai `docker compose ps` menunjukkan container sehat.
2. Arahkan forwarding HTTPS ke `http://127.0.0.1:8080` atau port lokal dari `APP_PORT`. Frontend, API, dan citra memakai alamat publik yang sama. Atur pembatasan akses pada forwarding atau proxy untuk menjaga rute citra jika dataset diperuntukkan bagi tim dan asisten.
3. Buka URL hasil forwarding dari jaringan lain. Uji login, galeri, pengenalan, dan penambahan data. Periksa juga Galeri Eigenfaces dan status Unknown Face.
4. Cantumkan URL aktif di README dan lampiran laporan saat pengumpulan. Pada forwarding sementara, alamat bergantung pada sesi dan akses berhenti saat host atau forwarding dimatikan. Jaga sesi tetap hidup selama penilaian dan periksa ulang URL bila sesi dibuat ulang.

## Alur dan API Go

Go menyajikan frontend pada `/`, hasil build pada `/assets/`, dan citra dataset pada `/dataset/`. Frontend memakai URL `alamat` dari galeri dan `MatchedPath` dari pengenalan secara langsung.

| Metode | Path | Input |
| --- | --- | --- |
| POST | `/api/auth/login` | JSON `email`, `password`. Token tersedia di `data.token`. |
| GET | `/api/auth/me` | Bearer token |
| GET | `/api/subjects` | Mengembalikan `nama` dan daftar URL `alamat`. |
| GET | `/api/eigenfaces` | Mean face dan hingga enam komponen aktif dengan singular value. |
| POST | `/api/recognize` | Multipart `image`. |
| GET | `/api/status` | Status model, jumlah citra, `k`, dan ambang aktif. |
| POST | `/api/config` | Bearer token dan JSON `k`. Kirim `threshold` berupa angka positif untuk mode manual, `null` untuk otomatis, atau abaikan untuk mempertahankan mode aktif. |
| POST | `/api/dataset` | Bearer token dan multipart dengan satu `subject` serta satu atau beberapa field `image`. Respons berisi jumlah foto yang diterima dan target jumlah citra setelah retraining. |

Citra diubah ke grayscale, dinormalisasi, diseragamkan ke 64×64, dan diratakan per kolom. Mean face, basis eigenfaces, dan proyeksi dibentuk dari split training melalui PCA–SVD Jacobi. Jika `train/labels.csv` tersedia, startup dan retraining memeriksa bahwa citra terdaftar tersedia di folder subjek yang sesuai. Unggahan tambahan tetap dapat dimasukkan melalui aplikasi. Kueri dibandingkan dengan seluruh proyeksi training menggunakan jarak Euclidean. Jika jarak seri, citra yang lebih dulu dalam urutan leksikografis folder subjek dan nama file dipilih. Hasil menampilkan status, jarak terdekat, dan ambang. Bila jaraknya melebihi ambang aktif, hasilnya **Tidak dikenali**.

Di **Tambah Data**, pilih satu subjek dan maksimal 20 foto JPEG atau PNG. Batasnya 12 MiB per foto dan 64 MiB per permintaan. Seluruh foto diperiksa sebelum disimpan dan satu batch memicu satu retraining. Model sebelumnya tetap melayani pengenalan sampai model baru siap. Jika retraining gagal, foto pada batch dibatalkan. `GET /api/status` menampilkan `updating`, `ready`, atau `error`. Perubahan konfigurasi ditolak sementara selama retraining.

## Unknown Face

Model mulai pada `k = 75`, atau jumlah komponen yang tersedia jika lebih kecil. Ambang bawaan di `k = 75` adalah `6.1` dan di `k = 50` tetap `5.6`. Pada split uji terpisah, setelan awal menerima 44 dari 50 wajah dikenal dengan 40 label benar, serta menolak 185 dari 200 wajah asing. Di **Pengenalan**, pilih **Otomatis** agar ambang mengikuti `k` atau **Manual** untuk memasukkan angka sendiri. Pilihan berlaku untuk semua sesi pada server tersebut dan kembali ke konfigurasi environment saat server dimulai ulang. Dataset lain dapat menghasilkan sebaran jarak berbeda. [Metode, hasil lengkap, dan cara mengulang eksperimen](test/README.md)

## Galeri Eigenfaces

Buka **Beranda → Galeri Eigenfaces** untuk melihat mean face dan hingga enam komponen teratas dari basis aktif. Go membentuk PNG dari urutan piksel per kolom dan menormalkan intensitas di salinan tampilan. Basis yang dipakai untuk pengenalan tetap memakai nilai aslinya. Galeri menampilkan nomor komponen dan singular value, lalu memuat ulang hasil saat jumlah citra atau `k` berubah.

## Tes

```sh
cd src/backend
go test -race ./...
```

Dari `src/frontend`, `npm run build` menjalankan pemeriksaan TypeScript dan menghasilkan build frontend.
