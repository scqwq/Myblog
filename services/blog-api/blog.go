// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/scqwq/myblog/services/blog-api/internal/config"
	"github.com/scqwq/myblog/services/blog-api/internal/handler"
	"github.com/scqwq/myblog/services/blog-api/internal/svc"
	"github.com/scqwq/myblog/services/interaction-rpc/interaction"
	"github.com/scqwq/myblog/services/internal/appenv"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

var configFile = flag.String("f", "etc/blog-api.yaml", "the config file")
var demoPage = flag.String("web", "", "serve this demo HTML file at / during local development")

func main() {
	flag.Parse()
	if err := appenv.Load(); err != nil {
		log.Fatal(err)
	}

	var c config.Config
	conf.MustLoad(*configFile, &c)
	if host := os.Getenv("BLOG_API_HOST"); host != "" {
		c.Host = host
	}
	port, err := appenv.Port("BLOG_API_PORT", c.Port)
	if err != nil {
		log.Fatal(err)
	}
	c.Port = port
	if endpoint := os.Getenv("COMMENT_RPC_ENDPOINT"); endpoint != "" {
		c.InteractionRPC.Endpoints = []string{endpoint}
	} else if os.Getenv("COMMENT_RPC_PORT") != "" {
		rpcPort, err := appenv.Port("COMMENT_RPC_PORT", 0)
		if err != nil {
			log.Fatal(err)
		}
		c.InteractionRPC.Endpoints = []string{net.JoinHostPort("127.0.0.1", strconv.Itoa(rpcPort))}
	}

	client, err := zrpc.NewClient(c.InteractionRPC)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Conn().Close()

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(interaction.NewInteraction(client))
	handler.RegisterHandlers(server, ctx)
	if *demoPage != "" {
		info, err := os.Stat(*demoPage)
		if err != nil {
			log.Fatalf("open demo page: %v", err)
		}
		if !info.Mode().IsRegular() {
			log.Fatalf("demo page must be a file: %s", *demoPage)
		}
		servePage := func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, *demoPage)
		}
		server.AddRoutes([]rest.Route{
			{Method: http.MethodGet, Path: "/", Handler: servePage},
			{Method: http.MethodHead, Path: "/", Handler: servePage},
		})
	}

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
