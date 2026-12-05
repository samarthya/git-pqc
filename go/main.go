package main

import (
	"crypto/tls"
	"fmt"
	"os"
)

func main() {
	for _, host := range os.Args[1:] {
		conn, err := tls.Dial("tcp", host+":443", &tls.Config{ServerName: host})
		if err != nil {
			fmt.Printf("%-16s error: %v\n", host, err)
			continue
		}
		st := conn.ConnectionState()
		fmt.Printf("%-16s %v  issuer: %s\n", host, st.CurveID, st.PeerCertificates[0].Issuer.CommonName)
		conn.Close()
	}
}
