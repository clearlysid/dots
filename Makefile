.PHONY: dev build clean

dev:
	go run . ~/Documents

build:
	go build -o dots .

clean:
	rm -f dots
