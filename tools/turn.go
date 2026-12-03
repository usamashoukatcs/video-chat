package main

import (
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"syscall"

	"github.com/pion/turn/v5"
)

func main() {
	publicIP := flag.String("public-ip", "", "")
	port := flag.Int("port", 3478, "")
	users := flag.String("users", "", "")
	realm := flag.String("realm", "video-chat-app", "")
	flag.Parse()

	if len(*publicIP) == 0 {
		log.Fatalf("public-ip is required")
	}

	if len(*users) == 0 {
		log.Fatalf("'users' is required")
	}

	udpListener, err := net.ListenPacket("udp4", "0.0.0.0:"+strconv.Itoa(*port))
	if err != nil {
		log.Panicf("failed toc reate TURN server listener: %s", err)
	}

	userMap := map[string][]byte{}

	for _, kv := range regexp.MustCompile(`(\w+)=(\w+)`).FindAllStringSubmatch(*users, -1) {
		userMap[kv[1]] = turn.GenerateAuthKey(kv[1], *realm, kv[2])
	}

	s, err := turn.NewServer(turn.ServerConfig{
		Realm: *realm,
		AuthHandler: func(ra *turn.RequestAttributes) (string, []byte, bool) {
			if key, ok := userMap[ra.Username]; ok {
				return ra.Username, key, true
			}
			return "", nil, false
		},

		PacketConnConfigs: []turn.PacketConnConfig{{
			PacketConn: udpListener,
			RelayAddressGenerator: &turn.RelayAddressGeneratorPortRange{
				RelayAddress: net.ParseIP(*publicIP),
				Address:      "0.0.0.0",
				MinPort:      50000,
				MaxPort:      50000,
			},
		}},
	})

	if err != nil {
		log.Panic(err)
	}

	sigs := make(chan os.Signal, 1)

	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs

	if err = s.Close(); err != nil {
		log.Panic(err)
	}
}
