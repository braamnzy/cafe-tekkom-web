# Sistem Pemesanan Kafe (Kafe Tekkom UNSOED)

Aplikasi full-stack **Sistem Pemesanan Kafe** berbasis **Go Fiber (REST API)** dan **React (Vite)** dengan kontrol akses berbasis peran (*Role-Based Access Control*) untuk **Admin** dan **Pelanggan**.

---

## Fitur Utama

### Autentikasi & Otorisasi
- Registrasi dan login pengguna berbasis **JWT (JSON Web Token)** serta hashing password menggunakan **bcrypt**.
- Seeder akun **Admin** otomatis & idempoten saat server pertama kali dijalankan.
- Proteksi endpoint dan halaman berdasarkan peran (`admin` dan `pelanggan`).

### Manajemen Menu
- Daftar menu publik dengan dukungan paginasi (`page`, `limit`), pencarian (`search`), dan filter kategori (`kopi`, `non-kopi`, `makanan`, `snack`).
- Penambahan, pembaruan, dan penghapusan menu khusus oleh **Admin**.

### Manajemen Member
- Pendaftaran, pencarian, pembaruan, dan penghapusan data member kafe khusus oleh **Admin**.
- Integrasi nomor HP member saat transaksi pemesanan.

### Manajemen Pesanan
- Pembuatan pesanan multi-item oleh pelanggan beserta kalkulasi total harga dan keterkaitan member.
- Pelacakan riwayat dan status pesanan oleh pelanggan.
- Pemantauan seluruh pesanan masuk dan pembaruan status pesanan oleh **Admin**.

---

## Arsitektur & Teknologi

| Komponen | Teknologi |
| :--- | :--- |
| **Backend** | Go, Fiber v3, GORM, Go Playground Validator, JWT |
| **Database** | MySQL |
| **Frontend** | React, Vite, React Router |

### Struktur Direktori

```text
kafe-tekkom-unsoed/
├── kafe-backend/
│   ├── cmd/api/            # Entrypoint server (main.go) & seeder admin (seed.go)
│   └── internal/
│       ├── config/         # Konfigurasi environment
│       ├── database/       # Koneksi database & AutoMigrate
│       ├── dto/            # Request & Response Data Transfer Objects
│       ├── handler/        # HTTP Handlers (Status, Auth, Menu, Member, Pesanan)
│       ├── middleware/     # JWT Auth, Role Guard, Error Handler
│       ├── model/          # Model GORM
│       ├── repository/     # Akses data ke database
│       ├── router/         # Definisi rute API & CORS
│       ├── service/        # Logika bisnis aplikasi
│       └── utils/          # Helper format respons & validator
└── kafe-frontend/
    └── src/
        ├── api/            # Konfigurasi HTTP client
        ├── components/     # Komponen UI & ProtectedRoute
        ├── context/        # State autentikasi global (AuthContext)
        ├── pages/          # Halaman (Dashboard, Login, Register, Menu, Pesanan, Member, Profil)
        └── utils/          # Helper formatting
```

---

## Panduan Instalasi & Menjalankan Aplikasi

### 1. Prasyarat

- **Go** (versi 1.21 atau lebih baru)
- **Node.js** (versi 18 atau lebih baru) & **npm**
- **MySQL Server** (misalnya via Laragon / XAMPP / MySQL service)

### 2. Setup & Jalankan Backend (`kafe-backend`)

1. Buat database kosong di MySQL (misalnya bernama `kafe`).
2. Masuk ke direktori backend dan salin konfigurasi environment:

```bash
cd kafe-backend
cp .env.example .env
```

3. Sesuaikan nilai koneksi database (`DB_DSN`), `JWT_SECRET`, `PORT` (`3000`), dan `CORS_ORIGIN` di dalam file `.env`.
4. Unduh dependensi dan jalankan server:

```bash
go mod tidy
go run ./cmd/api
```

Server akan berjalan di `http://localhost:3000` dan otomatis membuat akun admin bawaan.

### 3. Setup & Jalankan Frontend (`kafe-frontend`)

1. Buka terminal baru, masuk ke direktori frontend, dan salin konfigurasi environment (jika tersedia `.env.example`):

```bash
cd kafe-frontend
cp .env.example .env.local
```

Pastikan variabel API mengarah ke backend lokal (contoh: `VITE_API_URL=http://localhost:3000/api`).

2. Pasang dependensi dan jalankan server pengembangan:

```bash
npm install
npm run dev
```

3. Buka URL aplikasi frontend yang tampil di terminal melalui browser.

---

## Akun Default (Seeder)

| Peran | Email | Password |
| --- | --- | --- |
| **Admin** | `admin@kafe.com` | `admin123` |

*(Akun pelanggan dapat dibuat langsung melalui halaman `/register`.)*

---

## Ringkasan Endpoint API

Base URL: `http://localhost:3000/api`

| Method | Endpoint | Akses | Keterangan |
| --- | --- | --- | --- |
| `GET` | `/status` | Publik | Cek status kesehatan server |
| `POST` | `/auth/register` | Publik | Registrasi akun pelanggan baru |
| `POST` | `/auth/login` | Publik | Login dan mendapatkan token JWT |
| `GET` | `/auth/profil` | Auth | Mengambil profil pengguna yang sedang login |
| `POST` | `/auth/logout` | Auth | Logout pengguna |
| `GET` | `/menu` | Publik | Daftar menu (paginasi, pencarian, filter kategori) |
| `GET` | `/menu/:id` | Publik | Detail satu item menu |
| `POST` | `/menu` | Admin | Tambah menu baru |
| `PUT` | `/menu/:id` | Admin | Perbarui data menu |
| `DELETE` | `/menu/:id` | Admin | Hapus menu |
| `GET` | `/member` | Admin | Daftar data member |
| `GET` | `/member/:id` | Admin | Detail member |
| `POST` | `/member` | Admin | Tambah member baru |
| `PUT` | `/member/:id` | Admin | Perbarui data member |
| `DELETE` | `/member/:id` | Admin | Hapus member |
| `GET` | `/pesanan` | Auth | Daftar pesanan (pelanggan: miliknya sendiri, admin: semua) |
| `GET` | `/pesanan/:id` | Auth | Detail pesanan |
| `POST` | `/pesanan` | Auth | Buat pesanan baru |
| `PUT` | `/pesanan/:id` | Admin | Perbarui status pesanan |
| `DELETE` | `/pesanan/:id` | Admin | Hapus pesanan |

---

## Pembagian Modul Tim

- **Anggota A (Andyka):** Setup kontrak dasar, modul Autentikasi (`Register`, `Login`, `Profil`, `Logout`), CRUD Menu, Endpoint Status, dan Seeder Admin (`feat/auth-menu`).
- **Anggota B (Nayla):** Modul Manajemen Pesanan dan kalkulasi transaksi (`feat/pesanan`).
- **Anggota C (Farhan):** Modul Manajemen Member dan antarmuka pengguna React (`feat/member-frontend`).
```
