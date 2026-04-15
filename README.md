# Name Gender Classifier API

A single-endpoint REST API written in Go (no frameworks) that classifies a name's gender by proxying the [Genderize.io](https://genderize.io) API and returning a processed, structured response.

## Requirements

- Go 1.18+

## Running

```bash
go run main.go
```

Server starts on port `8080`.

## Endpoint

### `GET /api/classify`

Classifies the gender of a given name.

**Query Parameters**

| Parameter | Type   | Required | Description        |
|-----------|--------|----------|--------------------|
| `name`    | string | Yes      | The name to classify |

**Success Response — 200 OK**

```json
{
  "status": "success",
  "data": {
    "name": "john",
    "gender": "male",
    "probability": 0.99,
    "sample_size": 1234,
    "is_confident": true,
    "processed_at": "2026-04-15T10:21:37Z"
  }
}
```

| Field | Description |
|---|---|
| `name` | The name that was queried |
| `gender` | `"male"` or `"female"` |
| `probability` | Confidence score from Genderize (0–1) |
| `sample_size` | Number of data points used (renamed from `count`) |
| `is_confident` | `true` when `probability >= 0.7` AND `sample_size >= 100` |
| `processed_at` | UTC timestamp of when the request was processed (ISO 8601) |

**Error Responses**

| Status | Condition |
|---|---|
| 400 Bad Request | `name` parameter is missing or empty |
| 502 Bad Gateway | Genderize API is unreachable |
| 500 Internal Server Error | Upstream response could not be read or parsed |

All errors follow this structure:

```json
{
  "status": "error",
  "message": "<error message>"
}
```

**Edge Case — No Prediction Available**

If Genderize returns `null` for gender or `0` for count, the response is:

```json
{
  "status": "error",
  "message": "No prediction available for the provided name"
}
```

## Examples

```bash
# Success
curl "http://localhost:8080/api/classify?name=john"

# Missing parameter
curl "http://localhost:8080/api/classify"

# Empty parameter
curl "http://localhost:8080/api/classify?name="
```

## Notes

- All responses include `Access-Control-Allow-Origin: *`
- Upstream API timeout is 5 seconds
- No external dependencies — uses Go standard library only
