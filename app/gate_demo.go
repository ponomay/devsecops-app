package main

import (
    "fmt"
    "os"
)

func insecureDebug() {
    environment := os.Environ()
    fmt.Println(environment)
}
