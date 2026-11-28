# Imagen de producción de Kuestor: el binario, el panel compilado y las herramientas que la cáscara ejecuta (pdftotext
# y pdfinfo para leer los PDF). La construcción falla si
# falta alguna; TestLaImagenTraeLasHerramientasQueEjecutaKuestor exige que la lista cubra todas las que el código
# ejecuta. Configuración por variables KUESTOR_* (docs/despliegue.md).

FROM node:22-bookworm-slim AS panel
WORKDIR /src/panel
RUN npm install -g pnpm@12
COPY panel/package.json panel/pnpm-lock.yaml panel/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY panel/ ./
RUN pnpm build

FROM golang:1.26-bookworm AS binario
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY modelos ./modelos
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /kuestor ./cmd/kuestor

FROM debian:bookworm-slim AS plantilla349
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl unzip && rm -rf /var/lib/apt/lists/*
RUN curl --fail --location --retry 3 --output /modelo.jar https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_349/YB20349D.jar \
    && echo "65af392c91c62b7ee7f3c6bfe8a625e5cc4cd85ca9580f23440901015a7d2572  /modelo.jar" | sha256sum --check \
    && unzip -p /modelo.jar net/bizkaia/yb20349d/impresion/plantillas/YB34920.pdf > /YB34920.pdf \
    && echo "ecee8a38c594df57adf4fb6909de0101984cd98d826c83a6b2dbedadb829f51e  /YB34920.pdf" | sha256sum --check

FROM debian:bookworm-slim AS plantillaiva
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl unzip && rm -rf /var/lib/apt/lists/*
RUN curl --fail --location --retry 3 --output /modelo.jar https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/MOD_BEZ/YB25BEZD.jar \
    && echo "18974b7bcc8ebf4c3bf9df6523e7cc5680ba4b1aac7902310c97cb402291c8f6  /modelo.jar" | sha256sum --check \
    && unzip -p /modelo.jar net/bizkaia/yb25bezd/impresion/plantillas/YBIVA25.PDF > /YBIVA25.PDF \
    && unzip -p /modelo.jar net/bizkaia/yb25bezd/impresion/plantillas/YBIVA25B.PDF > /YBIVA25B.PDF \
    && echo "2a87246b4bc3a890c9ab592095104b69de6023f2a3dd94427ed04a6439f774fa  /YBIVA25.PDF" | sha256sum --check \
    && echo "5d8651ddf80c00461d6e164b8f60e5d90cdcfd489c4a5200efd0a0503606d84f  /YBIVA25B.PDF" | sha256sum --check

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends poppler-utils ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && for herramienta in pdftotext pdfinfo; do command -v "$herramienta" >/dev/null || { echo "falta $herramienta" >&2; exit 1; }; done \
    && useradd --create-home --uid 1000 --shell /usr/sbin/nologin kuestor \
    && mkdir -p /trabajo && chown kuestor:kuestor /trabajo
COPY --from=plantilla349 /YB34920.pdf /opt/kuestor/plantillas/349/YB34920.pdf
COPY --from=plantillaiva /YBIVA25.PDF /opt/kuestor/plantillas/iva/YBIVA25.PDF
COPY --from=plantillaiva /YBIVA25B.PDF /opt/kuestor/plantillas/iva/YBIVA25B.PDF
COPY --from=binario /kuestor /usr/local/bin/kuestor
COPY --from=panel /src/panel/dist /app/panel
COPY LICENSE /usr/share/doc/kuestor/LICENSE
COPY modelos/LICENSE /usr/share/doc/kuestor/modelos/LICENSE
COPY third_party/licencias/ /usr/share/doc/kuestor/licencias/
COPY modelos/modelo349/internal/pdf417/LICENSE /usr/share/doc/kuestor/licencias/pdf417/LICENSE
ENV KUESTOR_DIRECCION=0.0.0.0:5180 \
    KUESTOR_PANEL=/app/panel \
    KUESTOR_TRABAJO=/trabajo \
    KUESTOR_COOKIE_SEGURA=1 \
    TZ=Europe/Madrid
USER kuestor
WORKDIR /trabajo
EXPOSE 5180
ENTRYPOINT ["kuestor"]
CMD ["servir"]
