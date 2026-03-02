#
# Automation tasks with Makefile
#
#
# BUILD actions
# Local building
#
.PHONY: build
build:
	go build -v -o ./tmp/example_api ./cmd/api/main.go
#
# RUN actions
# Local deployment
#
.PHONY: run
run:
	go run ./cmd/api/main.go
#
# TEST action
# Local testing
#
# .PHONY: test
# test:
# 	go test -v -race -cover -timeout 30s ./...
#
# DOCKER actions
#
# Docker Automation for local development: BUILD
#
.PHONY: build_image_dev
build_image_dev:
	git checkout dev
	docker build \
		--push \
		--platform=linux/arm64 \
		--build-arg REPO_PATH="" \
		--build-arg ARCH="arm64" \
		-t ghcr.io/kozhin/golang-example-api/arm64/example-api:dev \
		-f Dockerfile \
		.
	docker build \
		--push \
		--platform=linux/amd64 \
		--build-arg REPO_PATH="" \
		--build-arg ARCH="amd64" \
		-t ghcr.io/kozhin/golang-example-api/amd64/example-api:dev \
		-f Dockerfile \
		.

.PHONY: build_image_prod
build_image_prod:
	git checkout main
	docker build \
		--push \
		--platform=linux/arm64 \
		--build-arg REPO_PATH="" \
		--build-arg ARCH="arm64" \
		-t ghcr.io/kozhin/golang-example-api/arm64/example-api:main \
		-f Dockerfile \
		.
	docker build \
		--push \
		--platform=linux/amd64 \
		--build-arg REPO_PATH="" \
		--build-arg ARCH="amd64" \
		-t ghcr.io/kozhin/golang-example-api/amd64/example-api:main \
		-f Dockerfile \
		.

#
# Deploy actions for Helm
#
# Render helm template for Development
.PHONY: template_dev
template_dev:
	helm template golang-example-api \
		--debug \
		-n example-dev \
		-f ./helm/example/dev.yaml \
		./helm/example

# Install helm chart in Development
.PHONY: install_dev
install_dev:
	helm install golang-example-api \
		--create-namespace \
		-n example-dev \
		-f ./helm/example/dev.yaml \
		./helm/example

# Upgrade helm chart in Development
.PHONY: deploy_dev
deploy_dev:
	helm upgrade golang-example-api \
		--history-max 3 \
		--install \
		-n example-dev \
		-f ./helm/example/dev.yaml \
		./helm/example

# Render helm template for Production
.PHONY: template_prod
template_prod:
	helm template golang-example-api \
		--debug \
		-n example-prod \
		-f ./helm/example/prod.yaml \
		./helm/example

# Install helm chart in Production
.PHONY: install_prod
install_prod:
	helm install golang-example-api \
		--create-namespace \
		-n example-prod \
		-f ./helm/example/prod.yaml \
		./helm/example

# Upgrade helm chart in Production
.PHONY: deploy_prod
deploy_prod:
	helm upgrade golang-example-api \
		--history-max 3 \
		--install \
		-n example-prod \
		-f ./helm/example/prod.yaml \
		./helm/example

#
# Git release management: RELEASE
#
.PHONY: release
release:
	git checkout dev
	git push
	git push --tags
	git checkout main
	git push
	git checkout dev
