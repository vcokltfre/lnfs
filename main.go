package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: lnfs <file>")
		os.Exit(1)
	}

	bind := ":5000"
	if b, ok := os.LookupEnv("LNFS_BIND"); ok {
		bind = b
	}

	e := echo.New()

	e.HideBanner = true
	e.HidePort = true

	fmt.Println("Starting LNFS with bind address", bind)

	e.GET("/", func(c echo.Context) error {
		_, file := filepath.Split(os.Args[1])
		c.Response().Header().Set("Content-Disposition", fmt.Sprintf("filename=%s", file))

		return c.File(os.Args[1])
	})

	if err := e.Start(bind); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
