FROM golang:1.26.2 as builder

RUN apt-get update && apt-get install -y

WORKDIR /dharitricore
COPY . .

WORKDIR /dharitricore/cmd/elasticindexer

RUN go build -o elasticindexer

# ===== SECOND STAGE ======
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y

RUN useradd -m -u 1000 appuser
USER appuser

COPY --from=builder --chown=appuser /dharitricore/cmd/elasticindexer /dharitricore

EXPOSE 22111

WORKDIR /dharitricore

ENTRYPOINT ["./elasticindexer"]
CMD ["--log-level", "*:DEBUG"]
