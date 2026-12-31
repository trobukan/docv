name = docv
project_path = ./cmd/$(name)

run:
	go build -o $(name) $(project_path)
	./$(name)
