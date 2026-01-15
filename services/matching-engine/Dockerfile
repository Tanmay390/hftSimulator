# Stage 1: Build the application
FROM rust:1.80-bookworm as builder
WORKDIR /app

# FIX: Install the Protobuf compiler, which is needed by tonic-build
RUN apt-get update && apt-get install -y protobuf-compiler

# Copy the Cargo files from their actual location
COPY services/matching-engine/Cargo.toml services/matching-engine/Cargo.lock ./

# This step caches all the dependencies based on the lock file
RUN mkdir src && echo "fn main(){}" > src/main.rs && cargo build --release
RUN rm -f target/release/deps/matching_engine*

# Now copy the actual source code, build script, and proto files
COPY services/matching-engine/src ./src
COPY services/matching-engine/build.rs ./
COPY proto ./proto

# Build the real project
RUN cargo build --release

# Stage 2: Create the final, small image
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/target/release/matching-engine .
CMD ["./matching-engine"]