FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates python3 xvfb xauth x11-apps \
        libgtk2.0-0 libxtst6 libxi6 libxrender1 libasound2 \
        libgl1 libfreetype6 fontconfig fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /laboratorio
ENV DISPLAY=:99

RUN apt-get update \
    && apt-get install -y --no-install-recommends openjdk-17-jdk-headless \
    && rm -rf /var/lib/apt/lists/*
