# Kafe Tekkom — Frontend

Frontend Sistem Pemesanan Kafe berbasis React dan Vite.
Aplikasi terintegrasi dengan REST API Go Fiber v3
dan database MySQL.

## Teknologi

- React 18
- Vite 5
- React Router DOM v6
- Tailwind CSS
- Context API
- Fetch API
- JWT Authentication

## Fitur

### Administrator

- Login dan logout.
- Melihat dashboard dan profil.
- Mengelola data menu.
- Mengelola data member.
- Pagination, pencarian, dan filter data.
- Mengelola pesanan melalui modul Anggota C.

### Pelanggan

- Registrasi, login, dan logout.
- Melihat dashboard dan profil.
- Melihat daftar menu.
- Membuat dan melihat pesanan melalui modul Anggota C.

## Persyaratan

- Node.js 22 atau versi yang kompatibel.
- npm.
- Backend Go Fiber v3 yang sudah berjalan.
- Database MySQL yang terhubung dengan backend.

## Instalasi Lokal

Clone repository:

```bash
git clone https://github.com/braamnzy/cafe-tekkom-web.git
cd cafe-tekkom-web/kafe-frontend
npm install
```

Salin file .env.example menjadi .env.

Konfigurasi environment:

```env
VITE_API_URL=http://localhost:3000/api
```

Jalankan frontend:

```bash
npm run dev
```

Akses aplikasi melalui:

http://localhost:5173

Pastikan backend berjalan pada port 3000.

## Production Build

```bash
npm run build
```

Hasil build tersedia pada folder dist/.

Untuk melihat hasil build secara lokal:

```bash
npm run preview
```

## Struktur Folder

```text
kafe-frontend/
├── public/
├── src/
│   ├── api/
│   │   └── client.js
│   ├── components/
│   │   ├── Alert.jsx
│   │   ├── DataTable.jsx
│   │   ├── FormField.jsx
│   │   ├── Layout.jsx
│   │   ├── Loading.jsx
│   │   └── ProtectedRoute.jsx
│   ├── context/
│   │   └── AuthContext.jsx
│   ├── pages/
│   │   ├── Dashboard.jsx
│   │   ├── Login.jsx
│   │   ├── Register.jsx
│   │   ├── Profil.jsx
│   │   ├── Menu.jsx
│   │   ├── Member.jsx
│   │   └── Pesanan.jsx
│   ├── utils/
│   │   └── format.js
│   ├── App.jsx
│   ├── index.css
│   └── main.jsx
├── .env.example
├── package.json
├── vite.config.js
└── vercel.json
```

## Integrasi API

Frontend menggunakan src/api/client.js sebagai fetch
wrapper untuk komunikasi dengan backend.

Token JWT disertakan pada header Authorization dengan
format Bearer Token untuk endpoint yang memerlukan
autentikasi.

Respons HTTP 401 ditangani dengan menghapus sesi lokal
dan mengarahkan pengguna ke halaman login.

Hak akses halaman dikendalikan menggunakan ProtectedRoute,
sedangkan otorisasi endpoint tetap dilakukan oleh backend.

## Routing

| Route     | Hak Akses           |
| --------- | ------------------- |
| /login    | Publik              |
| /register | Publik              |
| /         | Admin dan pelanggan |
| /profil   | Admin dan pelanggan |
| /menu     | Admin dan pelanggan |
| /member   | Admin               |
| /pesanan  | Admin dan pelanggan |

## Deployment Vercel

Konfigurasi proyek:

- Framework Preset: Vite
- Root Directory: kafe-frontend
- Install Command: npm install
- Build Command: npm run build
- Output Directory: dist

Tambahkan environment variable:

```env
VITE_API_URL=https://URL-BACKEND-PRODUKSI/api
```

Ganti URL tersebut dengan URL backend hasil deployment.

Pastikan URL frontend produksi terdaftar pada
CORS_ORIGIN di backend.

File vercel.json digunakan untuk mendukung routing SPA
agar refresh halaman tidak menghasilkan error 404.

## Pembagian Implementasi Frontend

Anggota B:

- Login
- Register
- Profil
- Dashboard
- Menu
- Member
- Integrasi dan deployment frontend

Anggota C:

- Pesanan

## Status Pengujian

- Build backend: berhasil.
- Koneksi MySQL dan AutoMigrate: berhasil.
- Build frontend: berhasil.
- Pengujian CRUD dan autentikasi end-to-end:
  dilakukan setelah integrasi seluruh anggota.
- Deployment produksi: menunggu integrasi backend.

---

Responsi Pemrograman Web 2

Universitas Jenderal Soedirman
