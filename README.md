# Go Notes MCP

โปรเจกต์ฝึก backend ตามเส้นทาง:

```text
AI host -> MCP server -> Go service -> Repository -> PostgreSQL
                     \-> HTTP API
```

## Run locally

```powershell
Copy-Item .env.example .env
# แก้ POSTGRES_PASSWORD ใน .env ก่อนเริ่มฐานข้อมูล
docker compose up -d
$env:DATABASE_URL = "postgres://gomcp:YOUR_PASSWORD@localhost:5432/gomcp?sslmode=disable"
go run ./cmd/api
```

API เริ่มที่ `http://localhost:8080` โดยเปลี่ยน port ได้ผ่าน
`HTTP_ADDRESS` เช่น `$env:HTTP_ADDRESS = ":8081"` ระบบจะรัน database
migrations ที่ยังไม่เคยรันให้อัตโนมัติตอนเริ่มโปรแกรม

## Register the MCP server with Codex

ตั้งค่า `DATABASE_URL` แล้วรัน:

```powershell
.\scripts\register-codex-mcp.ps1
codex mcp list
```

สคริปต์จะ build `cmd/mcp` เป็น binary และลงทะเบียน stdio MCP server ชื่อ
`go-notes` ใน Codex หลังลงทะเบียนให้เริ่ม Codex session ใหม่เพื่อโหลด tools:
`list_notes`, `create_note`, `update_note`, และ `delete_note`

## Tests

```powershell
go test -count=1 ./...
```

Integration test ต้องใช้ฐานข้อมูลชื่อ `gomcp_test` เพื่อป้องกันการลบข้อมูลผิดฐาน:

```powershell
$env:TEST_DATABASE_URL = "postgres://gomcp:YOUR_PASSWORD@localhost:5432/gomcp_test?sslmode=disable"
go test -tags=integration -count=1 ./internal/postgres
```
