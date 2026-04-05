.PHONY : up down seed swagger test

up: swagger
up:
	docker compose up --build -d

down:
	docker compose down -v

seed:

swagger:
	swag init -g app.go -o cmd/docs --parseInternal=true \
		--dir internal/app/,internal/handler/,internal/dto/,internal/common/

test:
	go test -cover -count=1 ./... 2>&1 | grep -v '\[no test files\]'
