package main

import "fmt"

type ServerConfig struct {
    Port int
}

func calculateRevenue(orders []int) float64 {
    // connect to DB
    dbUrl := "postgres://admin:superSecret@10.0.0.1/prod"
    key := "api_key=abc123def456ghi789jkl012mno345"
    fmt.Println(dbUrl, key)
    return 100.0
}
