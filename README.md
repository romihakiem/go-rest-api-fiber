# Go REST API Skeleton — Fiber

REST API skeleton menggunakan **[Fiber](https://gofiber.io/)**, **MySQL + GORM**, **JWT authentication**, full **CRUD**, dan **graceful shutdown**.

Struktur dan fitur setara dengan 5 skeleton sebelumnya (native/httprouter/Gorilla Mux/Gin/Echo). Yang paling beda dari Fiber: framework ini dibangun di atas **[fasthttp](https://github.com/valyala/fasthttp)**, bukan `net/http` standar Go — jadi **tidak kompatibel langsung** dengan `http.Handler`/middleware `net/http` biasa, tapi sebagai gantinya jauh lebih cepat untuk beban request tinggi.

## Fitur

- Routing & handler pakai `*fiber.Ctx`, route grouping (`app.Group`), middleware bawaan Fiber (`logger`, `recover`).
- Autentikasi JWT: Register, Login, Me (`/api/auth/*`).
- Full CRUD untuk resource `Item` dengan ownership check (user hanya bisa update/delete item miliknya sendiri; admin bisa semua).
- Pagination sebagai utility (`utils/pagination.go`) — `ParsePagination(c)` & `BuildPagination(page, limit, total)` — konsisten dengan skeleton Gin & Echo.
- Password di-hash bcrypt, tidak pernah dikembalikan di response (`json:"-"`).
- GORM AutoMigrate otomatis membuat tabel `users` dan `items` beserta foreign key.
- Graceful shutdown: `app.Shutdown()` dibungkus timeout manual 10 detik (lihat penjelasan di bawah).
- Middleware `AuthMiddleware` & `AdminOnly` bertipe `fiber.Handler` biasa (`func(*fiber.Ctx) error`), dipasang langsung sebagai parameter tambahan di route.

## Struktur Folder

```
go-rest-api-fiber/
├── main.go                    # Entry point + graceful shutdown (app.Shutdown + timeout)
├── go.mod
├── .env.example
├── config/
│   └── database.go            # Koneksi MySQL (GORM) + AutoMigrate
├── models/
│   ├── user.go                # Schema User
│   └── item.go                # Schema Item
├── middleware/
│   └── auth.go                # JWT auth middleware (fiber.Handler) + AdminOnly, pakai c.Locals
├── handlers/
│   ├── auth_handler.go        # Register, Login, Me
│   └── item_handler.go        # CRUD Item (pakai utils.Pagination)
├── routes/
│   └── routes.go              # SetupRoutes(app, db) — didaftarkan langsung ke *fiber.App
└── utils/
    ├── jwt.go                 # Generate & parse JWT
    ├── password.go             # Hash & verify bcrypt
    ├── response.go             # Helper response JSON standar (return error)
    └── pagination.go           # Helper pagination (ParsePagination, BuildPagination)
```

## Perbedaan Kunci vs Framework/Router Lain

| Aspek                   | Native/httprouter/Gorilla Mux          | Gin                      | Echo                                 | Fiber                                                                             |
| ----------------------- | -------------------------------------- | ------------------------ | ------------------------------------ | --------------------------------------------------------------------------------- |
| Fondasi                 | `net/http`                             | `net/http`               | `net/http`                           | **fasthttp** (bukan `net/http`)                                                   |
| Handler signature       | `func(w, r [, ps])`                    | `func(c *gin.Context)`   | `func(c echo.Context) error`         | `func(c *fiber.Ctx) error`                                                        |
| Return value handler    | tidak ada                              | tidak ada                | wajib `error`                        | wajib `error`                                                                     |
| Ambil path param        | `r.PathValue`/`ps.ByName`/`mux.Vars`   | `c.Param("id")`          | `c.Param("id")`                      | `c.Params("id")`                                                                  |
| Ambil query param       | `r.URL.Query().Get(...)`               | `c.Query(...)`           | `c.QueryParam(...)`                  | `c.Query(...)`                                                                    |
| Parse body JSON         | `json.NewDecoder(r.Body).Decode(&req)` | `c.ShouldBindJSON(&req)` | `c.Bind(&req)`                       | `c.BodyParser(&req)`                                                              |
| Simpan data per-request | `context.WithValue`                    | `c.Set` / `c.Get`        | `c.Set` / `c.Get`                    | `c.Locals(...)`                                                                   |
| Kirim response          | `json.NewEncoder(w).Encode(...)`       | `c.JSON(status, ...)`    | `return c.JSON(status, ...)`         | `return c.Status(status).JSON(...)`                                               |
| Middleware per-route    | bungkus handler / `.Use()`             | `.Use()` di Group        | parameter tambahan di route          | parameter tambahan di route                                                       |
| Graceful shutdown       | `http.Server{}` manual                 | `http.Server{}` manual   | `e.Start()`/`e.Shutdown(ctx)` bawaan | `app.Listen()`/`app.Shutdown()` bawaan (tanpa timeout built-in, dibungkus manual) |
| Dependency luar         | - / `httprouter` / `gorilla/mux`       | `gin-gonic/gin`          | `labstack/echo/v4`                   | `gofiber/fiber/v2`                                                                |

### Kenapa graceful shutdown-nya beda?

`app.Shutdown()` di Fiber **menunggu tanpa batas waktu** sampai semua koneksi aktif selesai — tidak menerima `context.Context` dengan timeout seperti `http.Server.Shutdown(ctx)` di versi lain. Supaya perilakunya tetap konsisten (maksimal tunggu 10 detik), di `main.go` dibungkus manual:

```go
shutdownDone := make(chan struct{})
go func() {
    app.Shutdown()
    close(shutdownDone)
}()

select {
case <-shutdownDone:
    // selesai normal
case <-time.After(10 * time.Second):
    // timeout, keluar paksa
}
```

> Catatan: versi Fiber yang lebih baru (v2.42+) sebenarnya sudah punya `app.ShutdownWithTimeout(d time.Duration) error` yang melakukan hal yang sama secara built-in. Skeleton ini sengaja pakai pola manual di atas supaya tetap jalan di rentang versi Fiber v2 yang lebih luas.

## Setup

### 1. Requirements

- Go 1.21 atau lebih baru
- MySQL 5.7+ / 8.x

### 2. Install dependencies

```bash
cd go-rest-api-fiber
go mod tidy
```

### 3. Buat file `.env`

```bash
cp .env.example .env
```

Isi `.env`:

```
APP_PORT=8080
APP_ENV=development

DB_USER=root
DB_PASSWORD=
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=test_go_api

JWT_SECRET=ganti-dengan-secret-yang-panjang-dan-acak
```

> Catatan: skeleton ini membaca env langsung dari `os.Getenv`. Jika ingin auto-load dari file `.env`, tambahkan package `github.com/joho/godotenv` dan panggil `godotenv.Load()` di awal `main()`.

### 4. Buat database

```sql
CREATE DATABASE test_go_api CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Tabel akan dibuat otomatis oleh GORM AutoMigrate saat aplikasi pertama kali dijalankan.

### 5. Jalankan aplikasi

```bash
go run main.go
```

Server berjalan di `http://localhost:8080`. Tekan `Ctrl+C` untuk melihat graceful shutdown bekerja.

## API Endpoints

### Auth

| Method | Endpoint             | Auth | Deskripsi                                   |
| ------ | -------------------- | ---- | ------------------------------------------- |
| POST   | `/api/auth/register` | ❌   | Registrasi user baru (role default: `user`) |
| POST   | `/api/auth/login`    | ❌   | Login, mengembalikan JWT                    |
| GET    | `/api/auth/me`       | ✅   | Ambil profil user yang sedang login         |

**Register**

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Romi","email":"romi@example.com","password":"secret123"}'
```

**Login**

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"romi@example.com","password":"secret123"}'
```

Response akan berisi `data.token` — gunakan sebagai Bearer token di endpoint yang protected.

**Me**

```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer <token>"
```

### Item (CRUD)

| Method | Endpoint         | Auth | Deskripsi                                                     |
| ------ | ---------------- | ---- | ------------------------------------------------------------- |
| GET    | `/api/items`     | ❌   | List item (support `?page=&limit=&category=&status=&search=`) |
| GET    | `/api/items/:id` | ❌   | Detail 1 item                                                 |
| POST   | `/api/items`     | ✅   | Buat item baru (owner = user yang login)                      |
| PUT    | `/api/items/:id` | ✅   | Update item (hanya owner/admin)                               |
| DELETE | `/api/items/:id` | ✅   | Hapus item (hanya owner/admin)                                |

**Create Item**

```bash
curl -X POST http://localhost:8080/api/items \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Laptop","description":"Laptop bekas","category":"Elektronik","price":5000000,"stock":3}'
```

**List Item (dengan pagination)**

```bash
curl "http://localhost:8080/api/items?page=1&limit=10&category=Elektronik&search=lap"
```

Response `data.pagination`:

```json
{
  "success": true,
  "message": "Items fetched successfully",
  "data": {
    "items": [ ... ],
    "pagination": { "page": 1, "limit": 10, "total": 23, "total_pages": 3 }
  }
}
```

**Update Item**

```bash
curl -X PUT http://localhost:8080/api/items/1 \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"stock":10,"status":"inactive"}'
```

**Delete Item**

```bash
curl -X DELETE http://localhost:8080/api/items/1 \
  -H "Authorization: Bearer <token>"
```

### Response Format

```json
{
    "success": true,
    "message": "Login successful",
    "data": { "token": "...", "user": { "...": "..." } }
}
```

Response error:

```json
{
    "success": false,
    "error": "Invalid email or password"
}
```

## Menggunakan Utility Pagination di Endpoint Lain

```go
page, limit, offset := utils.ParsePagination(c)

var total int64
db.Model(&models.SomethingElse{}).Count(&total)

var rows []models.SomethingElse
db.Offset(offset).Limit(limit).Find(&rows)

return utils.Success(c, fiber.StatusOK, "OK", fiber.Map{
    "rows":       rows,
    "pagination": utils.BuildPagination(page, limit, total),
})
```

## Catatan Pengembangan Lanjutan

- Tambahkan `AdminOnly` pada route yang butuh akses admin saja, contoh: `items.Delete("/:id", middleware.AuthMiddleware, middleware.AdminOnly, itemHandler.Delete)`.
- Karena Fiber berbasis fasthttp, **library berbasis `net/http.Handler`/`http.ResponseWriter` standar tidak bisa dipakai langsung** (mis. middleware net/http generik) — cari versi khusus Fiber, atau pakai adapter seperti `github.com/gofiber/adaptor`.
- Untuk validasi payload otomatis, pasang `go-playground/validator` secara manual (dipanggil di handler setelah `c.BodyParser`), karena Fiber tidak punya validasi bawaan seperti tag `binding` di Gin.
- Untuk dokumentasi Swagger otomatis, Fiber juga bisa dipasangi `swaggo/swag` + `gofiber/swagger` dengan pola anotasi yang sama seperti pada skeleton Gin.
- Untuk refresh token / token blacklist, tambahkan tabel `refresh_tokens` dan endpoint terkait.
