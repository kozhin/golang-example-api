ARG ARCH="arm64"
ARG OS="linux"

ARG REPO_PATH=""
ARG REPO_BUILD_IMAGE="golang:1.26-alpine"
ARG REPO_DEPLOY_IMAGE="alpine:latest"

# STEP 1: build package
FROM ${REPO_PATH}${REPO_BUILD_IMAGE} AS build

# Set env variabless
ENV SRC_PATH="/go/src"

# Copy sources
COPY . ${SRC_PATH}/

# Set working dir
WORKDIR ${SRC_PATH}/

# Install modules and build package
RUN apk --update --no-cache add make && \
    go mod vendor && \
    make build

# STEP 2: create deployment image
FROM ${REPO_PATH}${REPO_DEPLOY_IMAGE} AS package
LABEL Description="Golang example API Docker image" \
      Maintainer="Konstantin Kozhin <1387510+kozhin@users.noreply.github.com>" \
      Vendor="" \
      Version="0.1.0"

# Declare argument variable
ARG APP_PATH="/app"

# Create package folder
RUN mkdir -p ${APP_PATH}

# Set working dir
WORKDIR ${APP_PATH}

# Copy binary executable file
COPY --from=build /go/src/tmp/* ${APP_PATH}/

# Add non-root user and group
RUN addgroup --gid 20001 -S srvs && \
    adduser --uid 10001 -S srv -G srvs && \
    chown -R srv:srvs ${APP_PATH}

# Switch to non-root user
USER srv

# Set image default entrypoint: /app/example_api
ENTRYPOINT [ "/app/example_api" ]