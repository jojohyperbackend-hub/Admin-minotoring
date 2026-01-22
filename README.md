# Admin Monitoring Database 

## Cara Install Project

1. Clone repository:
```bash
git clone https://github.com/jojohyperbackend-hub/Admin-minotoring.git
cd Admin-minotoring
```

2. Buat file `.env` di folder root project dengan isi:
```
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=admin_monitoring
BCRYPT_COST=14
JWT_SECRET=JawaS
APP_PORT=8080
```

3. Install dependencies Go:
```bash
go mod tidy
```

4. Jalankan project:
```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`


## Cara Buat Database MariaDB/MySQL

1. Login ke MariaDB/MySQL melalui HeidiSQL, terminal atau tool favorit:
```sql
-- Buat database
CREATE DATABASE IF NOT EXISTS admin_monitoring;
USE admin_monitoring;

-- Buat tabel user
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL
);
```

## Struktur Folder
```
.
├── go.mod
├── main.go
├── .env
├── config
│   └── database.go
├── models
│   ├── auth.go
│   └── monitor.go
├── handlers
│   ├── auth.go
│   └── monitor.go
├── middlewares
│   └── auth.go
└── views
    ├── login.html
    └── dashboard.html
```


## Notes
- Semua data disimpan di MariaDB/MySQL
- Pastikan `.env` tidak dipublish ke git
- BCRYPT_COST disarankan 14 untuk kecepatan hash aman
-kalau kosong di dashboard emang kosong soalnya gw malas karena tadi malah semua database di MariaDB / Mysql ikut semua makanya gw kosongin
