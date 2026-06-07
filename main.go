package main

import (
	"fmt"
	"log"
	"net"
	"redis-go/core"
)

func main() {
	fmt.Println("Listening on port :8899")

	l, err := net.Listen("tcp", ":8899")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	conn, err := l.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	for {
		resp := core.NewResp(conn)

		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}

		_ = value

		writer := core.NewWriter(conn)
		writer.Write(core.Value{Typ: "string", Str: "OK"})
	}
}
