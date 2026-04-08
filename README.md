# Golang RESTful API with Gin & GORM

Proyek ini adalah kerangka dasar (boilerplate) RESTful API yang ditulis dalam bahasa pemrograman **Golang**. Proyek ini menggunakan framework HTTP **Gin** dan ORM **GORM** untuk mengelola database MySQL. Lengkap dengan sistem autentikasi **JWT** dan contoh Data Seeding.

## 🛠️ Tools yang Dibutuhkan

Sebelum memulai kontribusi, pastikan Anda telah memasang alat-alat berikut di komputer/laptop Anda:
1.  **[Golang / Go](https://go.dev/doc/install)** (Versi 1.20 atau lebih baru)
2.  **[MySQL](https://www.mysql.com/)** atau aplikasi terbundel seperti XAMPP / Laragon (Untuk Windows) / DBngin (Untuk Mac)
3.  **[Git](https://git-scm.com/)**
4.  **[Postman](https://www.postman.com/)** atau Insomnia (Untuk pengujian endpoint API)

---

## 🚀 Panduan Instalasi (Lokal)

Ikuti langkah-langkah di bawah ini untuk menjalankan proyek ini di perangkat lokal Anda:

### 1. Clone Repositori
Clone proyek ini dari GitHub ke direktori lokal Anda:
```bash
git clone <URL_GITHUB_ANDA>
cd "Golang API"
```

### 2. Konfigurasi Environment (`.env`)
Aplikasi ini melacak Environment Variable lokal. Salin template `.env.example` ke `.env` yang sesungguhnya.
```bash
cp .env.example .env
```
Buka file `.env` dan sesuaikan nilainya (khususnya kredensial MySQL `DB_USER` dan `DB_PASSWORD`), sebagai contoh:
```env
DB_USER=root
DB_PASSWORD=secret
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=golang_api_db
JWT_SECRET=rahasia_bebas_di_ubah
PORT=8080
```

### 3. Persiapan Database
Buat database **kosong** di MySQL server Anda dengan nama yang sama persis seperti nilai `DB_NAME` yang Anda tetapkan di `.env` (Bawaan: `golang_api_db`).
> 💡 Anda **TIDAK PERLU** membuat tabel manual! Pada saat running pertama, fitur AutoMigrate aplikasi akan membangun tabel `users` dan `products` sekaligus men-*seed* 10 data produk otomatis.

### 4. Unduh Dependensi Module
Unduh semua module yang dibawakan dalam proyek oleh developer.
```bash
go mod tidy
```

### 5. Jalankan Aplikasi!
Setelah berhasil, nyalakan server dengan mode run:
```bash
go run main.go
```
*Server akan berjalan secara mandiri di port 8080 (http://localhost:8080).*

---

## 🔒 Dokumentasi API Sederhana

Proyek ini menggunakan bearer token (JSON Web Token) untuk memvalidasi request masuk.

### Authentication
*   **Registrasi** `[POST] /api/register`
    *   *Body JSON:* `name`, `email`, `password`
*   **Login** `[POST] /api/login`
    *   *Body JSON:* `email`, `password`
    *   *Return:* Akses `token` (Gunakan token ini untuk Bearer Header Authorization setiap request ke rute di bawah)

### Protected Endpoint
Pastikan Header menyertakan: `Authorization: Bearer <TOKEN>`
*   `[GET] /api/profile` - Mengambil informasi profil User.
*   `[GET] /api/products` - Menampilkan sekumpulan produk (Hasil Seeding Awal).
*   `[POST] /api/products` - Menambahkan satu produk baru (*Body:* `name`, `description`, `price`, `stock`).
*   `[PUT] /api/products/:id` - Memodifikasi secara utuh sebuah data produk spesifik.
*   `[DELETE] /api/products/:id` - Menghilangkan produk spesifik berdasarkan ID produk.

---

## 📖 Interaktif Swagger API Documentation

Proyek ini telah dilengkapi dengan Graphical User Interface (GUI) Swagger. Antarmuka ini dapat digunakan sebagai dokumentasi sekaligus alat uji (pengganti Postman).

1. **Akses Swagger:** Kunjungi `http://localhost:<PORT>/swagger/index.html` via browser Anda. (PORT bawaan Lokal adalah `8080`, untuk Docker sesuai file compose).
2. **Otorisasi Keamanan (Authentication):**
   * Cari endpoint `POST /api/login` di Swagger, klik *Try it out*, masukkan data login dan *Execute* agar Anda mendapat balasan token JWT.
   * *Copy* nilai Token tersebut (tanpa tanda kutip `""`).
   * Klik tombol **Authorize** (Ikon Gembok hijau di pojok kanan atas halaman).
   * **PENTING**: Ketika mengisi kolom 'Value', Anda **wajib** mengawalinya dengan kata **`Bearer `** (berserta satu *spasi*).
   * 👉 *Contoh Penulisan yang Benar:* `Bearer eyJhbGciOiJIUzI1NiI...`
   * Klik tombol *Authorize* lalu *Close*.
3. Selesai! Kini gembok-gembok pada API yang ada di halaman Swagger sudah terkunci dengan Token Anda. Anda bebas menguji operasi CRUD `Products` tanpa akan ditolak oleh sistem.
