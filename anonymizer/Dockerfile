# ---- Build Stage ----
FROM rust:1.99-alpine AS builder

RUN apk add --no-cache musl-dev gcc

WORKDIR /app

# Copy manifest files first for dependency caching
COPY Cargo.toml Cargo.lock ./

# Create dummy src to build dependencies only
RUN mkdir -p src/bin && echo 'fn main() {}' > src/main.rs && cp src/main.rs src/bin/elocode-mask.rs && echo '' > src/lib.rs
RUN cargo build --release --no-default-features --features server --bin elocode-anonymizer 2>/dev/null || true

# Copy actual source code
COPY src/ src/

# Touch to invalidate the dummy build cache for our source files
RUN touch src/main.rs src/lib.rs

# Build the service only; the command line tool runs on people's own computers
RUN cargo build --release --no-default-features --features server --bin elocode-anonymizer

# ---- Runtime Stage ----
FROM alpine:3.23

RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/target/release/elocode-anonymizer .

EXPOSE 8090

ENV ANONYMIZER_PORT=8090
ENV RUST_LOG=info

CMD ["./elocode-anonymizer"]
