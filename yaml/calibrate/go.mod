module github.com/go-openapi/conformance-suites/yaml/calibrate

go 1.26.0

require github.com/go-openapi/conformance-suites v0.0.8

require github.com/go-openapi/conformance-suites/yaml/yamlgen v0.0.8

require github.com/go-openapi/conformance-suites/yaml/corpus v0.0.8

require (
	github.com/go-openapi/conformance-suites/yaml/consensus v0.0.8
	github.com/go-openapi/testify/v2 v2.8.2
	pgregory.net/rapid v1.3.0
)

require (
	github.com/go-openapi/core/json v0.0.3 // indirect
	github.com/go-openapi/swag/conv v0.29.1 // indirect
	github.com/go-openapi/swag/pools v0.29.1 // indirect
)

require (
	github.com/go-openapi/go-yaml v0.0.4-0.20261207124248-a8b486491b8f
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

replace github.com/go-openapi/conformance-suites => ../..

replace github.com/go-openapi/conformance-suites/yaml/yamlgen => ../yamlgen

replace github.com/go-openapi/conformance-suites/yaml/corpus => ../corpus

replace github.com/go-openapi/conformance-suites/yaml/consensus => ../consensus
