package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/mpapenbr/goirsdk/irsdk"
)

func main() {
	client := http.Client{Timeout: time.Second * 10}

	// loop until iRacing is running
	for {
		fmt.Println("Waiting for connection to iRacing")
		if simRunning, err := irsdk.IsSimRunning(context.Background(), &client); err != nil {
			// exit with panic here if we can't connect to iRacing
			panic(err)
		} else if simRunning {
			fmt.Println("iRacing Simulation is running")
			break
		}
		time.Sleep(time.Second * 2)
	}

	api := irsdk.NewIrsdk()

	for !api.WaitForValidData() {
		fmt.Println("Waiting for valid data...")
		time.Sleep(time.Second * 1)
	}

	// retrieve the telemetry data
	api.GetData()
	// basic example of how to retrieve a value, here: the
	if sessionTime, err := api.GetDoubleValue("SessionTime"); err == nil {
		fmt.Printf("Session time: %f\n", sessionTime)
	} else {
		fmt.Println("Error getting session time", err)
	}
	yamlStr := api.GetYamlString()
	fmt.Println("Latest YAML string retrieved")
	fmt.Println(yamlStr)

	y, err := api.GetYaml()
	if err != nil {
		fmt.Println("Error getting YAML data", err)
		return
	}
	fmt.Println("Latest YAML data retrieved. Printing driver names")
	for idx, driver := range y.DriverInfo.Drivers {
		fmt.Printf("Driver: %d: %s\n", idx, driver.UserName)
	}
}
