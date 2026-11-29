# README.md — Kafe Tekkom (Format Diperbaiki)

```markdown
# Kafe Tekkom — Sistem Pemesanan Kafe

Aplikasi web *full-stack* untuk manajemen operasional dan pemesanan kafe berbasis peran (*Role-Based Access Control*). Sistem ini memfasilitasi pelanggan untuk menelusuri katalog menu, membuat pesanan, dan memantau riwayat transaksi, sementara administrator dapat mengelola daftar menu, data keanggotaan (*member*) beserta diskonnya, serta memperbarui status pesanan secara terpusat.

---

## Anggota Kelompok & Pembagian Tugas

| Peran | Nama | NIM | Job Desk |
| :--- | :--- | :--- | :--- |
| **Anggota A** | Andyka Zefanya Bramantyo | H1H024039 | Setup backend Go Fiber & MySQL, autentikasi & otorisasi JWT (RBAC), modul manajemen Menu (backend & frontend), integrasi *API client*, serta *deployment* VPS (Nginx & SSL). |
| **Anggota B** | Nayla Zazki Kirani | H1H024007 | Modul manajemen Member (CRUD, filter status, pencarian, paginasi) di backend & frontend, halaman Dashboard, serta halaman Profil Pengguna. |
| **Anggota C** | Farhan Nur Sahid | H1H024057 | Modul transaksi Pesanan (pembuatan pesanan multi-item, kalkulasi subtotal & diskon member di server, pembaruan status, serta riwayat pesanan per role) di backend & frontend. |

---

## Teknologi yang Digunakan

### Backend (`kafe-backend`)
- **Bahasa & Framework:** Go (Golang), Fiber v3
- **ORM & Database:** GORM, MySQL
- **Keamanan & Autentikasi:** JWT (`golang-jwt`), `bcrypt` password hashing, Role-Based Access Control (RBAC)
- **Arsitektur:** Layered Architecture (`handler`, `service`, `repository`, `model`, `dto`, `middleware`)

### Frontend (`kafe-frontend`)
- **Library & Build Tool:** React, Vite
- **Routing & State:** React Router DOM, React Context API (`AuthContext`)
- **Styling:** Tailwind CSS

### Infrastruktur & Deployment
- **Web Server & Reverse Proxy:** Nginx (aaPanel) dengan sertifikat SSL HTTPS
- **Manajemen Proses:** Systemd / background service di Linux VPS

---

## Cara Menjalankan Proyek secara Lokal

### Prasyarat
- Go versi 1.22 atau lebih baru
- Node.js versi 18+ dan npm
- MySQL Server

### 1. Menjalankan Backend (`kafe-backend`)

1. Masuk ke direktori backend:
   ```bash
   cd kafe-backend
   ```

2. Salin file contoh environment dan sesuaikan konfigurasi database serta JWT secret:
   ```bash
   cp .env.example .env
   ```

   Pastikan variabel berikut terisi dengan benar di `.env`:
   ```env
   PORT=3039
   DB_DSN=user:password@tcp(127.0.0.1:3306)/kafe_tekkom?charset=utf8mb4&parseTime=True&loc=Local
   JWT_SECRET=rahasia_jwt_kafe_tekkom
   ```

3. Unduh dependensi dan jalankan server:
   ```bash
   go mod tidy
   go run ./cmd/api
   ```

   *(Server akan berjalan pada `http://localhost:3039` dan otomatis membuat akun admin default saat pertama kali dijalankan).*

### 2. Menjalankan Frontend (`kafe-frontend`)

1. Buka terminal baru dan masuk ke direktori frontend:
   ```bash
   cd kafe-frontend
   ```

2. Salin file contoh environment:
   ```bash
   cp .env.example .env
   ```

   Pastikan URL API mengarah ke server backend lokal:
   ```env
   VITE_API_URL=http://localhost:3039/api
   ```

3. Instal dependensi dan jalankan server pengembangan:
   ```bash
   npm install
   npm run dev
   ```

4. Buka browser dan akses alamat yang tampil di terminal (umumnya `http://localhost:5173`).

---

## URL Deployment & Video Presentasi

- **URL Aplikasi (Produksi):** https://dd3.athafa.cloud
- **Tautan Video Demo & Presentasi:** https://youtu.be/hs7VHPOFLQ4
---

## Akun Uji (Demo)

Gunakan kredensial berikut untuk menguji hak akses masing-masing peran pada aplikasi:

| Role | Email | Password | Hak Akses Utama |
| --- | --- | --- | --- |
| **Admin** | `admin@kafe.com` | `admin123` | Kelola Menu (CRUD), Kelola Member (CRUD & diskon), Lihat semua pesanan, ubah status pesanan, dan hapus pesanan. |
| **Pelanggan** | `pelanggan@kafe.com` *(atau daftar lewat halaman Register)* | `pelanggan123` | Lihat daftar menu, buat pesanan baru, dan lihat riwayat pesanan milik akun sendiri. |

---

## Dokumentasi REST API

Base URL Produksi: `https://dd3.athafa.cloud/api`

Untuk endpoint yang memerlukan **Auth**, sertakan header HTTP: `Authorization: Bearer <token_jwt>`

### 1. Status & Autentikasi

| Method | Endpoint | Keterangan | Auth | Role |
| --- | --- | --- | --- | --- |
| `GET` | `/api/status` | Mengecek status kesehatan (*health check*) layanan backend. | Tidak | Publik |
| `POST` | `/api/auth/register` | Mendaftarkan akun pengguna baru (role default: `pelanggan`). | Tidak | Publik |
| `POST` | `/api/auth/login` | Masuk ke sistem dan mendapatkan token JWT beserta data profil. | Tidak | Publik |
| `GET` | `/api/auth/profil` | Mengambil data profil pengguna yang sedang login. | Ya | Semua (`admin`, `pelanggan`) |
| `POST` | `/api/auth/logout` | Mengakhiri sesi pengguna. | Ya | Semua (`admin`, `pelanggan`) |

### 2. Manajemen Menu

| Method | Endpoint | Keterangan | Auth | Role |
| --- | --- | --- | --- | --- |
| `GET` | `/api/menu` | Mengambil daftar menu (mendukung query `page`, `limit`, `search`, `kategori`). | Ya | Semua (`admin`, `pelanggan`) |
| `GET` | `/api/menu/:id` | Mengambil detail satu menu berdasarkan ID. | Ya | Semua (`admin`, `pelanggan`) |
| `POST` | `/api/menu` | Menambahkan item menu baru. | Ya | `admin` |
| `PUT` | `/api/menu/:id` | Memperbarui data menu berdasarkan ID. | Ya | `admin` |
| `DELETE` | `/api/menu/:id` | Menghapus menu berdasarkan ID. | Ya | `admin` |

### 3. Manajemen Member

| Method | Endpoint | Keterangan | Auth | Role |
| --- | --- | --- | --- | --- |
| `GET` | `/api/member` | Mengambil daftar member (mendukung query `page`, `limit`, `search`, `aktif`). | Ya | `admin` |
| `GET` | `/api/member/:id` | Mengambil detail data member berdasarkan ID. | Ya | `admin` |
| `POST` | `/api/member` | Menambahkan data member baru beserta persentase diskon (`0–100`). | Ya | `admin` |
| `PUT` | `/api/member/:id` | Memperbarui data dan status keaktifan member. | Ya | `admin` |
| `DELETE` | `/api/member/:id` | Menghapus data member berdasarkan ID. | Ya | `admin` |

### 4. Transaksi Pesanan

| Method | Endpoint | Keterangan | Auth | Role |
| --- | --- | --- | --- | --- |
| `GET` | `/api/pesanan` | Mengambil daftar pesanan (`admin`: semua pesanan; `pelanggan`: pesanan sendiri; mendukung `page`, `limit`, `status`). | Ya | Semua (`admin`, `pelanggan`) |
| `GET` | `/api/pesanan/:id` | Mengambil rincian item dan total transaksi pesanan berdasarkan ID. | Ya | Semua (`admin`, `pelanggan`) |
| `POST` | `/api/pesanan` | Membuat pesanan baru (perhitungan subtotal, diskon member, dan total dilakukan di server). | Ya | Semua (`admin`, `pelanggan`) |
| `PUT` | `/api/pesanan/:id` | Memperbarui status pesanan (`menunggu`, `diproses`, `selesai`). | Ya | `admin` |
| `DELETE` | `/api/pesanan/:id` | Menghapus data pesanan berdasarkan ID. | Ya | `admin` |
```