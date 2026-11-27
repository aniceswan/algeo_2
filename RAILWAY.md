# Deploy EigenTsar di Railway

Service tunggal membangun frontend dan backend dari `Dockerfile` di root repo. Volume menyimpan data latih dan unggahan. Sediakan `railway-seed.tar.gz` secara terpisah. Isi arsip adalah `labels.csv` dan folder subjek resmi `s01/` sampai `s50/`, langsung di root arsip. [Dockerfile Railway](https://docs.railway.com/builds/dockerfiles)

## 1. Buat service dan volume

Pilih repo ini sebagai source, branch `main`, dan root directory `/`. Saat pembuatan service, atur volume ke **`/app/data`**. Di tab **Variables**, masukkan nilai berikut. Isi kredensial dari file privat yang disiapkan untuk service. [Railway Volumes](https://docs.railway.com/volumes) · [Railway Variables](https://docs.railway.com/variables)

| Variabel | Nilai |
| --- | --- |
| `HOST` | `0.0.0.0` |
| `PORT` | `8000` |
| `RAILWAY_RUN_UID` | `0` |
| `RAILWAY_BOOTSTRAP_ONLY` | `1` untuk setup awal |
| `ADMIN_EMAIL` | Email akun demo |
| `ADMIN_PASSWORD` | Password akun demo |
| `JWT_SECRET` | Secret JWT yang tetap sama antar-redeploy |

Jalankan deploy awal sehingga service berada pada mode bootstrap. Dalam mode ini, `/api/status` menampilkan status `bootstrap`. Setelah status itu terlihat, unggah arsip ke **root volume**. Dari Railway CLI yang sudah ditautkan ke project, perintahnya seperti berikut. Ganti `NAMA_VOLUME` dan jalur lokal sesuai tempat arsip disimpan. [CLI volume Railway](https://docs.railway.com/cli/volume)

```sh
railway volume files --volume NAMA_VOLUME upload /path/lokal/railway-seed.tar.gz /railway-seed.tar.gz
```

## 2. Nyalakan aplikasi

Hapus `RAILWAY_BOOTSTRAP_ONLY` dan deploy lagi. Saat pertama berjalan, skrip mengekstrak arsip ke `/app/data/dataset/train`. Proses Go kemudian berjalan sebagai UID 1000. Pada redeploy berikutnya, aplikasi menggunakan data yang sudah ada di volume.

Di pengaturan service, gunakan **Healthcheck Path** `/api/status`. Gunakan **Generate Domain** dengan target port `8000` untuk membuka aplikasi lewat HTTPS. Saat volume baru selesai diisi, API status menampilkan `ready` dan 550 foto. Login memakai akun dan password dari Variables. [Railway Healthchecks](https://docs.railway.com/deployments/healthchecks) · [Railway Domains](https://docs.railway.com/networking/domains/working-with-domains)
