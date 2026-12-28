module github.com/go-openapi/conformance-suites/yaml/consensus

go 1.26.0

require (
	github.com/go-openapi/conformance-suites v0.0.10
	github.com/go-openapi/testify/v2 v2.9.1
	go.yaml.in/yaml/v3 v3.0.6
)

require go.yaml.in/yaml/v4 v4.0.0

replace github.com/go-openapi/conformance-suites => ../..
