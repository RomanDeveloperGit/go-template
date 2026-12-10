package main

import (
	"fmt"

	"go-template/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		panic(fmt.Errorf("run app: %w", err))
	}
}
