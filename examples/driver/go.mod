module github.com/mpapenbr/goirsdk/example/driver

go 1.26.0

require github.com/mpapenbr/goirsdk v0.11.0

// use the local version of goirsdk (for debugging and development)
// this will replace the module with the local version located at ../..
replace github.com/mpapenbr/goirsdk => ../..

require (
	golang.org/x/exp v0.0.0-20261218190411-d2ce13eaf1d9 // indirect
	golang.org/x/sys v0.51.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
