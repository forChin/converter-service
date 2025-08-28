## Build:
```
  make build
```

## Run locally (reads .env):
```
  make run
```

## Docker:
```
  make docker
  docker run -p 8070:8070 --env-file .env converter-service:latest
```

## Endpoints:
  `POST /convert` - converts input XML to JSON and vice versa.

1) `Content-Type`: `application/json` -> returns `application/xml`

```
curl --location 'http://127.0.0.1:8070/convert' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <your-token>' \
--data '{
"person": {
    "name": "John Doe",
    "age": 30,
    "certifications": [
    {
        "title": "CS758",
        "institution": "Harvard"
    },
    {
        "title": "CS768",
        "institution": "Stanford"
    }
    ]
}
}'
```

2) `Content-Type`: `application/xml` -> returns `application/json`

```
curl --location 'http://127.0.0.1:8070/convert' \
--header 'Content-Type: application/xml' \
--header 'Authorization: Bearer <your-token>' \
--data '<person>
    <name>John Doe</name>
    <age>30</age>
    <certifications>
        <certificate>
            <title>CS758</title>
            <institution>Harvard</institution>
        </certificate>
        <certificate>
            <title>CS768</title>
            <institution>Stanford</institution>
        </certificate>
    </certifications>
</person>'
```

Errors are returned as JSON: ```{"error":"..."}```
