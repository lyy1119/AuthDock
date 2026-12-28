# Runtime-only image: consumes the same static binary and Web Dist as Release.
FROM alpine:3.23
RUN apk add --no-cache ca-certificates && \
    addgroup -S -g 10001 authdock && adduser -S -D -H -u 10001 -G authdock authdock && \
    mkdir -p /data /app/web && touch /data/.authdock && chown -R authdock:authdock /data
ARG TARGETARCH
WORKDIR /app
COPY bin/linux/${TARGETARCH}/authdock /app/authdock
COPY web/dist/ /app/web/dist/
USER 10001:10001
ENV AUTH_DOCK_ADDR=0.0.0.0:8080 \
    AUTH_DOCK_GATEWAY_ADDR=0.0.0.0:8081 \
    AUTH_DOCK_DB=/data/authdock.db \
    AUTH_DOCK_WEB_DIST=/app/web/dist
EXPOSE 8080 8081
VOLUME ["/data"]
ENTRYPOINT ["/app/authdock"]
