FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/notification-instance_linux_${TARGETARCH} /notification-instance
ENTRYPOINT ["/notification-instance"]
CMD ["help"]
