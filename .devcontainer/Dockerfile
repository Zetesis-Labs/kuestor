FROM golang:1.26-bookworm

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        libxml2-utils poppler-utils postgresql-client python3 git unzip ca-certificates curl gnupg sudo \
    && curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && corepack enable \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /opt/kuestor/plantillas/349 \
    && curl --fail --location --retry 3 --output /tmp/modelo349.jar https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_349/YB20349D.jar \
    && echo "65af392c91c62b7ee7f3c6bfe8a625e5cc4cd85ca9580f23440901015a7d2572  /tmp/modelo349.jar" | sha256sum --check \
    && unzip -p /tmp/modelo349.jar net/bizkaia/yb20349d/impresion/plantillas/YB34920.pdf > /opt/kuestor/plantillas/349/YB34920.pdf \
    && echo "ecee8a38c594df57adf4fb6909de0101984cd98d826c83a6b2dbedadb829f51e  /opt/kuestor/plantillas/349/YB34920.pdf" | sha256sum --check \
    && rm /tmp/modelo349.jar

RUN mkdir -p /opt/kuestor/plantillas/iva \
    && curl --fail --location --retry 3 --output /tmp/modeloiva.jar https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar \
    && echo "18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6  /tmp/modeloiva.jar" | sha256sum --check \
    && unzip -p /tmp/modeloiva.jar net/bizkaia/yb25bezd/impresion/plantillas/YBIVA25.PDF > /opt/kuestor/plantillas/iva/YBIVA25.PDF \
    && unzip -p /tmp/modeloiva.jar net/bizkaia/yb25bezd/impresion/plantillas/YBIVA25B.PDF > /opt/kuestor/plantillas/iva/YBIVA25B.PDF \
    && echo "2a87246b4bc3a890c9ab592095104b69de6023f2a3dd94427ed04a6439f774fa  /opt/kuestor/plantillas/iva/YBIVA25.PDF" | sha256sum --check \
    && echo "5d8651ddf80c00461d6e164b8f60e5d90cdcfd489c4a5200efd0a0503606d84f  /opt/kuestor/plantillas/iva/YBIVA25B.PDF" | sha256sum --check \
    && rm /tmp/modeloiva.jar

RUN useradd --create-home --uid 1000 --shell /bin/bash vscode \
    && echo "vscode ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/vscode \
    && mkdir -p /workspace \
    && chown -R vscode:vscode /workspace /go

ENV GOPATH=/go
ENV PATH=/go/bin:/usr/local/go/bin:$PATH

RUN echo 'export PATH=/go/bin:/usr/local/go/bin:$PATH' > /etc/profile.d/go.sh

USER vscode

RUN corepack prepare pnpm@latest --activate

RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 \
    && go install github.com/pressly/goose/v3/cmd/goose@v3.26.0

WORKDIR /workspace
