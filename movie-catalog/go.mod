module github.com/lorebase/lorebase-backend/movie-catalog

go 1.26.1

require (
	github.com/aws/aws-lambda-go v1.54.0
	github.com/lorebase/lorebase-backend/shared v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.7.2
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/lorebase/lorebase-backend/shared => ../shared
