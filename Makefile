.PHONY: build-lambda tf-init tf-plan tf-apply test

# Gera o function.zip que a Lambda recebe (runtime provided.al2023, arm64).
build-lambda:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap ./app/lambda
	zip -q function.zip bootstrap
	rm bootstrap
	@echo "function.zip pronto"

tf-init:
	terraform -chdir=terraform init

tf-plan: build-lambda tf-init
	terraform -chdir=terraform plan

tf-apply: build-lambda tf-init
	terraform -chdir=terraform apply

test:
	go vet ./...
	go test ./...
