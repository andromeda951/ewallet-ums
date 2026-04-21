package main

import (
	"ewallet-ums/cmd"
	"ewallet-ums/helper"
)

func main() {

	helper.SetupConfig()

	helper.SetupLogger()

	helper.SetupMySQL()

	go cmd.ServeGRPC()

	cmd.ServeHTTP()
}
