# Dormitory

ระบบจัดการหอพัก (Dormitory Management System) สำหรับเจ้าของหอและผู้เช่า ช่วยจัดการห้องพัก ผู้เช่า ค่าเช่า ค่าน้ำค่าไฟ และการชำระเงินได้ในที่เดียว

## เริ่มพัฒนา (Development)

คู่มือนี้ใช้สำหรับรันระบบบนเครื่องเพื่อพัฒนาและรัน test ในเครื่อง ส่วน production จะใช้ค่าตั้งค่าคนละชุดและไม่ควรใช้รหัสผ่านตัวอย่างด้านล่าง

### สิ่งที่ต้องมี

| เครื่องมือ | เวอร์ชัน/หมายเหตุ | ใช้ทำอะไร |
| --- | --- | --- |
| [Git](https://git-scm.com/) | เวอร์ชันล่าสุดที่ใช้ได้ | โคลนและจัดการโค้ด |
| [Docker Desktop](https://www.docker.com/products/docker-desktop/) หรือ Docker Engine + Docker Compose v2 | ต้องเรียกคำสั่ง `docker compose` ได้ | รัน MySQL 8, RustFS และทั้ง stack ในวิธีหลัก |
| [Go](https://go.dev/dl/) | 1.26.2 ขึ้นไป ตาม `go.mod` | รัน backend, รัน backend test และติดตั้ง Goose |
| [Node.js](https://nodejs.org/) | 22 LTS พร้อม npm | รัน frontend และ frontend test; เป็น major เดียวกับ CI |
| [Goose CLI](https://github.com/pressly/goose) | รุ่นล่าสุด | รัน SQL migration ใน `backend/migration` |

RustFS ไม่ต้องติดตั้งแยกเมื่อใช้ Docker Compose และไม่ต้องสร้าง bucket เอง เพราะ backend จะตรวจสอบและสร้าง bucket ให้ตอนเริ่มทำงาน ส่วน frontend test ไม่ต้องใช้ browser เพิ่มเติม

ติดตั้ง Goose ด้วย Go แล้วตรวจว่าคำสั่ง `goose` เรียกได้:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -version
```

ถ้าเรียก `goose` ไม่พบ ให้เพิ่มโฟลเดอร์ bin ของ Go ใน `PATH` โดยดูตำแหน่งจาก `go env GOPATH` (ค่าเริ่มต้นบน Windows คือ `%USERPROFILE%\go\bin` และบน macOS/Linux คือ `$HOME/go/bin`)

### 1. เตรียมโปรเจกต์และไฟล์ environment

โคลนโปรเจกต์และเข้าไปที่รากโปรเจกต์:

```bash
git clone <repository-url>
cd dormitory
```

สร้างไฟล์ `.env` จาก template เฉพาะฝั่งที่ยังไม่มีไฟล์ อย่าเขียนทับไฟล์ที่ตั้งค่าไว้แล้วโดยไม่สำรองข้อมูลก่อน

macOS, Linux หรือ Git Bash:

```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

PowerShell บน Windows:

```powershell
Copy-Item backend\.env.example backend\.env
Copy-Item frontend\.env.example frontend\.env
```

ไฟล์ `.env` ถูก ignore และต้องไม่ถูก commit ค่าด้านล่างเป็นค่าสำหรับ dev ที่อ้างอิงจาก `docker-compose.yml` และไฟล์ตัวอย่างเท่านั้น

#### ตั้งค่า `backend/.env`

การ copy template อย่างเดียวไม่พอ เพราะค่าตัวอย่างบางตัวไม่ตรงกับ MySQL ของ Compose ให้ตรวจและแก้ค่าที่จำเป็นเหล่านี้

| ตัวแปร | รัน backend ใน Compose | รัน backend บนเครื่องเอง | หมายเหตุ |
| --- | --- | --- | --- |
| `JWT_ACCESS_SECRET` | ค่า random ยาวอย่างน้อย 32 ตัวอักษร | ค่า random ยาวอย่างน้อย 32 ตัวอักษร | ห้ามใช้ค่า placeholder ในไฟล์ตัวอย่าง |
| `DB_USER` | `root` | `root` | ต้องตรงกับ user ของ MySQL |
| `DB_PASSWORD` | `1234` | `1234` | ค่าตัวอย่างเป็นค่าว่าง แต่ Compose ตั้งรหัสผ่านไว้เป็น `1234` |
| `DB_HOST` | `db` | `127.0.0.1` | `db` เป็นชื่อ service ใน Compose และใช้ได้เฉพาะภายใน container |
| `DB_PORT` | `3306` | `3306` | เป็น port ของ MySQL ภายใน Compose ที่ publish ไปที่เครื่อง |
| `DB_NAME` | `mydb` | `mydb` | Compose สร้างฐานข้อมูลชื่อ `mydb` ไม่ใช่ `backend` |
| `CORS_ALLOW_ORIGINS` | `http://localhost:3000` | `http://localhost:3000` | ต้องตรงกับ origin ของ frontend |
| `S3_ENDPOINT` | `rustfs:9000` | `127.0.0.1:9000` | ถ้าไม่เปิด RustFS บนเครื่องให้เว้นว่างเพื่อเก็บไฟล์ใน `UPLOAD_DIR` แทน |
| `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET` | ตรงกับ service `rustfs` | ตรงกับ RustFS ที่ใช้ | ค่าเริ่มต้นตรงกับ Compose อยู่แล้ว |
| `S3_USE_SSL` | `false` | `false` | dev ใช้ HTTP ภายในเครื่อง |
| `GOOSE_DRIVER` | `mysql` | `mysql` | Goose รันบนเครื่องและใช้ MySQL ผ่าน port ที่ Compose เปิดไว้ |
| `GOOSE_DBSTRING` | `root:1234@tcp(127.0.0.1:3306)/mydb?charset=utf8mb4&parseTime=True&loc=Local` | ค่าเดียวกับ Compose | ต้องใช้ `127.0.0.1` และชื่อฐานข้อมูล `mydb` ไม่ใช่ `db` และ `backend` |
| `GOOSE_MIGRATION_DIR` | `./migration` | `./migration` | เป็น path จากโฟลเดอร์ `backend` |

ถ้าเปลี่ยนรหัสผ่าน MySQL หรือชื่อฐานข้อมูล ต้องแก้ `DB_PASSWORD`/`DB_NAME` และ `GOOSE_DBSTRING` ให้ตรงกันด้วย ค่า `ARGON2_*`, `JWT_ACCESS_TTL`, `REFRESH_TTL` และค่าของ cookie ในไฟล์ตัวอย่างใช้สำหรับ dev ได้ตามคอมเมนต์ใน [`backend/.env.example`](backend/.env.example)

#### ตั้งค่า `frontend/.env`

ค่าที่ต้องใช้คือ:

```dotenv
NEXT_PUBLIC_API_URL=http://localhost:8080
```

URL นี้ถูกใช้ใน browser จึงต้องเป็น URL ที่เครื่องผู้พัฒนาเรียกได้ ไม่ใช่ชื่อ container และต้องแก้ตามพอร์ต backend ถ้าเปลี่ยนพอร์ต

### 2. รันทั้ง stack ด้วย Docker Compose (วิธีหลัก)

ทำตามลำดับจากรากโปรเจกต์

1. เริ่มเฉพาะฐานข้อมูลและ object storage ก่อน แล้วรอให้ MySQL พร้อมรับ connection และ RustFS มีสถานะ `healthy` ใน `docker compose ps` (ครั้งแรกอาจใช้เวลาสร้าง volume และฐานข้อมูล)

   ```bash
   docker compose up -d db rustfs
   docker compose ps
   ```

   ถ้ายังไม่แน่ใจว่า MySQL พร้อมหรือยัง ดู log ได้ด้วย `docker compose logs -f db` แล้วกด `Ctrl+C` เพื่อออกจากหน้าดู log โดย container ยังทำงานต่อ

2. รัน migration จากโฟลเดอร์ `backend` ต้องทำก่อนเปิด backend ครั้งแรก เพราะ server ไม่ได้สร้าง schema ทั้งหมดให้อัตโนมัติ

   ```bash
   cd backend
   goose -env .env up
   goose -env .env status
   cd ..
   ```

3. เปิด frontend และ backend พร้อม hot reload

   ```bash
   docker compose up --build
   ```

   ครั้งแรกจะ build image และติดตั้ง dependency จึงอาจใช้เวลานาน ถ้าต้องการรันเบื้องหลังให้ใช้ `docker compose up --build -d` แล้วดู log ด้วย `docker compose logs -f backend frontend`

4. ตรวจว่าแต่ละส่วนทำงาน:

   | ส่วน | ที่อยู่ |
   | --- | --- |
   | Frontend | http://localhost:3000 |
   | Backend API | http://localhost:8080 |
   | Health check | http://localhost:8080/health ควรตอบ `{"status":"ok"}` |
   | RustFS S3 API | http://localhost:9000 |
   | RustFS Console | http://localhost:9001/rustfs/console/ |

backend ใน container ใช้ Air และ frontend ใช้ `next dev` จึง rebuild/restart เมื่อแก้ซอร์สที่ mount เข้ามา ส่วนการเปลี่ยน dependency ต้อง build image ใหม่ และถ้า `node_modules` ใน named volume ยังเป็นชุดเดิมอาจต้องล้าง volume เฉพาะของ frontend ก่อนเริ่มใหม่

คำสั่งที่ใช้บ่อย:

| คำสั่ง | ผลลัพธ์ |
| --- | --- |
| `docker compose ps` | ดูสถานะ container และ health ของ RustFS |
| `docker compose logs -f backend` | ดู log backend แบบต่อเนื่อง |
| `docker compose restart backend` | restart backend โดยไม่ลบข้อมูล |
| `docker compose down` | หยุดและลบ container แต่เก็บข้อมูลใน volume |
| `docker compose down -v` | หยุดและลบทุก volume รวมถึงฐานข้อมูล ไฟล์ที่อัปโหลด และ `node_modules` ของ frontend |

### 3. ทางเลือก: รัน backend และ frontend บนเครื่องเอง

วิธีนี้เหมาะเมื่อต้องการ debug โค้ดโดยตรง ยังใช้ Docker Compose สำหรับ MySQL ได้ และใช้ Go กับ Node.js ที่ติดตั้งบนเครื่อง

1. เปิดเฉพาะ dependency ที่ต้องใช้ อย่างน้อยคือ MySQL:

   ```bash
   docker compose up -d db
   ```

   ถ้าจะใช้ RustFS ด้วยให้ใช้ `docker compose up -d db rustfs` แล้วตั้ง `S3_ENDPOINT=127.0.0.1:9000` ใน `backend/.env` ถ้าไม่ใช้ RustFS ให้เว้น `S3_ENDPOINT` ว่างเพื่อเก็บไฟล์ใน `backend/uploads`

2. ตรวจว่า `backend/.env` ใช้ `DB_HOST=127.0.0.1`, `DB_PASSWORD=1234`, `DB_NAME=mydb` และ `GOOSE_DBSTRING` ชี้ไปที่ `127.0.0.1:3306/mydb` แล้วรัน migration:

   ```bash
   cd backend
   goose -env .env up
   ```

3. เปิด backend ใน terminal แรก โดยทำงานจากโฟลเดอร์ `backend` เพื่อให้อ่าน `.env` ถูกไฟล์:

   ```bash
   go run ./cmd/server
   ```

4. เปิด frontend ในอีก terminal จากรากโปรเจกต์:

   ```bash
   cd frontend
   npm ci
   npm run dev
   ```

5. เปิด http://localhost:3000 และตรวจ http://localhost:8080/health เช่นเดียวกับวิธี Compose

### 4. รัน test

test ชุดเริ่มต้นไม่ต้องเปิด MySQL, RustFS, backend server หรือ frontend server

#### Frontend

ทำงานจากโฟลเดอร์ `frontend`:

```bash
npm ci
npm test
```

รัน `npm ci` ครั้งแรกหรือเมื่อ `package-lock.json` เปลี่ยน คำสั่ง `npm test` ใช้ Node test runner รันไฟล์ `lib/*.test.ts` โดยตรงด้วย type stripping และใช้ Node.js 22

ถ้า PowerShell บน Windows ไม่ยอมเรียก `npm` เพราะไม่ผ่าน execution policy ให้ใช้คำสั่งที่ลงท้ายด้วย `.cmd` เช่น `npm.cmd ci`, `npm.cmd test` หรือรันใน Git Bash/CMD

#### Backend

ทำงานจากโฟลเดอร์ `backend`:

```bash
go test ./...
```

คำสั่งนี้รัน test ของทุก package และดาวน์โหลด Go modules ให้อัตโนมัติเมื่อต้องใช้ network

test การ migrate ข้อมูล RBAC ใน `internal/repository` เป็น integration test แบบ opt-in และจะถูก skip ตามปกติ จะรันก็ต่อเมื่อกำหนด `RBAC_TEST_MYSQL_DSN` ให้ชี้ไปที่ MySQL 8 ที่ใช้ทดสอบโดยเฉพาะเท่านั้น เพราะ test สร้างและลบตาราง ไม่ควรชี้ไปที่ฐานข้อมูล dev ที่มีข้อมูลจริง

#### CI บน GitHub Actions

ไฟล์ [`.github/workflows/frontend-tests.yml`](.github/workflows/frontend-tests.yml) และ [`.github/workflows/backend-tests.yml`](.github/workflows/backend-tests.yml) ใช้คำสั่ง `npm ci` + `npm test` และ `go test ./...` แบบเดียวกับด้านบน

- PR หรือ push เข้า `main` ที่แก้ใต้ `frontend/**` จะรันเฉพาะ frontend test
- PR หรือ push เข้า `main` ที่แก้ใต้ `backend/**` จะรันเฉพาะ backend test
- ถ้าแก้ทั้งสองฝั่งจะรันทั้งสอง workflow และแต่ละ workflow ยังรันเมื่อมีการแก้ไฟล์ของตัวเอง

CI ปัจจุบันมีเฉพาะ test ไม่มี lint, typecheck หรือ build

### 5. แก้ปัญหาเบื้องต้น

| อาการ | สิ่งที่ควรตรวจ |
| --- | --- |
| backend ขึ้น error ว่าเชื่อมต่อ MySQL ไม่ได้ | ดูว่า `db` พร้อมแล้วหรือยัง และค่า `DB_HOST`, `DB_PASSWORD`, `DB_NAME` ตรงกับโหมดที่รัน ถ้า backend ใน Compose เริ่มก่อน MySQL พร้อม ให้ `docker compose restart backend` |
| `goose` ต่อฐานข้อมูลไม่ได้หรือหา database ไม่พบ | ตรวจว่า MySQL พร้อมแล้ว รันคำสั่งจาก `backend` และ `GOOSE_DBSTRING` ใช้ `127.0.0.1:3306/mydb` รวมถึงรหัสผ่านตรงกับ `DB_PASSWORD` |
| รัน backend บนเครื่องแล้วเชื่อมต่อ RustFS ไม่ได้ | `rustfs:9000` ใช้ได้เฉพาะใน Compose บนเครื่องต้องใช้ `127.0.0.1:9000` หรือเว้น `S3_ENDPOINT` ว่าง และต้องเปิด service `rustfs` ไว้ |
| เปิด frontend แล้วเรียก API ไม่ได้ | ตรวจว่า backend ทำงานที่ http://localhost:8080, `NEXT_PUBLIC_API_URL` ไม่มี trailing slash และ `CORS_ALLOW_ORIGINS` ตรงกับ origin ของ frontend |
| port ถูกใช้งานอยู่ | เปลี่ยน port ที่ map บน host ใน `docker-compose.yml` แล้วอัปเดต `NEXT_PUBLIC_API_URL` และ/หรือ `CORS_ALLOW_ORIGINS` ให้ตรงกัน |
| PowerShell ไม่ยอมเรียก `npm` | ใช้ `npm.cmd` หรือรันใน Git Bash/CMD ตามหัวข้อ frontend test |

## Technology

| ส่วน | เทคโนโลยี |
| --- | --- |
| Frontend | Next.js 16, React 19, TypeScript, Tailwind CSS 4 |
| Backend | Go, Gin, GORM |
| Database | MySQL 8 |
| Object storage | RustFS (S3-compatible) — เก็บไฟล์สลิปการชำระเงิน |
| Auth | JWT (access token) + Refresh token ใน HttpOnly cookie, รหัสผ่านเข้ารหัสด้วย Argon2id |
| Infrastructure | Docker, Docker Compose |
| CI | GitHub Actions — test frontend/backend ตามฝั่งที่มีการแก้ |

## Features

### ฝั่งผู้เช่า
- ดูบิลค่าเช่าและรายละเอียดค่าใช้จ่าย
- ชำระเงินผ่าน QR Code
- ดูสัญญาเช่า
- ดูประกาศจากหอพัก
- ดูข้อมูลหอพักและกฎระเบียบ
- แจ้งย้ายออก
- จัดการข้อมูลส่วนตัว

### ฝั่งเจ้าของหอ (Owner)
- Dashboard ภาพรวมของหอพัก
- จัดการห้องพักและผู้เช่า รองรับหลายอาคาร
- จดมิเตอร์น้ำ/ไฟ
- ออกบิลและตรวจสอบสลิปการชำระเงิน
- รายงานรายได้
- จัดการประกาศ
- ตั้งค่าระบบ

### ระบบสมาชิก
- สมัครสมาชิกและเข้าสู่ระบบด้วยอีเมลและรหัสผ่าน
- ตรวจสิทธิ์ด้วย RBAC จาก permission ที่ผูกกับ role โดยหนึ่งบัญชีมีหลาย role ได้
- role ระบบ `user`, `tenant`, `owner`, `admin` และ custom role ที่ผู้ดูแลสร้างได้

ค่า `users.role` และฟิลด์ `role` ใน API ยังคงอยู่ชั่วคราวเป็นสำเนาสำหรับ client เก่าและ rollback เท่านั้น ไม่ใช้ตัดสินสิทธิ์ การลบต้องรออย่างน้อยหนึ่ง release ที่ production เสถียร ตรวจ backfill/route/audit แล้วจึงใช้ migration แยกและลบโค้ดสำเนาในภายหลัง ระหว่าง rollout ห้ามแก้ `users.role` หรือตาราง RBAC โดยตรง

## โครงสร้าง Project

```
dormitory/
├── .github/workflows/        # GitHub Actions สำหรับ frontend/backend tests
├── frontend/                 # เว็บแอป Next.js (ฝั่งผู้เช่าและเจ้าของหอ)
├── backend/                  # REST API ด้วย Go และ SQL migrations
├── docker-compose.yml        # ชุดพัฒนา (hot reload, เปิดพอร์ต 3000/8080/3306/9000/9001)
└── README.md
```
