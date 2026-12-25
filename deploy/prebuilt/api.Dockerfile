FROM gcr.io/distroless/static-debian12:nonroot
COPY --chmod=0755 api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
