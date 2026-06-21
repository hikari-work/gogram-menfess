# 🤫 Pesanbot - Telegram Anonymous Confession Bot

Pesanbot adalah bot Telegram untuk mengirim pesan confession (menfess) secara anonim ke target channel Telegram. Bot ini ditulis dalam bahasa **Go** menggunakan library MTProto **gotd** dan database **MongoDB**.

## ✨ Fitur Utama

- **Sistem Poin (Coin)**: Mengirim confession memotong poin (default: 1), mendapat balasan/respons komentar menambah poin (default: 1).
- **Verifikasi Hashtag**: Pengiriman confession harus menyertakan hashtag valid (misal: `#menfess`, `#ask`).
- **Profil & Statistik Pengguna (`/status`)**: Menampilkan profil lengkap, saldo poin, statistik confession harian/total, waktu bergabung.
- **Panel Admin Terintegrasi (`/admin`)**: Admin dapat mengubah reset limit harian, biaya kirim, bonus balasan, mencari/mengubah poin user secara interaktif via tombol maupun command manual.
- **Dynamic Command Registry (Clean Code)**: Seluruh perintah didelegasikan terpisah menggunakan pola registry untuk pemeliharaan kode yang mudah.
- **Pencegahan `FLOOD_WAIT`**: Inisialisasi session bot secara kondisional; jika session sudah tersimpan, bot tidak akan memanggil otorisasi ulang untuk menghindari limit rate/banned dari Telegram.

## ⚡ Perbandingan: Go-based (gotd) vs Python-based (Telethon)

| Kategori | Golang-based (`gotd`) | Python-based (`Telethon`) |
| :--- | :--- | :--- |
| **Konkurensi & Skalabilitas** | Menggunakan Goroutine native yang sangat ringan. Mampu menangani ribuan chat/request bersamaan dengan beban CPU yang minimal. | Menggunakan loop `asyncio` Python yang single-threaded (terikat GIL). Request besar berisiko menyumbat event loop. |
| **Penggunaan RAM** | Sangat kecil & efisien (~10-25 MB RAM di server produksi). | Lebih boros (~50-120+ MB RAM karena overhead runtime Python). |
| **Portabilitas & Distribusi** | Menghasilkan single binary mandiri (~23MB). Tinggal copy file binary dan `.env` ke server tanpa dependensi luar. | Harus memindahkan file source code, setup venv (`pip install`), serta memastikan versi python interpreter cocok. |
| **Kinerja Kecepatan** | Dikompilasi langsung ke mesin (*compiled*), performa eksekusi sangat cepat mendekati C/C++. | Bahasa interpretasi (*interpreted*), eksekusi lebih lambat karena overhead interpreter Python. |
| **Overhead Protokol & Serialisasi** | Sub-milidetik untuk serialisasi/deserialisasi biner MTProto. | Serialisasi/deserialisasi dinamis pada runtime menambah overhead CPU, khususnya pada payload besar. |
| **Latency Respons (Internal & Ping)** | **Sangat rendah (~1-5 ms)** untuk overhead pemrosesan internal. Latensi ping total ke Telegram hanya dibatasi oleh RTT jaringan fisik ke server Telegram. Sangat stabil meski menangani ratusan request bersamaan. | **Lebih lambat (~15-50 ms)** untuk overhead pemrosesan internal. Latency dapat melonjak hingga ratusan milidetik jika antrean request pada event loop asyncio menumpuk di bawah beban berat. |
| **Server Low-End (1 Core, 1GB RAM)** | Berjalan sangat mulus dan ringan. Sangat aman dideploy bersamaan dengan MongoDB di VPS murah tanpa risiko kehabisan memori (*out-of-memory*). | Memiliki risiko tinggi terkena OOM (*out-of-memory*) crash karena konsumsi RAM Python + MongoDB yang bisa melebihi batas 1GB RAM. |

---

## 🛠️ Prasyarat (Prerequisites)

Sebelum melakukan deployment, pastikan Anda memiliki:
1. **API ID & API Hash**: Ambil dari [my.telegram.org](https://my.telegram.org).
2. **Bot Token**: Buat bot baru melalui [@BotFather](https://t.me/BotFather).
3. **Target Channel**: Buat channel Telegram untuk mempublikasikan confession. Tambahkan bot Anda ke channel tersebut sebagai **Admin** dengan hak akses mengirim pesan (*post messages*).
4. **Docker & Docker Compose** (Direkomendasikan untuk deployment MongoDB).

---

## ⚙️ Langkah Konfigurasi

1. Salin file `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```

2. Buka file `.env` dan lengkapi konfigurasi berikut:
   ```env
   # 1. Kredensial Telegram (ambil dari https://my.telegram.org)
   API_ID=1234567          # Isi dengan API ID Anda
   API_HASH=abcdef123...   # Isi dengan API Hash Anda

   # 2. Token Telegram Bot (ambil dari @BotFather)
   BOT_TOKEN=12345:ABC...

   # 3. ID Telegram Owner (pisahkan dengan koma jika lebih dari satu)
   OWNER_IDS=7374547515,12345678

   # 4. Database MongoDB
   MONGO_URI=mongodb://root:password@localhost:27017
   DB_NAME=menfes_confes

   # 5. Target Channel Telegram untuk Pengiriman Pesan (Gunakan username diawali @)
   CHANNEL_TARGET=@nama_channel_anda
   ```

---

## 🚀 Panduan Deployment

### Opsi A: Menggunakan Docker Compose (Sangat Direkomendasikan)

Metode ini akan menjalankan **MongoDB** di dalam container Docker secara otomatis dan mengisolasi database Anda.

1. **Jalankan MongoDB via Docker Compose**:
   ```bash
   docker-compose up -d
   ```
   MongoDB akan berjalan pada port `27017` dengan username `root` dan password `password` sesuai konfigurasi di `docker-compose.yml`.

2. **Build Bot**:
   ```bash
   go build -o main ./cmd/bot
   ```

3. **Jalankan Bot**:
   ```bash
   ./main
   ```

### Opsi B: Deployment Native (Menjalankan Secara Manual)

Jika Anda sudah memiliki server MongoDB yang terinstal sendiri secara eksternal:

1. Pastikan MongoDB Anda sudah berjalan dan sesuaikan `MONGO_URI` di dalam file `.env`.
2. Lakukan build dan jalankan bot:
   ```bash
   go build -o main ./cmd/bot
   ./main
   ```

---

## 📖 Panduan Penggunaan Perintah (Commands)

### Perintah Pengguna (User Commands):
- `/start` - Menampilkan sapaan awal dan sisa poin Anda.
- `/status` - Menampilkan informasi detail nama, status, saldo coin, statistik kirim menfess harian & total, tanggal bergabung, serta kode top-up.
- `/ping` - Mengecek keaktifan respon bot beserta latency real-time ke Telegram API.
- `/help` - Menampilkan panduan cara kirim menfess dan list perintah.

### Perintah Admin (Admin Commands):
- `/admin` - Membuka Panel Admin interaktif (Cari User, Statistik Bot, Pengaturan Biaya & Reset Poin).
- `/cekpoint <user_id>` - Cek jumlah poin user tertentu secara cepat.
- `/setpoint <user_id> <jumlah>` - Mengatur poin user ke nilai spesifik.
- `/addpoint <user_id> <jumlah>` - Menambahkan/mengurangi poin user (Gunakan tanda minus `-` untuk mengurangi).
- `/broadcast` - Mengirim siaran ke seluruh pengguna (balas/reply pesan target dengan command ini). Jeda pengiriman diatur otomatis 0.5 detik untuk menghindari rate limit.

---

## ⚠️ Catatan Penting

- **File `session.json`**: File ini sangat krusial karena berisi data session login bot Anda. Jangan menghapus file ini agar bot tidak perlu melakukan otorisasi login berulang ke Telegram (menghindari error `FLOOD_WAIT`).
- **Reset Harian**: Scheduler berjalan setiap pukul **07:00 WIB** untuk melakukan reset penambahan limit menfess gratis ke seluruh pengguna yang terdaftar di database.
