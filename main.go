package main

import (
    "log"
    "microserves_gRPC" 
)

func main() {
    log.Println("Starting gRPC server")
    microserves_gRPC.RunServer() 
    log.Println("Starting gRPC client")
    microserves_gRPC.RunClient() 
}