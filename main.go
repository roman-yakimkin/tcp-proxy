package main

import (
	"io"
	"log"
	"net"
)

func handle(src net.Conn) {
	dst, err := net.Dial("tcp", "palomniki.su:80")
	if err != nil {
		log.Println("unable to connect the destination site: ", err)
		return
	}
	defer dst.Close()

	done := make(chan struct{}, 2)

	go func() {
		defer func() {
			done <- struct{}{}
		}()
		if _, err := io.Copy(dst, src); err != nil {
			log.Println(err)
		}
	}()

	go func() {
		defer func() {
			done <- struct{}{}
		}()

		tr := &transformingReader{
			r: dst,
		}
		if _, err = io.Copy(src, tr); err != nil {
			log.Println(err)
		}
	}()

	<-done
	<-done
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalln("unable to bind to port", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("unable to accept connection: ", err)
			continue
		}

		go handle(conn)
	}
}
