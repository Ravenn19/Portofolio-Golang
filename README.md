# Aplikasi Web Modern Berbasis Go dan React

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB)
![Gin](https://img.shields.io/badge/Gin-0099E1?style=for-the-badge&logo=go&logoColor=white)

Proyek portofolio yang menampilkan pengembangan aplikasi web modern dengan stack teknologi Golang (Gin Framework) dan React.js.

## 📝 Deskripsi Proyek

Membangun aplikasi web interaktif dan responsif dengan:
- **Backend**: Golang (Gin Framework) untuk performa tinggi
- **Frontend**: React.js untuk pengalaman pengguna yang modern

Tujuan: Menghasilkan aplikasi yang efisien, berkinerja tinggi, dan memberikan pengalaman pengguna yang optimal.

## 🛠 Tugas & Tanggung Jawab

Dalam proyek ini, saya bertanggung jawab untuk:

✔ Merancang dan mengembangkan REST API menggunakan Gin Framework  
✔ Menghubungkan frontend React dengan backend Golang  
✔ Mengelola state dan routing di React  
✔ Implementasi autentikasi dan komunikasi data antar sistem  
✔ Memastikan aplikasi responsif di berbagai perangkat  

## 🚀 Hasil yang Dicapai

✅ Aplikasi berjalan optimal di berbagai perangkat  
✅ Struktur kode yang rapi dan mudah dikembangkan (scalable)  
✅ Sistem API yang responsif dengan latency rendah  
✅ Frontend yang ramah pengguna dengan performa mulus  
✅ Arsitektur yang terorganisir dengan baik antara frontend dan backend  

## 🔧 Teknologi Utama

**Backend:**
- Golang 1.18+
- Gin Framework
- JWT untuk autentikasi
- GORM (opsional, jika menggunakan database)

**Frontend:**
- React.js 18+
- React Router
- State management (Redux/Context API)
- Axios untuk HTTP requests
- CSS Modules/Tailwind (sesuai implementasi)

## 📦 Struktur Proyek
project-root/
├── backend/ # Kode Golang (Gin)
│ ├── controllers/
│ ├── models/
│ ├── routes/
│ └── main.go
└── frontend/ # Aplikasi React
├── public/
├── src/
│ ├── components/
│ ├── pages/
│ ├── store/ # state management
│ └── App.js


## 📌 Cara Menjalankan

### Backend (Golang)
```bash
cd backend
go run main.go

cd frontend
npm install
npm start
