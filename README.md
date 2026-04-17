# hng14-devops
# HNG14 DevOps — Go REST API

A simple REST API written in Go, served behind Nginx, and managed with systemd.

---

## Running Locally

**Prerequisites:** Go 1.21+

```bash
git clone https://github.com/Ace2489/hng14-devops.git
cd hng14-devops
go run ./server
```

The server starts on `http://localhost:3000`.

---

## Endpoints

### `GET /`
Returns a confirmation that the API is running.

```json
{
  "message": "API is running"
}
```

---

### `GET /health`
Returns the health status of the service.

```json
{
  "message": "healthy"
}
```

---

### `GET /me`
Returns the author's details.

```json
{
  "name": "Ace",
  "email": "ashteni99@gmail.com",
  "github": "https://github.com/ace2489"
}
```

---

## Live Deployment

[https://ace2489.duckdns.org](https://ace2489.duckdns.org)

The app runs on port 3000. Public traffic is proxied through Nginx. The process is managed by systemd and restarts automatically on failure.
