module github.com/alumigo/conversion

go 1.27

replace (
	github.com/alumigo/chi => ../chi
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/factory => ../factory
	github.com/alumigo/function => ../function
	github.com/alumigo/http_binder => ../http_binder
	github.com/alumigo/http_reflection => ../http_reflection
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/i18n => ../i18n
	github.com/alumigo/number => ../number
	github.com/alumigo/openapi => ../openapi
	github.com/alumigo/reflection => ../reflection
	github.com/alumigo/schema => ../schema
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/value => ../value
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/alumigo/container v0.0.0-00010101000000-000000000000
	github.com/alumigo/errors v0.0.0-00010101000000-000000000000
	github.com/alumigo/function v0.0.0-00010101000000-000000000000
	github.com/alumigo/number v0.0.0-00010101000000-000000000000
	github.com/gookit/goutil v0.8.1
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/alumigo/types v0.0.0-00010101000000-000000000000 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/samber/lo v1.53.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
