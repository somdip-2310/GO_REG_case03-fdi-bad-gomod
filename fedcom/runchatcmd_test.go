package fedcom

import (
	"log"
	"net"
	"testing"
)

func TestNetdailhost(t *testing.T) {
	{
		host := "golang.org:443"
		con, err := net.Dial("tcp", host)
		if err != nil {
			t.Fail()
		} else {
			defer con.Close()
		}
	}
	{
		host := "www.google.com:443"
		con, err := net.Dial("tcp", host)
		if err != nil {
			t.Fail()
		} else {
			defer con.Close()
		}
	}

}

func TestNetdighost(t *testing.T) {
	{
		host := "golang.org"
		addrs, err := net.LookupHost(host)
		// log.Println(addrs)
		if err != nil {
			t.Fail()
		}
		if len(addrs) == 0 {
			t.Fail()
		}
	}
	{
		host := "google.com"
		addrs, err := net.LookupHost(host)
		// log.Println(addrs)
		if err != nil {
			t.Fail()
		}
		if len(addrs) == 0 {
			t.Fail()
		}

	}

	{
		ips := dnslookupraw("github.com", false)
		log.Println(ips)
	}

	{
		ips := dnslookupdoh("github.com", false)
		log.Println(ips)
	}
}
