# ---- build stage ----
# Pinned to Go 1.24 because the google.golang.org/genai SDK requires it.
FROM golang:1.24-alpine AS build
WORKDIR /src

# Cache dependencies separately from source for faster rebuilds.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a fully static binary so it runs in a scratch image (no libc needed).
# Trimpath + ldflags strip debug info to shrink the binary.
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---- run stage ----
# Distroless static gives us CA certs (needed for HTTPS to the Gemini API) and a
# non-root user, while staying tiny and attack-surface-minimal.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/server /app/server

# The server reads PORT (default 8080). Fly.io / Render set this automatically.
ENV PORT=8080
EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/app/server"]
