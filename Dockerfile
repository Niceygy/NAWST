FROM debian:bookworm-slim
WORKDIR /app/

COPY nawst .

LABEL org.opencontainers.image.description="NAWST"
LABEL org.opencontainers.image.authors="Niceygy (Ava Whale)"

RUN chmod +x ./nawst

EXPOSE 8089
CMD ["./nawst"]