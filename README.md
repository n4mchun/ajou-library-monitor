# Ajou Library Monitor

아주대학교 도서관 캐럴 좌석 모니터링

## Project Structure

```plaintext
ajou-library-monitor/
├── cmd/
│   └── app/
│       └── main.go       # Entry point
├── internal/
│   ├── config/           # Configuration loading (.env)
│   ├── library/          # API Client and custom JSON types
│   └── notifier/         # Notification interface and implementations
├── .env                  # Environment variables (IGNORED by Git)
├── go.mod
└── go.sum
```

## Setup and Execution

### 1. Prerequisites

- Go (Version 1.25.4)
- Git

### 2. Clone the Repository

```bash
git clone https://github.com/n4mchun/ajou-library-monitor.git
cd ajou-library-monitor
```

### 3. Environment Variable Configuration

프로젝트 루트 디렉토리에 `.env` 파일 생성 후 다음과 같이 인증 토큰 작성

```
auth_token=YOUR_PYXIS_AUTH_TOKEN_HERE
```

### 4. Install Dependencies and Run

```
go mod tidy
go run cmd/app/main.go
```