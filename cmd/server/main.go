package main

import (
	"os"

	"github.com/internships-backend/test-backend-GoshaMak/internal/app"
)

func main() {
	code := app.NewApp().Run()
	os.Exit(code)
}
