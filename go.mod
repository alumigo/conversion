module github.com/alumigo/conversion

go 1.27

replace (
	github.com/alumigo/binder => ../binder
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/function => ../function
	github.com/alumigo/http_binder => ../http_binder
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/number => ../number
	github.com/alumigo/openapi => ../openapi
	github.com/alumigo/schema => ../schema
	github.com/alumigo/sonic => ../sonic
	github.com/alumigo/strings => ../strings
	github.com/alumigo/template => ../template
	github.com/alumigo/translator => ../translator
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/IBM/fp-go v1.1.84
	github.com/alumigo/container v0.0.0-00010101000000-000000000000
	github.com/alumigo/errors v0.0.0-00010101000000-000000000000
	github.com/alumigo/function v0.0.0-00010101000000-000000000000
	github.com/alumigo/number v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.12.1
	github.com/xhit/go-str2duration/v2 v2.2.0
	golang.org/x/text v0.43.0
)

require (
	github.com/alumigo/types v0.0.0-00010101000000-000000000000 // indirect
	github.com/gookit/goutil v0.8.6 // indirect
	github.com/samber/lo v1.53.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
