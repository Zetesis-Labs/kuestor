FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates cmake curl git ninja-build pkg-config python3 xz-utils \
    && rm -rf /var/lib/apt/lists/*
RUN curl -fsSL -o /tmp/wasi-sdk.tar.gz \
    https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-25/wasi-sdk-25.0-arm64-linux.tar.gz \
    && tar -C /opt -xzf /tmp/wasi-sdk.tar.gz \
    && rm /tmp/wasi-sdk.tar.gz
WORKDIR /workspace
ENTRYPOINT ["/bin/sh", "tools/poppler-wasm/build.sh"]
