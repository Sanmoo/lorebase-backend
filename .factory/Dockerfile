# Development environment the Software Factory builds for the Works of this repository (not a production image). It meets the
# Environment contract of the Factory and carries what `make verify` runs, so the Builder only downloads the modules' dependencies.
# Every go.mod asks for go 1.26.1: the official multi-arch image of that exact release (linux/amd64 and linux/arm64), which also
# ships make and GNU grep (the mutation targets read their score with `grep -oP`).
FROM golang:1.26.1-trixie

# The Environment contract: git, gh, the docker CLI and daemon (`make dynamo-start` runs DynamoDB Local for the integration tests),
# sshd, python3, bash and the CA bundle.
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      bash ca-certificates docker-cli docker.io gh git openssh-server python3 \
 && rm -rf /var/lib/apt/lists/*

# The Factory gives every command a fixed PATH without /usr/local/go/bin.
RUN ln -s /usr/local/go/bin/go /usr/local/go/bin/gofmt /usr/local/bin/

# `make test-mutation` runs go-mutesting and `make start-all` runs goreman; the Makefile installs them @latest when missing, so they
# are baked here at fixed versions (go-mutesting has no releases: the last commit whose go.mod still accepts go 1.26). go install
# checks every module against sum.golang.org. Without cgo: its dependency zimmski/osutil calls syscall.Dup2 in a cgo-only file, which
# does not exist on linux/arm64.
RUN export CGO_ENABLED=0 GOBIN=/usr/local/bin \
 && go install github.com/avito-tech/go-mutesting/cmd/go-mutesting@v0.0.0-20251226130216-48d0401f00fb \
 && go install github.com/mattn/goreman@v0.3.19 \
 && go clean -cache -modcache
