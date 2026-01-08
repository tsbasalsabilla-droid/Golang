````md
# Golang Todo API

REST API sederhana untuk mengelola Todo List menggunakan bahasa Go (Golang).

## Fitur
- Create Todo  
- Get List Todo  
- Get Detail Todo  
- Update Todo  
- Delete Todo  
- Response menggunakan JSON  
- Menggunakan HTTP status code yang sesuai  

## Struktur Data Todo
```json
{
  "id": 1,
  "title": "Beli Apel",
  "description": "Apel merah untuk sarapan",
  "status": "pending",
  "created_at": "2026-01-08T10:00:00+07:00"
}
````

## Cara Menjalankan Project

Pastikan Go sudah terinstall.

```bash
go run main.go
```

Server akan berjalan di:
[http://localhost:8080](http://localhost:8080)

---

## Endpoint API

### 1. Create Todo

**POST** `/todos`

Request Body:

```json
{
  "title": "Beli Pisang",
  "description": "Pisang ambon"
}
```

Response:

```json
{
  "id": 1,
  "title": "Beli Pisang",
  "description": "Pisang ambon",
  "status": "pending",
  "created_at": "2026-01-08T10:00:00+07:00"
}
```

---

### 2. Get List Todo

**GET** `/todos`

Response:

```json
[
  {
    "id": 1,
    "title": "Beli Pisang",
    "description": "Pisang ambon",
    "status": "pending",
    "created_at": "2026-01-08T10:00:00+07:00"
  }
]
```

---

### 3. Get Detail Todo

**GET** `/todos/{id}`

Response:

```json
{
  "id": 1,
  "title": "Beli Pisang",
  "description": "Pisang ambon",
  "status": "pending",
  "created_at": "2026-01-08T10:00:00+07:00"
}
```

Jika data tidak ditemukan:

```json
{
  "message": "Todo not found"
}
```

---

### 4. Update Todo

**PUT** `/todos/{id}`

Request Body:

```json
{
  "title": "Beli Pisang",
  "description": "Pisang matang",
  "status": "done"
}
```

Response:

```json
{
  "id": 1,
  "title": "Beli Pisang",
  "description": "Pisang matang",
  "status": "done",
  "created_at": "2026-01-08T10:00:00+07:00"
}
```

---

### 5. Delete Todo

**DELETE** `/todos/{id}`

Response:

```json
{
  "message": "Todo deleted"
}
```

---

## Catatan

* Data disimpan sementara di memory (tanpa database)
* Cocok untuk pembelajaran REST API dasar menggunakan Golang

## Author

**Bilqis Tsabitah Salsabilla**
Siswi **SMK Negeri 4 Malang**
Jurusan **Rekayasa Perangkat Lunak (RPL)**

```
```
