# Run
## Run standalone:
1) In the root of the project create '.env' config file with your values:
```
HOST=0.0.0.0
PORT=8070

KEYCLOAK_URL=http://localhost:8080
KEYCLOAK_REALM=local
KEYCLOAK_CLIENT_ID=converter-service-client-id
KEYCLOAK_CLIENT_SECRET=converter-service-client-secret
```
2) Build and run executable with env vars from '.env' file:
```
  make run
```

## Run in Docker:
1) In the root of the project create '.env' config file with your values:
```
HOST=0.0.0.0
PORT=8070

KEYCLOAK_URL=http://host.docker.internal:8080
KEYCLOAK_REALM=local
KEYCLOAK_CLIENT_ID=converter-service-client-id
KEYCLOAK_CLIENT_SECRET=converter-service-client-secret
```
2) Build docker image and run container with env vars from '.env' file:
```
  make docker
  docker run --add-host=host.docker.internal:host-gateway -p 8070:8070 --env-file .env converter-service:latest
```

## Run in docker-compose (with Keycloack):
1) In the root of the project create '.env' config file with your values:
```
HOST=0.0.0.0
PORT=8070

KEYCLOAK_URL=http://keycloak:8080
KEYCLOAK_REALM=local
KEYCLOAK_CLIENT_ID=converter-service-client-id
KEYCLOAK_CLIENT_SECRET=converter-service-client-secret
```
2) Run converter-service and keycloack containers with env vars from '.env' file:
```
  docker compose up
```

# Endpoints:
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
