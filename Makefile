EXEC_PATH=cmd/server/main.go

swagger:
	swag init -g $(EXEC_PATH) --parseDependency --parseInternal

