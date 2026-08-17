# Docker verification

The image uses the official multi-architecture Go toolchain. Dependencies and source are built before `GOPROXY` and `GOSUMDB` are disabled. Build with `bash build_benzhi_docker.sh ygw-go-09-02 linux/amd64` or `linux/arm64`, then run `docker run --rm ygw-go-09-02 go test ./...`.
