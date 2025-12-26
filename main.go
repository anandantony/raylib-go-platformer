package main

import (
	app "platformer/src"
)

func main() {
	// Initialise the App
	app := app.App{}
	app.Init()
	defer app.Cleanup()
	app.Update()
}
