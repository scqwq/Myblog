package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/scqwq/myblog/services/interaction-rpc/commentpb"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/config"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/model"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/repository"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/server"
	"github.com/scqwq/myblog/services/interaction-rpc/internal/svc"
	"github.com/scqwq/myblog/services/internal/appenv"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/blog.comments.v1.yaml", "the config file")
var useMemory = flag.Bool("memory", false, "store comments in memory during local development")

func main() {
	flag.Parse()
	if err := appenv.Load(); err != nil {
		log.Fatal(err)
	}
	memoryFlagSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "memory" {
			memoryFlagSet = true
		}
	})
	memory := *useMemory
	if !memoryFlagSet {
		var err error
		memory, err = appenv.Bool("COMMENT_RPC_USE_MEMORY", false)
		if err != nil {
			log.Fatal(err)
		}
	}

	var c config.Config
	conf.MustLoad(*configFile, &c)
	if addr := os.Getenv("COMMENT_RPC_LISTEN"); addr != "" {
		c.ListenOn = addr
	} else if os.Getenv("COMMENT_RPC_PORT") != "" {
		host, _, err := net.SplitHostPort(c.ListenOn)
		if err != nil {
			log.Fatal(err)
		}
		rpcPort, err := appenv.Port("COMMENT_RPC_PORT", 0)
		if err != nil {
			log.Fatal(err)
		}
		c.ListenOn = net.JoinHostPort(host, strconv.Itoa(rpcPort))
	}
	var comments model.CommentRepository
	if memory {
		log.Print("Using in-memory comments for local development")
		comments = repository.NewMemoryComments()
	} else {
		if _, set := os.LookupEnv("PGPASSWORD"); !set {
			if password := os.Getenv("POSTGRES_PASSWORD"); password != "" {
				if err := os.Setenv("PGPASSWORD", password); err != nil {
					log.Fatal("could not set PostgreSQL password")
				}
			}
		}
		initCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		postgresComments, closeDB, err := repository.OpenPostgres(initCtx, os.Getenv("POSTGRES_DSN"))
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		log.Print("Using PostgreSQL for comments")
		defer closeDB()
		comments = postgresComments
	}
	ctx := svc.NewServiceContext(comments)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		commentpb.RegisterInteractionServer(grpcServer, server.NewInteractionServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
