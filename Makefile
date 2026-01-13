.PHONY: build start logs ssh-app

build:
	docker compose build app
start:
	docker compose up -d
stop:
	docker compose stop
logs:
	docker logs -f  vp-management-be
ssh-app:
	docker exec -it  vp-management-be bash

swagger:
	rm -rf docs/ && swag fmt && swag init ./controllers/*

proto-example:
	protoc -I grpc/proto/example/ \
		-I /usr/include \
		--go_out=paths=source_relative,plugins=grpc:grpc/proto/example/ \
		grpc/proto/example/example.proto
