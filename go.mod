module github.com/oliverbestmann/webgpu

go 1.25

require (
	github.com/go-gl/glfw/v3.4/glfw v0.1.0-pre.1.0.20260628091122-0bd588dc30cf
	github.com/oliverbestmann/webgpu/libs-android v0.0.0-20261231222043-78d86d1fd8df
	github.com/oliverbestmann/webgpu/libs-darwin v0.0.0-20261231222022-d14837e1155e
	github.com/oliverbestmann/webgpu/libs-freebsd v0.0.0-20261231222040-b6cc84379d17
	github.com/oliverbestmann/webgpu/libs-ios v0.0.0-20261231222024-407a23eb3f5e
	github.com/oliverbestmann/webgpu/libs-linux v0.0.0-20261231222038-95b5ecda0a8b
	github.com/oliverbestmann/webgpu/libs-windows v0.0.0-20261231222037-e9dfb13a8ea5
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

retract v1.27.0 // published before deciding on a version scheme. we start at v1.0.0
