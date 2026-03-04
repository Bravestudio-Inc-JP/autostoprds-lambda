.PHONY: build zip clean

BINARY_NAME = bootstrap
ZIP_NAME = function.zip

build:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(BINARY_NAME) main.go

zip: build
	zip $(ZIP_NAME) $(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME) $(ZIP_NAME)
