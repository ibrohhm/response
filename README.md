# Go Response Library

A lightweight Go library for writing consistent JSON HTTP responses.

## Installation

```sh
go get github.com/ibrohhm/response
```

## Usage

```go
import "github.com/ibrohhm/response"
```

### WriteSuccess

Writes a successful JSON response. Defaults to `200 OK`.

```go
func GetUser(w http.ResponseWriter, r *http.Request) {
    user := User{ID: 1, Name: "John"}
    response.WriteSuccess(w, user, "user retrieved")
}
```

```json
{
  "data": { "id": 1, "name": "John" },
  "message": "user retrieved",
  "http_status": 200
}
```

With a custom status:

```go
func CreateUser(w http.ResponseWriter, r *http.Request) {
    user := User{ID: 2, Name: "Jane"}
    response.WriteSuccess(w, user, "user created", http.StatusCreated)
}
```

```json
{
  "data": { "id": 2, "name": "Jane" },
  "message": "user created",
  "http_status": 201
}
```

### WriteError

Writes an error JSON response. Defaults to `500 Internal Server Error`.

```go
func GetUser(w http.ResponseWriter, r *http.Request) {
    user, err := db.FindUser(id)
    if err != nil {
        response.WriteError(w, err, http.StatusNotFound)
        return
    }
    response.WriteSuccess(w, user, "user retrieved")
}
```

```json
{
  "message": "user not found",
  "http_status": 404
}
```

### Respond

Low-level helper that encodes any value as JSON with the given status code. Use this when you need full control over the response body.

```go
response.Respond(w, myCustomStruct, http.StatusOK)
```

## Response Envelope

All responses share the same JSON structure:

| Field         | Type   | Description                          |
|---------------|--------|--------------------------------------|
| `data`        | any    | Response payload (omitted on error)  |
| `message`     | string | Human-readable message               |
| `http_status` | int    | HTTP status code                     |
