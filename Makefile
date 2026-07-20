graphql-generate:
	@go get github.com/99designs/gqlgen@v0.17.94
	@go run github.com/99designs/gqlgen generate
	